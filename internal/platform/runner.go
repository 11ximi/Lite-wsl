package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Request struct {
	Program           string
	Args              []string
	Input             []byte
	Visible, Detached bool
}
type Result struct {
	Stdout, Stderr []byte
	ExitCode       int
	// Truncated 表示 stdout 或 stderr 超过 MaxCapture 被截断，内容末尾已带说明标记。
	Truncated bool
}
type Runner interface {
	Run(context.Context, Request) (Result, error)
}
type ExecRunner struct{}

// MaxCapture 是单次命令 stdout/stderr 各自保留的字节上限：
// 动作命令可能输出数百 MB，全部塞进界面会卡死甚至 OOM。
const MaxCapture = 8 << 20

// captureLimit 可被测试调低；生产固定为 MaxCapture。
var captureLimit = MaxCapture

const truncatedMark = "\n[lite-wsl] 输出超过上限，已截断\n"

// cappedBuffer 只保留前 limit 字节，但始终向上游报告“已全部写入”，
// 避免子进程因短写或 EPIPE 提前退出。
type cappedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if room := c.limit - c.buf.Len(); room > 0 {
		if len(p) <= room {
			c.buf.Write(p)
			return len(p), nil
		}
		c.buf.Write(p[:room])
	}
	if len(p) > 0 {
		c.truncated = true
	}
	return len(p), nil
}

func (c *cappedBuffer) Bytes() []byte {
	if !c.truncated {
		return c.buf.Bytes()
	}
	out := make([]byte, 0, c.buf.Len()+len(truncatedMark))
	out = append(out, c.buf.Bytes()...)
	out = append(out, truncatedMark...)
	return out
}

func (ExecRunner) Run(ctx context.Context, r Request) (Result, error) {
	cmd := exec.CommandContext(ctx, r.Program, r.Args...)
	if r.Detached {
		cmd = exec.Command(r.Program, r.Args...)
	}
	cmd.Env = append([]string{}, os.Environ()...)
	for i := len(cmd.Env) - 1; i >= 0; i-- {
		if strings.HasPrefix(strings.ToUpper(cmd.Env[i]), "WSL_UTF8=") {
			cmd.Env = append(cmd.Env[:i], cmd.Env[i+1:]...)
		}
	}
	cmd.Env = append(cmd.Env, "WSL_UTF8=1")
	configureProcess(cmd, r.Visible)
	cmd.Stdin = bytes.NewReader(r.Input)
	out := &cappedBuffer{limit: captureLimit}
	errout := &cappedBuffer{limit: captureLimit}
	// os/exec 为两个独立管道并发复制输出，避免单管道阻塞。
	cmd.Stdout = out
	cmd.Stderr = errout
	if r.Detached {
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Start(); err != nil {
			return Result{ExitCode: -1}, err
		}
		go func() { _ = cmd.Wait() }()
		return Result{}, nil
	}
	err := cmd.Run()
	code := 0
	if err != nil {
		code = -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return Result{Stdout: out.Bytes(), Stderr: errout.Bytes(), ExitCode: code, Truncated: out.truncated || errout.truncated}, err
}

// Describe 便于错误信息里带上截断提示。
func (r Result) Describe() string {
	if r.Truncated {
		return fmt.Sprintf("输出已截断（单路上限 %d 字节）", captureLimit)
	}
	return ""
}

// OpenURL hands a validated HTTPS address to the Windows desktop URL handler.
func OpenURL(ctx context.Context, runner Runner, address string) error {
	if !strings.HasPrefix(address, "https://") || strings.ContainsAny(address, "\"\r\n") {
		return fmt.Errorf("invalid URL")
	}
	_, err := runner.Run(ctx, Request{Program: "rundll32.exe", Args: []string{"url.dll,FileProtocolHandler", address}, Detached: true})
	return err
}
