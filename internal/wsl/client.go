package wsl

import (
	"context"
	"errors"
	"fmt"
	"lite-wsl/internal/platform"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Runner                   platform.Runner
	Registry                 func() ([]platform.Registration, error)
	Timeout                  time.Duration
	mu                       sync.Mutex
	probeMu                  sync.Mutex
	probed, idSupported      bool
	caps                     Capabilities
	TerminalCommand, IDEPath string
}

func New(r platform.Runner) *Client { return &Client{Runner: r, Timeout: 20 * time.Second} }
func (c *Client) call(ctx context.Context, long bool, input []byte, args ...string) (string, error) {
	if !long {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}
	r, e := c.Runner.Run(ctx, platform.Request{Program: "wsl.exe", Args: args, Input: input})
	out, errout := Decode(r.Stdout), Decode(r.Stderr)
	if e != nil || r.ExitCode != 0 {
		kind := "命令失败"
		combined := strings.ToLower(out + errout)
		switch {
		case errors.Is(e, exec.ErrNotFound):
			kind = "未安装 WSL"
		case errors.Is(e, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded):
			kind = "查询超时"
		case errors.Is(e, context.Canceled) || errors.Is(ctx.Err(), context.Canceled):
			kind = "已取消"
		case strings.Contains(combined, "0x80070005") || strings.Contains(combined, "e_accessdenied"):
			kind = "权限不足"
		case strings.Contains(combined, "0x8007019e"):
			kind = "WSL 功能未启用"
		case strings.Contains(combined, "0x80370102"):
			kind = "虚拟化不可用"
		}
		detail := out + errout
		if e != nil {
			if detail == "" {
				return "", fmt.Errorf("%s (exit=%d): %w", kind, r.ExitCode, e)
			}
			return "", fmt.Errorf("%s (exit=%d): %w\n%s", kind, r.ExitCode, e, detail)
		}
		if detail == "" {
			return "", fmt.Errorf("%s (exit=%d)", kind, r.ExitCode)
		}
		return "", fmt.Errorf("%s (exit=%d):\n%s", kind, r.ExitCode, detail)
	}
	return out, nil
}
func (c *Client) List(ctx context.Context) ([]Distro, error) {
	quiet, e := c.call(ctx, false, nil, "--list", "--quiet")
	if e != nil {
		return nil, e
	}
	names := Names(quiet)
	if len(names) == 0 {
		return []Distro{}, nil
	}
	verbose, e := c.call(ctx, false, nil, "--list", "--verbose")
	if e != nil {
		return nil, e
	}
	running, runningErr := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	// 运行列表只用于校正状态。`--list --running --quiet` 在没有运行中发行版时
	// 返回 0 且无输出；若它失败（服务异常等），退回 --verbose 的状态即可，
	// 不应让整个列表刷新失败。
	run := map[string]bool{}
	if runningErr == nil {
		for _, n := range Names(running) {
			run[n] = true
		}
	}
	parsed := ParseVerbose(verbose)
	var regs []platform.Registration
	if c.Registry != nil {
		regs, e = c.Registry()
		if e != nil {
			return nil, fmt.Errorf("读取注册表: %w", e)
		}
	}
	ds := make([]Distro, 0, len(names))
	for _, name := range names {
		d := Distro{Name: name, State: Unknown}
		for _, p := range parsed {
			if p.Name == name {
				d = p
				break
			}
		}
		if runningErr == nil {
			if run[name] {
				d.State = Running
			} else if d.State != Transition {
				d.State = Stopped
			}
		}
		for _, r := range regs {
			if r.Name == name {
				d.ID = r.ID
				d.Path = r.Path
			}
		}
		ds = append(ds, d)
	}
	return ds, nil
}
func (c *Client) target(ctx context.Context, d Distro) []string {
	if c.capabilities(ctx) && d.ID != "" {
		return []string{"--distribution-id", d.ID}
	}
	return []string{"-d", d.Name}
}
func ValidateName(s string) error {
	if strings.TrimSpace(s) == "" || strings.HasPrefix(s, "-") || strings.ContainsAny(s, "\x00\r\n/\\") {
		return errors.New("发行版名称无效")
	}
	return nil
}
func (c *Client) Exec(ctx context.Context, d Distro, root bool, input []byte, args ...string) (string, error) {
	if e := ValidateName(d.Name); e != nil {
		return "", e
	}
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return "", errors.New("缺少要执行的命令")
	}
	for _, a := range args {
		// 参数逐项传入，但 NUL 会被 Windows 命令行截断，等于静默改写用户意图。
		if strings.ContainsRune(a, 0) {
			return "", errors.New("命令参数不能包含 NUL")
		}
	}
	a := c.target(ctx, d)
	if root {
		a = append(a, "-u", "root")
	}
	a = append(a, "--exec")
	a = append(a, args...)
	return c.call(ctx, false, input, a...)
}
