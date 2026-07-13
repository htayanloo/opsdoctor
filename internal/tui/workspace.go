package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"opsdoctor/internal/config"
	"opsdoctor/pkg/models"
)

type WorkspaceTab string

type monitorItem struct {
	ID        int64
	Host      string
	Tools     []string
	Interval  int
	Enabled   bool
	ToolStats map[string]string
}

const (
	TabSummary WorkspaceTab = "Summary"
	TabDetails WorkspaceTab = "Details"
	TabRaw     WorkspaceTab = "Raw"
)

func RenderWorkspace(toolName string, selectedTask *models.Task, activeTab WorkspaceTab, active bool, width int, height int, allTasks []*models.Task, viewportContent string, cfg *config.Config) string {
	var sb strings.Builder

	// Top Title Bar
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
	sb.WriteString(titleStyle.Render("📂 WORKSPACE ── " + strings.ToUpper(toolName)))
	sb.WriteString("\n\n")

	// Render Special Screens
	switch toolName {
	case "Dashboard":
		renderDashboard(&sb, allTasks, width, height)
		return buildWorkspaceBorder(sb.String(), active, width, height)
	case "Settings":
		renderSettings(&sb, cfg, width, height)
		return buildWorkspaceBorder(sb.String(), active, width, height)
	case "History":
		renderHistory(&sb, allTasks, width, height)
		return buildWorkspaceBorder(sb.String(), active, width, height)
	case "Task Manager":
		renderTaskManager(&sb, allTasks, width, height)
		return buildWorkspaceBorder(sb.String(), active, width, height)
	}

	// For ordinary checkers, display active task data if available
	if selectedTask == nil {
		sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render(
			fmt.Sprintf("No active task data for %s.\n\nPress [Ctrl+N] to create and run a new test.", toolName),
		))
		return buildWorkspaceBorder(sb.String(), active, width, height)
	}

	// Render Tabs for Ordinary Checkers
	renderTabs(&sb, activeTab)

	// Render Task Meta (Status, Target, Time)
	sb.WriteString("\n")
	renderTaskMeta(&sb, selectedTask)
	sb.WriteString("\n")

	// Render View Content
	switch activeTab {
	case TabSummary:
		renderSummaryView(&sb, selectedTask, width)
	case TabDetails:
		sb.WriteString(viewportContent)
	case TabRaw:
		sb.WriteString(viewportContent)
	}

	return buildWorkspaceBorder(sb.String(), active, width, height)
}

func RenderWorkspaceWithMonitors(toolName string, selectedTask *models.Task, activeTab WorkspaceTab, active bool, width int, height int, allTasks []*models.Task, viewportContent string, cfg *config.Config, monitors []monitorItem) string {
	if toolName == "Dashboard" {
		var sb strings.Builder
		titleStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
		sb.WriteString(titleStyle.Render("📂 WORKSPACE ── DASHBOARD"))
		sb.WriteString("\n\n")
		renderDashboardWithMonitors(&sb, allTasks, monitors, width, height)
		return buildWorkspaceBorder(sb.String(), active, width, height)
	}
	return RenderWorkspace(toolName, selectedTask, activeTab, active, width, height, allTasks, viewportContent, cfg)
}

func buildWorkspaceBorder(content string, active bool, width int, height int) string {
	targetHeight := height - 4
	if targetHeight < 20 {
		targetHeight = 20
	}
	lines := strings.Count(content, "\n")
	if lines < targetHeight {
		content += strings.Repeat("\n", targetHeight-lines)
	}

	if active {
		return StyleWorkspaceActive.Width(width).Height(targetHeight).Render(content)
	}
	return StyleWorkspace.Width(width).Height(targetHeight).Render(content)
}

func renderTabs(sb *strings.Builder, activeTab WorkspaceTab) {
	tabStyle := lipgloss.NewStyle().Padding(0, 2).Foreground(ColorMuted)
	activeTabStyle := lipgloss.NewStyle().Padding(0, 2).Bold(true).Foreground(ColorPrimary).Background(lipgloss.Color("#2E2E3E"))

	tabs := []WorkspaceTab{TabSummary, TabDetails, TabRaw}
	var renderedTabs []string

	for _, tab := range tabs {
		shortcut := ""
		switch tab {
		case TabSummary:
			shortcut = "[S]"
		case TabDetails:
			shortcut = "[D]"
		case TabRaw:
			shortcut = "[L]"
		}

		label := fmt.Sprintf("%s %s", shortcut, tab)
		if tab == activeTab {
			renderedTabs = append(renderedTabs, activeTabStyle.Render(label))
		} else {
			renderedTabs = append(renderedTabs, tabStyle.Render(label))
		}
	}

	sb.WriteString(strings.Join(renderedTabs, " │ "))
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render(strings.Repeat("─", 60)))
	sb.WriteString("\n")
}

