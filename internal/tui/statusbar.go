package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"opsdoctor/pkg/models"
)

func RenderStatusbar(currentTool string, activePanel string, tasks []*models.Task, width int) string {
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

	// Panel focus text
	focusText := fmt.Sprintf(" FOCUS: %s ", strings.ToUpper(activePanel))
	focusStyle := lipgloss.NewStyle().Background(ColorPrimary).Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
	renderedFocus := focusStyle.Render(focusText)

	// Tool text
	toolText := fmt.Sprintf(" TOOL: %s ", strings.ToUpper(currentTool))
	toolStyle := lipgloss.NewStyle().Background(lipgloss.Color("#313244")).Foreground(lipgloss.Color("#CDD6F4"))
	renderedTool := toolStyle.Render(toolText)

	// Stats segment
	statsText := fmt.Sprintf(" > %d | OK %d | !! %d | XX %d ", running, success, warning, failed)
	statsStyle := lipgloss.NewStyle().Foreground(ColorMuted)
	renderedStats := statsStyle.Render(statsText)

	// Quick Help segment (right-aligned)
	helpText := "Press [?] Help | [Ctrl+N] New Task | [a] AI Diagnostics | [Tab] Focus | [q] Quit "
	helpStyle := lipgloss.NewStyle().Foreground(ColorMuted)
	renderedHelp := helpStyle.Render(helpText)

	// Calculate gaps
	leftWidth := lipgloss.Width(renderedFocus) + lipgloss.Width(renderedTool) + lipgloss.Width(renderedStats)
	rightWidth := lipgloss.Width(renderedHelp)
	gapWidth := width - leftWidth - rightWidth
	gapSpace := ""
	if gapWidth > 0 {
		gapSpace = strings.Repeat(" ", gapWidth)
	}

	barContent := renderedFocus + renderedTool + renderedStats + gapSpace + renderedHelp
	return StyleStatusbar.Width(width).Render(barContent)
}
