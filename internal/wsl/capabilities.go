package wsl

import (
	"context"
	"errors"
	"fmt"
	"lite-wsl/internal/platform"
	"os/exec"
	"regexp"
	"strings"
)

type Capabilities struct {
	DistributionID, Move, Resize, Compact, DefaultUser, Convert bool
	// Format 对应 `--export --format`；只有帮助文本里出现该选项时才按扩展名指定归档格式。
	Format bool
}

// helpOption 匹配 wsl --help 里的长选项，用来确认输出确实是帮助文本。
var helpOption = regexp.MustCompile(`--[a-z][a-z0-9-]*`)

// Probe 接受帮助文本的非零退出码；WSL 3.0.5 的 --help 实测返回 255，且输出可能是
// UTF-16LE 或本地化文本。只有识别到至少两个真实长选项才缓存成功，不以版本号猜测能力。
func (c *Client) Probe(ctx context.Context) (Capabilities, error) {
	c.probeMu.Lock()
	defer c.probeMu.Unlock()
	c.mu.Lock()
	if c.probed {
		caps := c.caps
		c.mu.Unlock()
		return caps, nil
	}
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	r, e := c.Runner.Run(ctx, platform.Request{Program: "wsl.exe", Args: []string{"--help"}})
	switch {
	case errors.Is(e, exec.ErrNotFound):
		return Capabilities{}, fmt.Errorf("未安装 WSL: %w", e)
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return Capabilities{}, fmt.Errorf("查询超时: %w", ctx.Err())
	case errors.Is(ctx.Err(), context.Canceled):
		return Capabilities{}, ctx.Err()
	}
	text := Decode(r.Stdout) + Decode(r.Stderr)
	// 至少两个长选项才算帮助文本：单行错误信息里偶尔也会出现 "--"。
	if len(helpOption.FindAllString(text, 2)) < 2 {
		return Capabilities{}, fmt.Errorf("无法识别 WSL 帮助输出 (exit=%d): %v %s", r.ExitCode, e, text)
	}
	caps := Capabilities{
		DistributionID: strings.Contains(text, "--distribution-id"),
		Move:           strings.Contains(text, "--move"),
		Resize:         strings.Contains(text, "--resize"),
		Compact:        strings.Contains(text, "--compact"),
		DefaultUser:    strings.Contains(text, "--set-default-user"),
		Convert:        strings.Contains(text, "--set-version"),
		Format:         strings.Contains(text, "--format"),
	}
	c.mu.Lock()
	c.caps = caps
	c.probed = true
	c.idSupported = caps.DistributionID
	c.mu.Unlock()
	return caps, nil
}

func (c *Client) capabilities(ctx context.Context) bool {
	caps, e := c.Probe(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if e != nil {
		return c.idSupported
	}
	return caps.DistributionID || c.idSupported
}