func renderTaskMeta(sb *strings.Builder, task *models.Task) {
	metaStyle := lipgloss.NewStyle().Foreground(ColorMuted)
	sb.WriteString(metaStyle.Render(fmt.Sprintf("Target: %s  │  Status: %s  │  Progress: %.0f%%  │  ID: %s",
		task.Target, task.Status, task.Progress*100, task.ID)))
	sb.WriteString("\n")
}

func renderSummaryView(sb *strings.Builder, task *models.Task, width int) {
	if task.Result == nil {
		sb.WriteString("\n[Waiting for results...]\n")
		return
	}

	scoreColor := ColorSuccess
	if task.Result.HealthScore < 60 {
		scoreColor = ColorError
	} else if task.Result.HealthScore < 90 {
		scoreColor = ColorWarning
	}

	scoreBox := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(scoreColor).
		Padding(1, 3).
		Render(fmt.Sprintf("HEALTH SCORE: %d/100", task.Result.HealthScore))

	sb.WriteString("\n")
	sb.WriteString(scoreBox)
	sb.WriteString("\n\n")

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Summary Result:\n"))
	sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4")).Render("  " + task.Result.Summary))
	sb.WriteString("\n\n")

	// Render Findings
	if len(task.Result.Findings) > 0 {
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("⚠️ DIAGNOSTIC FINDINGS:\n"))
		for _, finding := range task.Result.Findings {
			badge := ""
			switch finding.Severity {
			case models.SeverityCritical:
				badge = StyleBadgeError.Render(" CRITICAL ")
			case models.SeverityWarning:
				badge = StyleBadgeWarning.Render(" WARNING ")
			default:
				badge = StyleBadgeInfo.Render(" INFO ")
			}

			sb.WriteString(fmt.Sprintf("\n  %s  %s: %s\n", badge, lipgloss.NewStyle().Bold(true).Render(finding.Title), finding.Description))
			sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  Suggestion: " + finding.Suggestion + "\n"))
		}
	} else {
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSuccess).Render("✔ No issues detected. The target is healthy.\n"))
	}
}


func renderDashboard(sb *strings.Builder, tasks []*models.Task, width int, height int) {
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("🚀 OPSDOCTOR DEVOPS WORKBENCH"))
	sb.WriteString("\n\n")
	sb.WriteString("Welcome to OpsDoctor, the professional Go TUI diagnostics toolbox.\n")
	sb.WriteString("Run concurrent DNS checks, SSL handshakes, and network checks easily.\n\n")

	running, success, warning, failed := 0, 0, 0, 0
	for _, t := range tasks {
		switch t.Status {
		case models.StatusRunning:
			running++
		case models.StatusSuccess:
			success++
		case models.StatusWarning:
			warning++
		case models.StatusFailed:
			failed++
		}
	}

	// Summary Cards
	cardStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorMuted).Padding(1, 2).MarginRight(2)

	c1 := cardStyle.BorderForeground(ColorSecondary).Render(fmt.Sprintf("🏃 RUNNING\n   %d", running))
	c2 := cardStyle.BorderForeground(ColorSuccess).Render(fmt.Sprintf("✔ SUCCESS\n   %d", success))
	c3 := cardStyle.BorderForeground(ColorWarning).Render(fmt.Sprintf("⚠️ WARNING\n   %d", warning))
	c4 := cardStyle.BorderForeground(ColorError).Render(fmt.Sprintf("❌ FAILED\n   %d", failed))

	cardsRow := lipgloss.JoinHorizontal(lipgloss.Top, c1, c2, c3, c4)
	sb.WriteString(cardsRow)
	sb.WriteString("\n\n")

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Getting Started & Key Shortcuts:\n"))
	sb.WriteString("  • Press [Ctrl+N] to queue a new task.\n")
	sb.WriteString("  • Use [Tab] or [Shift+Tab] to switch focus between Panels.\n")
	sb.WriteString("  • In Task Manager panel, select tasks to view results.\n")
	sb.WriteString("  • Press [?] to toggle full help shortcuts overlay.\n")
	sb.WriteString("  • Press [q] to exit application safely.\n")
}

