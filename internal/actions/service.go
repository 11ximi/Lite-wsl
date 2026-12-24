package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/11ximi/lite-kit/atomicfile"
	"lite-wsl/internal/wsl"
)

type Action struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Command         string   `json:"command"`
	Scope           string   `json:"scope"` // 范围：all / specific / pattern
	Distros         []string `json:"distros,omitempty"`
	Pattern         string   `json:"pattern,omitempty"`
	RunInTerminal   bool     `json:"runInTerminal"`
	Confirm         bool     `json:"confirm"`
	RequiresStopped bool     `json:"requiresStopped"`
	RequiresSudo    bool     `json:"requiresSudo"`
}

type Runner interface {
	Launch(ctx context.Context, kind string, d wsl.Distro, command string) error
	Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error)
}

type Service struct {
	mu      sync.Mutex
	Path    string
	Actions []Action
}

func NewService(path string) *Service { return &Service{Path: path} }

// MaxFileBytes 限制动作库与导入文件大小，避免载入任意大的 JSON。
const MaxFileBytes = 1 << 20

// MaxActions 限制单个动作库的条目数。
const MaxActions = 1000

func (a Action) Validate() error {
	if strings.TrimSpace(a.ID) == "" || strings.TrimSpace(a.Name) == "" {
		return errors.New("动作 id 与名称不能为空")
	}
	if len(a.ID) > 128 || len(a.Name) > 256 {
		return errors.New("动作 id 或名称过长")
	}
	if strings.TrimSpace(a.Command) == "" {
		return errors.New("命令不能为空")
	}
	if strings.ContainsRune(a.Command, 0) {
		return errors.New("命令不能包含 NUL")
	}
	switch a.Scope {
	case "all", "specific", "pattern":
	default:
		return errors.New("scope 只能是 all、specific 或 pattern")
	}
	if a.Scope == "pattern" {
		if strings.TrimSpace(a.Pattern) == "" {
			return errors.New("pattern 范围需要非空正则")
		}
		if _, e := regexp.Compile(a.Pattern); e != nil {
			return fmt.Errorf("正则无效: %w", e)
		}
	}
	if a.Scope == "specific" {
		if len(a.Distros) == 0 {
			return errors.New("specific 范围需至少一个发行版")
		}
		if len(a.Distros) > 256 {
			return errors.New("specific 范围的发行版过多")
		}
		for _, name := range a.Distros {
			if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "\x00\r\n") {
				return errors.New("specific 范围含无效发行版名称")
			}
		}
	}
	if a.RequiresSudo && !a.RunInTerminal {
		return errors.New("需要 sudo 的动作必须勾选“在终端运行”，密码只在终端交互")
	}
	return nil
}

func ValidateAll(list []Action) error {
	if len(list) > MaxActions {
		return fmt.Errorf("动作数量超过上限 %d", MaxActions)
	}
	ids := map[string]bool{}
	for _, a := range list {
		if e := a.Validate(); e != nil {
			return fmt.Errorf("%s: %w", a.Name, e)
		}
		if ids[a.ID] {
			return fmt.Errorf("重复的动作 id: %s", a.ID)
		}
		ids[a.ID] = true
	}
	return nil
}

func readLimited(path string) ([]byte, error) {
	fi, e := os.Stat(path)
	if e != nil {
		return nil, e
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("必须是普通文件")
	}
	if fi.Size() == 0 {
		return nil, errors.New("文件为空")
	}
	if fi.Size() > MaxFileBytes {
		return nil, errors.New("文件超过 1 MiB")
	}
	return os.ReadFile(path)
}

func (s *Service) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, e := readLimited(s.Path)
	if errors.Is(e, os.ErrNotExist) {
		s.Actions = nil
		return nil
	}
	if e != nil {
		return e
	}
	var list []Action
	if e := json.Unmarshal(b, &list); e != nil {
		return fmt.Errorf("动作配置损坏: %w", e)
	}
	if e := ValidateAll(list); e != nil {
		return e
	}
	s.Actions = list
	return nil
}

func (s *Service) Save(list []Action) error {
	if e := ValidateAll(list); e != nil {
		return e
	}
	if e := atomicfile.WriteJSON(s.Path, list, 0o600); e != nil {
		return e
	}
	s.mu.Lock()
	s.Actions = append([]Action(nil), list...)
	s.mu.Unlock()
	return nil
}

func (s *Service) List() []Action {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Action(nil), s.Actions...)
}

// Export 写入调用方指定路径的副本；库本身的位置不变。
func (s *Service) Export(path string) error { return s.ExportTo(path) }

func (s *Service) ExportTo(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("导出路径必须是绝对路径")
	}
	list := s.List()
	if e := ValidateAll(list); e != nil {
		return e
	}
	return atomicfile.WriteJSON(path, list, 0o600)
}

