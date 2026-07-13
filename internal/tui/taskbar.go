package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"opsdoctor/pkg/models"
)

func RenderTaskbar(tasks []*models.Task, selectedTaskID string, active bool, width int, height int) string {
	var sb strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
	sb.WriteString(titleStyle.Render("⚡ TASK MANAGER (Multitasking Pool)"))
	sb.WriteString("\n\n")

	if len(tasks) == 0 {
		sb.WriteString(StyleSidebarItem.Render("No active or past tasks in this session. Press Ctrl+N to launch a new tool."))
		content := sb.String()
		lines := strings.Count(content, "\n")
		if lines < height-2 {
			content += strings.Repeat("\n", (height-2)-lines)
		}
		if active {
			return StyleTaskbarActive.Width(width - 4).Height(height).Render(content)
		}
		return StyleTaskbar.Width(width - 4).Height(height).Render(content)
	}

	// Columns: ID (short), Tool, Target, Status, Progress, Elapsed
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary)
	header := fmt.Sprintf("%-8s │ %-15s │ %-25s │ %-10s │ %-15s │ %-8s", "ID", "Tool", "Target", "Status", "Progress", "Duration")
	sb.WriteString(headerStyle.Render(header))
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render(strings.Repeat("─", len(header))))
	sb.WriteString("\n")

	// Calculate max rows that fit: height - 2 (title) - 2 (header + separator) - 1 (margin) = height - 5
	maxRows := height - 5
	if maxRows < 1 {
		maxRows = 1
	}

	// Show most recent tasks first, limited to maxRows
	startIdx := 0
	if len(tasks) > maxRows {
		startIdx = len(tasks) - maxRows
	}
	visibleTasks := tasks[startIdx:]

	for _, task := range visibleTasks {
		shortID := ""
		if len(task.ID) > 6 {
			shortID = task.ID[:6]
		} else {
			shortID = task.ID
		}

		statusBadge := ""
		switch task.Status {
		case models.StatusQueued:
			statusBadge = StyleBadgeMuted.Render(" QUEUED ")
		case models.StatusRunning:
			statusBadge = StyleBadgeInfo.Render(" RUNNING")
		case models.StatusSuccess:
			statusBadge = StyleBadgeSuccess.Render(" SUCCESS")
		case models.StatusWarning:
			statusBadge = StyleBadgeWarning.Render(" WARNING")
		case models.StatusFailed:
			statusBadge = StyleBadgeError.Render(" FAILED ")
		case models.StatusCancelled:
			statusBadge = StyleBadgeMuted.Render(" CANCEL ")
		case models.StatusTimeout:
			statusBadge = StyleBadgeError.Render(" TIMEOUT")
		default:
			statusBadge = StyleBadgeMuted.Render(" UNKNOWN")
		}

		// Progress bar
		progressBarWidth := 10
		filledWidth := int(task.Progress * float64(progressBarWidth))
		if filledWidth > progressBarWidth {
			filledWidth = progressBarWidth
		}
		emptyWidth := progressBarWidth - filledWidth
		progressBar := fmt.Sprintf("[%s%s] %3.0f%%",
			lipgloss.NewStyle().Foreground(ColorSecondary).Render(strings.Repeat("█", filledWidth)),
			strings.Repeat(" ", emptyWidth),
			task.Progress*100,
		)

		elapsed := task.ElapsedTime
		if task.Status == models.StatusRunning {
			elapsed = time.Since(task.StartTime)
		}
		durationStr := fmt.Sprintf("%.2fs", elapsed.Seconds())

		// Format target (truncate if long)
		targetStr := task.Target
		if len(targetStr) > 23 {
			targetStr = targetStr[:20] + "..."
		}

		row := fmt.Sprintf("%-8s │ %-15s │ %-25s │ %-10s │ %-15s │ %-8s",
			shortID, task.Type, targetStr, statusBadge, progressBar, durationStr)

		if task.ID == selectedTaskID {
			selectedStyle := lipgloss.NewStyle().Background(lipgloss.Color("#2E2E3E")).Bold(true)
			sb.WriteString(selectedStyle.Render("➔ " + row))
		} else {
			sb.WriteString("  " + row)
		}
		sb.WriteString("\n")
	}

	content := sb.String()
	lines := strings.Count(content, "\n")
	if lines < height-2 {
		content += strings.Repeat("\n", (height-2)-lines)
	}

	if active {
		return StyleTaskbarActive.Width(width - 4).Height(height).Render(content)
	}
	return StyleTaskbar.Width(width - 4).Height(height).Render(content)
}