func renderDashboardWithMonitors(sb *strings.Builder, tasks []*models.Task, monitors []monitorItem, width int, height int) {
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("🚀 OPSDOCTOR DEVOPS WORKBENCH"))
	sb.WriteString("\n\n")

	running, success, warning, failed := 0, 0, 0, 0
	for _, t := range tasks {
		switch t.Status {
		case models.StatusRunning:
			running++
		case models.StatusSuccess:
			success++
		case models.StatusWarning:
			warning++
		case models.StatusFailed:
			failed++
		}
	}

	cardStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorMuted).Padding(1, 2).MarginRight(2)

	c1 := cardStyle.BorderForeground(ColorSecondary).Render(fmt.Sprintf("🏃 RUNNING\n   %d", running))
	c2 := cardStyle.BorderForeground(ColorSuccess).Render(fmt.Sprintf("✔ SUCCESS\n   %d", success))
	c3 := cardStyle.BorderForeground(ColorWarning).Render(fmt.Sprintf("⚠️ WARNING\n   %d", warning))
	c4 := cardStyle.BorderForeground(ColorError).Render(fmt.Sprintf("❌ FAILED\n   %d", failed))

	cardsRow := lipgloss.JoinHorizontal(lipgloss.Top, c1, c2, c3, c4)
	sb.WriteString(cardsRow)
	sb.WriteString("\n\n")

	// Monitor list
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render("📡 MONITORED HOSTS"))
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("Press [a] to add host │ [d] to delete selected │ [e] to toggle enable"))
	sb.WriteString("\n\n")

	// Collect all unique tools across monitors
	allToolsSet := make(map[string]bool)
	for _, m := range monitors {
		for _, t := range m.Tools {
			allToolsSet[t] = true
		}
	}
	var allTools []string
	for t := range allToolsSet {
		allTools = append(allTools, t)
	}
	// Sort tools deterministically
	sortedTools := []string{"Ping Doctor", "Traceroute", "DNS Checker", "SSL Checker", "HTTP Inspector", "TCP Port Checker"}
	var orderedTools []string
	for _, st := range sortedTools {
		if allToolsSet[st] {
			orderedTools = append(orderedTools, st)
		}
	}
	for _, t := range allTools {
		found := false
		for _, ot := range orderedTools {
			if ot == t {
				found = true
				break
			}
		}
		if !found {
			orderedTools = append(orderedTools, t)
		}
	}

	// Table header
	colW := 12
	hostW := 20
	intW := 8

	sep := "-"
	vline := "|"

	// Helper: build separator line
	buildSep := func(left, mid, right string) string {
		var b strings.Builder
		b.WriteString(left)
		b.WriteString(strings.Repeat(sep, hostW))
		for range orderedTools {
			b.WriteString(mid)
			b.WriteString(strings.Repeat(sep, colW))
		}
		b.WriteString(mid)
		b.WriteString(strings.Repeat(sep, intW))
		b.WriteString(right)
		return b.String()
	}

	// Helper: format cell
	cell := func(s string, w int) string {
		if len(s) > w {
			s = s[:w-3] + "..."
		}
		return fmt.Sprintf("%-*s", w, s)
	}

	// Top border
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + buildSep("+", "+", "+")))
	sb.WriteString("\n")

	// Header row
	hdr := "  " + cell("HOST", hostW)
	for _, tool := range orderedTools {
		short := tool
		if len(short) > colW {
			short = short[:colW]
		}
		hdr += vline + cell(short, colW)
	}
	hdr += vline + cell("INTERVAL", intW)
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(hdr))
	sb.WriteString("\n")

	// Mid separator
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + buildSep("+", "+", "+")))
	sb.WriteString("\n")

	// Data rows
	for i, m := range monitors {
		prefix := "  "
		if i == 0 {
			prefix = "-> "
		}

		hostColor := ColorMuted
		if m.Enabled {
			hostColor = ColorSecondary
		}
		hostStr := cell(m.Host, hostW)

		row := prefix + lipgloss.NewStyle().Bold(true).Foreground(hostColor).Render(hostStr)

		for _, tool := range orderedTools {
			icon := "  "
			ic := ColorMuted

			hasTool := false
			for _, t := range m.Tools {
				if t == tool {
					hasTool = true
					break
				}
			}

			if hasTool && m.ToolStats != nil {
				if status, ok := m.ToolStats[tool]; ok {
					switch status {
					case "Success":
						icon = "OK"
						ic = ColorSuccess
					case "Warning":
						icon = "!!"
						ic = ColorWarning
					case "Failed":
						icon = "XX"
						ic = ColorError
					}
				} else {
					icon = ".."
				}
			} else if !hasTool {
				icon = "  "
			} else {
				icon = ".."
			}

			content := icon + strings.Repeat(" ", colW-len(icon))
			row += vline + lipgloss.NewStyle().Foreground(ic).Render(content)
		}

		intervalMin := m.Interval / 60
		intervalSec := m.Interval % 60
		intervalStr := ""
		if intervalMin > 0 {
			intervalStr = fmt.Sprintf("%dm", intervalMin)
		}
		if intervalSec > 0 {
			intervalStr += fmt.Sprintf("%ds", intervalSec)
		}
		row += vline + lipgloss.NewStyle().Foreground(ColorSecondary).Render(cell(intervalStr, intW))

		sb.WriteString(row)
		sb.WriteString("\n")
	}

	// Bottom border
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + buildSep("+", "+", "+")))
	sb.WriteString("\n\n")

	// Legend
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  "))
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorSuccess).Render("OK = success"))
	sb.WriteString("  ")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorWarning).Render("!! = warning"))
	sb.WriteString("  ")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorError).Render("XX = failed"))
	sb.WriteString("  ")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render(".. = pending"))
}

