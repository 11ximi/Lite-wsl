package wsl

import (
	"context"
	"errors"
	"os/exec"
	"strings"

	"lite-wsl/internal/platform"
)

func (c *Client) Lifecycle(ctx context.Context, op string, d Distro) error {
	if op != "shutdown" {
		if e := ValidateName(d.Name); e != nil {
			return e
		}
	}
	var e error
	switch op {
	case "start":
		_, e = c.Exec(ctx, d, false, nil, "/bin/true")
	case "stop":
		_, e = c.call(ctx, false, nil, "--terminate", d.Name)
	case "restart":
		if e = c.Lifecycle(ctx, "stop", d); e == nil {
			e = c.Lifecycle(ctx, "start", d)
		}
	case "default":
		_, e = c.call(ctx, false, nil, "--set-default", d.Name)
	case "unregister":
		// 注销会删除根文件系统，且注册表身份可能已被替换（同名不同 GUID）。
		// 先只读核对目标仍是用户选中的那个发行版。
		if _, e = c.Resolve(ctx, d); e != nil {
			return e
		}
		_, e = c.call(ctx, true, nil, "--unregister", d.Name)
	case "shutdown":
		_, e = c.call(ctx, false, nil, "--shutdown")
	default:
		e = errors.New("未知操作")
	}
	return e
}

// Launch 只负责把参数逐项交给启动器，不经过 cmd.exe 的元字符解析。
func (c *Client) Launch(ctx context.Context, kind string, d Distro, command string) error {
	if e := ValidateName(d.Name); e != nil {
		return e
	}
	if strings.ContainsRune(command, 0) {
		return errors.New("命令不能包含 NUL")
	}
	c.mu.Lock()
	terminalCommand, idePath := c.TerminalCommand, c.IDEPath
	c.mu.Unlock()
	r := platform.Request{Detached: true, Visible: true}
	wslArgs := append(c.target(ctx, d), "--cd", "~")
	if command != "" {
		wslArgs = append(wslArgs, "--exec", "sh", "-lc", command)
	}
	switch kind {
	case "terminal":
		term := strings.TrimSpace(terminalCommand)
		if term == "" {
			term = "auto"
		}
		switch term {
		case "wt", "wt-preview":
			r.Program = "wt.exe"
			r.Args = append([]string{"wsl.exe"}, wslArgs...)
		case "cmd":
			// 经典控制台直接运行 wsl.exe，不经过 cmd.exe 的元字符解析。
			r.Program = "wsl.exe"
			r.Args = wslArgs
		case "auto":
			if _, e := exec.LookPath("wt.exe"); e == nil {
				r.Program = "wt.exe"
				r.Args = append([]string{"wsl.exe"}, wslArgs...)
			} else {
				r.Program = "wsl.exe"
				r.Args = wslArgs
			}
		default:
			fields, e := splitFields(term)
			if e != nil {
				return e
			}
			if len(fields) == 0 {
				return errors.New("终端命令为空")
			}
			r.Program = expandToken(fields[0], d)
			for _, f := range fields[1:] {
				r.Args = append(r.Args, expandToken(f, d))
			}
			r.Args = append(r.Args, wslArgs...)
		}
	case "explorer":
		r.Program = "explorer.exe"
		r.Args = []string{`\\wsl.localhost\` + d.Name + `\`}
	case "taskmgr":
		r.Program = "taskmgr.exe"
		r.Args = nil
	case "ide":
		ide := strings.TrimSpace(idePath)
		if ide == "" {
			ide = "code"
		}
		if strings.ContainsAny(ide, "\x00\r\n") {
			return errors.New("IDE 命令不能包含换行或 NUL")
		}
		// IDE 命令作为单独参数交给 sh 的 $0，不做字符串拼接：含空格/单引号的 Windows
		// 路径原样传入，再由脚本用 wslpath 转成发行版路径后 exec。
		// detached 启动，GUI IDE 不会把界面卡到超时。
		r.Program = "wsl.exe"
		r.Args = append(c.target(ctx, d), "--cd", "~", "--exec", "sh", "-lc", ideLauncher, ide)
		r.Visible = false
		_, e := c.Runner.Run(ctx, r)
		return e
	default:
		return errors.New("未知启动器")
	}
	_, e := c.Runner.Run(ctx, r)
	return e
}

// splitFields 解析自定义终端模板：支持单/双引号包裹含空格的路径，反斜杠不参与转义
// （Windows 路径里的反斜杠必须按原样保留）。
func splitFields(s string) ([]string, error) {
	var (
		fields  []string
		current strings.Builder
		quote   rune
		open    bool
	)
	flush := func() {
		if open {
			fields = append(fields, current.String())
			current.Reset()
			open = false
		}
	}
	for _, r := range s {
		switch {
		case r == 0:
			return nil, errors.New("终端命令不能包含 NUL")
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, open = r, true
		case r == ' ' || r == '\t' || r == '\r' || r == '\n':
			flush()
		default:
			current.WriteRune(r)
			open = true
		}
	}
	if quote != 0 {
		return nil, errors.New("终端命令的引号未闭合")
	}
	flush()
	return fields, nil
}

// ideLauncher 在发行版内以 $0 接收 IDE 命令：
//   - 已经是发行版内路径/命令名（在 PATH 中）时直接 exec；
//   - Windows 路径（C:\... 或 \\server\...）用 wslpath 转换后 exec，转换失败保持原样，
//     让找不到命令的失败信息保持原样可诊断。
//
// 用户在 IDE 里拿到的参数固定是家目录，等价于 `ide ~`。
const ideLauncher = `ide=$0
if [ ! -e "$ide" ]; then
 converted=$(wslpath -u "$ide" 2>/dev/null) || converted=''
 if [ -n "$converted" ] && [ -e "$converted" ]; then ide=$converted; fi
fi
exec "$ide" ~
`

func expandToken(s string, d Distro) string {
	return strings.NewReplacer("$DISTRO_NAME", d.Name, "$DISTRO_ID", d.ID, "$WSL", "wsl.exe").Replace(s)
}

func (c *Client) ConfigureLaunchers(terminal, ide string) {
	c.mu.Lock()
	c.TerminalCommand = terminal
	c.IDEPath = ide
	c.mu.Unlock()
}