func (s *Service) Import(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("导入路径必须是绝对路径")
	}
	b, e := readLimited(path)
	if e != nil {
		return e
	}
	var list []Action
	if e := json.Unmarshal(b, &list); e != nil {
		return fmt.Errorf("动作文件解析失败: %w", e)
	}
	if e := ValidateAll(list); e != nil {
		return e
	}
	return s.Save(list)
}

var token = regexp.MustCompile(`\$\{?DISTRO_(NAME|ID)\}?`)

func shellQuote(v string) string { return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'" }

// Expand 仅生成独立参数形式的显示预览；执行路径使用环境变量，不使用文本替换。
func Expand(command string, d wsl.Distro) string {
	return token.ReplaceAllStringFunc(command, func(m string) string {
		if strings.Contains(m, "NAME") {
			return shellQuote(d.Name)
		}
		return shellQuote(d.ID)
	})
}

func Match(a Action, d wsl.Distro) bool {
	switch a.Scope {
	case "all":
		return true
	case "specific":
		for _, n := range a.Distros {
			if n == d.Name {
				return true
			}
		}
		return false
	case "pattern":
		re, e := regexp.Compile(a.Pattern)
		return e == nil && re.MatchString(d.Name)
	}
	return false
}

// winHomeProbe 在发行版内推导 WINDOWS_HOME：通过 interop 取 Windows 用户目录，
// 再用 wslpath 转成发行版路径。任何一步失败都只是留空，不会中断用户命令。
// automount 根目录或 interop 被关闭时，WINDOWS_HOME 为空字符串。
const winHomeProbe = `if [ -z "${WINDOWS_HOME:-}" ]; then ` +
	`_wsl_winhome=$(cmd.exe /d /c 'echo %USERPROFILE%' 2>/dev/null | tr -d '\r'); ` +
	`if [ -n "$_wsl_winhome" ]; then WINDOWS_HOME=$(wslpath -u "$_wsl_winhome" 2>/dev/null || true); fi; ` +
	`unset _wsl_winhome; export WINDOWS_HOME; fi`

func needsWindowsHome(command string) bool { return strings.Contains(command, "WINDOWS_HOME") }

// buildTerminalCommand 构造终端里执行的命令文本：变量以 env 参数传入，
// 用户命令始终作为单个参数交给 sh -lc，不做文本内插。
func buildTerminalCommand(a Action, d wsl.Distro, withWindowsHome bool) string {
	env := []string{shellQuote("DISTRO_NAME=" + d.Name), shellQuote("DISTRO_ID=" + d.ID)}
	if withWindowsHome {
		// sudo 会清空环境，必须显式再传一次（值已由 winHomeProbe 导出）。
		env = append(env, `WINDOWS_HOME="$WINDOWS_HOME"`)
	}
	cmd := "env " + strings.Join(env, " ") + " sh -lc " + shellQuote(a.Command)
	if a.RequiresSudo {
		cmd = "sudo -- " + cmd
	}
	if withWindowsHome {
		cmd = winHomeProbe + "; " + cmd
	}
	return cmd
}

// Run 不保存口令、不把口令拼进参数；sudo 交互一律在终端完成。
func Run(ctx context.Context, r Runner, a Action, d wsl.Distro) (string, error) {
	if e := a.Validate(); e != nil {
		return "", e
	}
	if !Match(a, d) {
		return "", errors.New("该发行版不在动作范围内")
	}
	if a.RequiresStopped && d.State != wsl.Stopped {
		return "", errors.New("该动作要求发行版已停止")
	}
	if a.RequiresSudo && !a.RunInTerminal {
		return "", errors.New("需要 sudo 的动作必须勾选“在终端运行”，密码只在终端交互")
	}
	withWindowsHome := needsWindowsHome(a.Command)
	if a.RunInTerminal {
		return "", r.Launch(ctx, "terminal", d, buildTerminalCommand(a, d, withWindowsHome))
	}
	if withWindowsHome {
		// 用户命令以位置参数传入，脚本本身不含用户内容。
		script := winHomeProbe + `; exec sh -lc "$1"`
		return r.Exec(ctx, d, false, nil, "env", "DISTRO_NAME="+d.Name, "DISTRO_ID="+d.ID, "sh", "-c", script, "lite-wsl", a.Command)
	}
	// 变量通过环境参数传入，避免把发行版名拼入用户命令的引号上下文。
	out, e := r.Exec(ctx, d, false, nil, "env", "DISTRO_NAME="+d.Name, "DISTRO_ID="+d.ID, "sh", "-lc", a.Command)
	return out, e
}