func renderSettings(sb *strings.Builder, cfg *config.Config, width int, height int) {
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("🛠️ APPLICATION CONFIGURATION"))
	sb.WriteString("\n\n")
	sb.WriteString("Current settings (loaded from config.yaml and environment):\n\n")

	aiStatus := "Disabled"
	if cfg.AI.Enabled {
		aiStatus = "Enabled"
	}

	apiKeyMasked := "Not Configured"
	if cfg.AI.APIKey != "" {
		apiKeyMasked = "********"
	}

	settings := [][]string{
		{"Theme", cfg.Theme},
		{"Worker Pool Size", fmt.Sprintf("%d Workers", cfg.WorkerCount)},
		{"SSL Warning Days", fmt.Sprintf("%d days", cfg.SSLExpiryWarningDays)},
		{"Ping Interval", fmt.Sprintf("%dms", cfg.PingIntervalMs)},
		{"SQLite History", "Enabled (Saved in ~/.config/opsdoctor/history.db)"},
		{"AI Diagnostics", aiStatus},
		{"AI Provider", cfg.AI.Provider},
		{"AI Model Name", cfg.AI.Model},
		{"AI Base URL", cfg.AI.BaseURL},
		{"AI API Secret Key", apiKeyMasked},
	}

	for _, s := range settings {
		sb.WriteString(fmt.Sprintf("  • %-25s : %s\n", lipgloss.NewStyle().Bold(true).Render(s[0]), s[1]))
	}

	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true).Render("Press [c] to Configure AI Settings directly in TUI"))
	sb.WriteString("\n")
}

func renderHistory(sb *strings.Builder, tasks []*models.Task, width int, height int) {
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("📜 SESSION DIAGNOSTICS HISTORY"))
	sb.WriteString("\n\n")
	sb.WriteString("This panel lists diagnostic tasks executed during the current session.\n")
	sb.WriteString("In Phase 2, this will persist to SQLite database across runs.\n\n")

	running, success, warning, failed := 0, 0, 0, 0
	for _, t := range tasks {
		switch t.Status {
		case models.StatusRunning:
			running++
		case models.StatusSuccess:
			success++
		case models.StatusWarning:
			warning++
		case models.StatusFailed:
			failed++
		}
	}

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Session Stats:\n"))
	sb.WriteString(fmt.Sprintf("  • Total Tasks Executed : %d\n", len(tasks)))
	sb.WriteString(fmt.Sprintf("  • Successful Checks    : %d\n", success))
	sb.WriteString(fmt.Sprintf("  • Warnings Flagged     : %d\n", warning))
	sb.WriteString(fmt.Sprintf("  • Failed Runs          : %d\n", failed))
	sb.WriteString(fmt.Sprintf("  • Actively Running     : %d\n\n", running))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("History Operations:\n"))
	sb.WriteString("  • Navigate down to the Task Manager panel to select and inspect history items.\n")
	sb.WriteString("  • Press [r] to rerun the highlighted test.\n")
	sb.WriteString("  • Press [x] to delete the selected task from history.\n")
}

func renderTaskManager(sb *strings.Builder, tasks []*models.Task, width int, height int) {
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("⚙️ CONCURRENT TASK MANAGER"))
	sb.WriteString("\n\n")
	sb.WriteString("OpsDoctor runs network probes asynchronously using a Go Worker Pool.\n")
	sb.WriteString("This ensures network blocking operations never freeze the user interface.\n\n")

	running := 0
	for _, t := range tasks {
		if t.Status == models.StatusRunning {
			running++
		}
	}

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Worker Pool Status:\n"))
	sb.WriteString(fmt.Sprintf("  • Worker Pool Size     : 4 Goroutine Workers\n"))
	sb.WriteString(fmt.Sprintf("  • Active Tasks Running : %d\n", running))
	sb.WriteString(fmt.Sprintf("  • Total Queue Capacity : 100 Channels Buffer\n\n"))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Management Tips:\n"))
	sb.WriteString("  • Navigate down to the Task Manager panel below to select a task.\n")
	sb.WriteString("  • Press [Ctrl+C] to cancel a selected task that is currently running.\n")
	sb.WriteString("  • Use [d] (Details) or [l] (Logs) to inspect task progress in real time.\n")
}
