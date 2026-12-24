package app

import (
	"context"
	"strings"

	"lite-wsl/internal/wsl"
)

type resourceIssueKind int

const (
	resourceIssueService resourceIssueKind = iota
	resourceIssueSample
	resourceIssueOther
	resourceIssueStopped
	resourceIssueFormat
	resourceIssuePermission
	resourceIssueUnavailable
	resourceIssueFeature
	resourceIssueVirtualization
	resourceIssueCanceled
)

type resourceIssue struct {
	Name string
	Kind resourceIssueKind
	Raw  string
}

// restartableResourceIssue 只在 WSL 或发行版执行采样失败时建议重启；
// 权限、功能未启用或输出格式问题重启 WSL 无法解决，不应误导用户。
func restartableResourceIssue(kind resourceIssueKind) bool {
	switch kind {
	case resourceIssueService, resourceIssueSample, resourceIssueOther:
		return true
	}
	return false
}

func classifyResourceFailure(detail string) resourceIssueKind {
	lower := strings.ToLower(detail)
	switch {
	case strings.Contains(lower, "已取消") || strings.Contains(lower, "canceled") || strings.Contains(lower, "cancelled"):
		return resourceIssueCanceled
	case strings.Contains(lower, "未运行") || strings.Contains(lower, "not running"):
		return resourceIssueStopped
	case strings.Contains(lower, "格式无效") || strings.Contains(lower, "parse"):
		return resourceIssueFormat
	case strings.Contains(lower, "未安装 wsl"):
		return resourceIssueUnavailable
	case strings.Contains(lower, "功能未启用") || strings.Contains(lower, "0x8007019e"):
		return resourceIssueFeature
	case strings.Contains(lower, "虚拟化不可用") || strings.Contains(lower, "0x80370102"):
		return resourceIssueVirtualization
	case strings.Contains(lower, "权限不足") || strings.Contains(lower, "0x80070005") || strings.Contains(lower, "accessdenied"):
		return resourceIssuePermission
	case strings.Contains(lower, "查询超时") || strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "timeout"):
		return resourceIssueService
	case strings.Contains(lower, "0xffffffff") || strings.Contains(lower, "4294967295") || strings.Contains(lower, "exit=-1"):
		return resourceIssueService
	case strings.Contains(lower, "exit=") || strings.Contains(lower, "exit status") || strings.Contains(lower, "命令失败"):
		return resourceIssueSample
	default:
		return resourceIssueOther
	}
}

// parseResourceIssues 识别后端生成的 “发行版: 资源采样失败: ...” 列表；
// 其他已有提示（例如测试或自定义后端提供的可读文字）原样保留，避免吞掉未知错误。
func parseResourceIssues(note string) []resourceIssue {
	trimmed := strings.TrimSpace(note)
	if trimmed == "" {
		return nil
	}
	var out []resourceIssue
	for _, part := range strings.Split(trimmed, "; ") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		idx := strings.Index(part, "资源采样失败")
		if idx < 0 {
			out = append(out, resourceIssue{Raw: part})
			continue
		}
		name := ""
		prefix := strings.TrimSpace(part[:idx])
		if strings.HasSuffix(prefix, ":") {
			name = strings.TrimSpace(strings.TrimSuffix(prefix, ":"))
		}
		out = append(out, resourceIssue{Name: name, Kind: classifyResourceFailure(part[idx:])})
	}
	return out
}

func (a *App) resourceIssueCopy(kind resourceIssueKind) (reasonKey, hintKey string) {
	switch kind {
	case resourceIssueService:
		return "WSL is failing or not responding", "It may have crashed or its service failed; try restarting WSL."
	case resourceIssueSample:
		return "The resource sampling command failed inside the distribution", "WSL or the distribution may be temporarily unhealthy; restart WSL if this persists."
	case resourceIssueStopped:
		return "The distribution is not running", "Start the distribution to resume resource sampling."
	case resourceIssueFormat:
		return "The sampling output could not be parsed", "The app may not understand this WSL output; no system data was changed. Update the app or report it."
	case resourceIssuePermission:
		return "This account cannot access WSL", "Check account permissions or the WSL service configuration; restarting WSL usually will not fix this."
	case resourceIssueUnavailable:
		return "WSL is not installed or unavailable", "Check that Windows Subsystem for Linux is installed and enabled."
	case resourceIssueFeature:
		return "The Windows WSL feature is not enabled", "Enable WSL in Windows Features and restart Windows."
	case resourceIssueVirtualization:
		return "Virtualization is unavailable", "Enable virtualization in firmware or check the Virtual Machine Platform feature."
	case resourceIssueCanceled:
		return "Resource sampling was canceled", "The operation did not finish; refresh the resource data to try again."
	default:
		return "Resource sampling could not complete", "Check that the distribution is healthy; restart WSL if the failure persists."
	}
}

type resourceNoticeGroup struct {
	kind  resourceIssueKind
	names []string
	raw   string
}

// resourceNotice 把原始退出码转换为用户能理解的原因与建议；原始错误只保留在内存中
// 用于去重与日志之外的状态判断，不再直接暴露到周期提示里。
func (a *App) resourceNotice() string {
	var parts []string
	var groups []resourceNoticeGroup
	index := map[resourceIssueKind]int{}
	for _, issue := range parseResourceIssues(a.ResourceNote) {
		if issue.Raw != "" {
			groups = append(groups, resourceNoticeGroup{raw: issue.Raw})
			continue
		}
		if i, ok := index[issue.Kind]; ok {
			groups[i].names = append(groups[i].names, issue.Name)
			continue
		}
		index[issue.Kind] = len(groups)
		groups = append(groups, resourceNoticeGroup{kind: issue.Kind, names: []string{issue.Name}})
	}
	for _, group := range groups {
		if group.raw != "" {
			parts = append(parts, group.raw)
			continue
		}
		subject := strings.TrimSpace(group.names[0])
		if len(group.names) > 1 {
			subject = a.t("%d distributions", len(group.names))
		}
		reasonKey, hintKey := a.resourceIssueCopy(group.kind)
		if subject == "" {
			parts = append(parts, a.t("%s. %s", a.t(reasonKey), a.t(hintKey)))
			continue
		}
		parts = append(parts, a.t("%s: %s. %s", subject, a.t(reasonKey), a.t(hintKey)))
	}
	if a.ResourceTimeout {
		parts = append(parts, a.t("Sampling timed out; the system may be busy or unresponsive. Retry later, and restart WSL if this keeps happening."))
	}
	return strings.Join(parts, " ")
}

func (a *App) resourceFailureNeedsRestart(note string, timeout bool) bool {
	if timeout {
		return true
	}
	for _, issue := range parseResourceIssues(note) {
		if issue.Raw == "" && restartableResourceIssue(issue.Kind) {
			return true
		}
	}
	return false
}

func resourceFailureSignature(note string, timeout bool) string {
	return strings.TrimSpace(note) + "\x00" + map[bool]string{true: "timeout", false: "sample"}[timeout]
}

// trackResourceFailure 累计连续可恢复故障；只有采样成功时清除去重标记，
// 让用户“稍后手动重启”后不会每个轮询周期重复弹窗，恢复后再次故障才重新提示。
func (a *App) trackResourceFailure(note string, timeout bool) {
	if !a.resourceFailureNeedsRestart(note, timeout) {
		a.ResourceFailure = 0
		if strings.TrimSpace(note) == "" && !timeout {
			a.ResourcePrompted = ""
		}
		return
	}
	if a.ResourceFailure < 2 {
		a.ResourceFailure++
	}
}

func (a *App) runningDistroNames() []string {
	var names []string
	for _, d := range a.Distros {
		if d.State == wsl.Running {
			names = append(names, d.Name)
		}
	}
	return names
}

// localizeFailureReason 为重启操作失败提供类别文案，不把原始退出码直接塞回界面。
func (a *App) localizeFailureReason(raw string) string {
	kind := classifyResourceFailure(raw)
	reasonKey, _ := a.resourceIssueCopy(kind)
	return a.t(reasonKey)
}

func (a *App) maybeOfferWSLRestart() bool {
	if a.ResourceRestarting || a.ResourceFailure < 2 || !a.NeedsResourceSample() {
		return false
	}
	if a.Confirm != nil || a.SettingsOpen || a.ActionEditorOpen || a.CommandPaletteOpen || a.WSLConfigEditorOpen || a.ManageModalOp != "" {
		return false
	}
	sig := resourceFailureSignature(a.ResourceNote, a.ResourceTimeout)
	if a.ResourcePrompted == sig {
		return false
	}
	a.ResourcePrompted = sig
	a.Confirm = &Confirm{Kind: "restartwsl", Names: a.runningDistroNames()}
	return true
}

// restartWSL 执行全局 WSL 关闭并用只读列表调用重新初始化；不会自动启动任何发行版。
func (a *App) restartWSL() {
	if a.ResourceRestarting {
		return
	}
	if a.Tasks != nil && a.Tasks.BusyAny() {
		a.Toast = a.t("A task is still running. Wait for it to finish or cancel it before restarting WSL.")
		return
	}
	a.ResourceRestarting = true
	a.Toast = a.t("Restarting WSL…")
	async(a, func(ctx context.Context) (bool, error) {
		if err := a.Backend.Lifecycle(ctx, "shutdown", wsl.Distro{}); err != nil {
			return false, err
		}
		_, err := a.Backend.List(ctx)
		return err == nil, err
	}, func(_ bool, err error) {
		a.ResourceRestarting = false
		if err != nil {
			a.Toast = a.t("Failed to restart WSL: %s", a.localizeFailureReason(err.Error()))
			return
		}
		a.ResourceFailure = 0
		a.ResourcePrompted = ""
		a.ResourceNote = ""
		a.ResourceTimeout = false
		a.Resources = map[string]wsl.Resources{}
		a.ResourceHistory = map[string]*distroResourceHistory{}
		a.RebuildResourceLabels()
		a.Toast = a.t("WSL has been restarted.")
		a.Refresh()
	})
}
