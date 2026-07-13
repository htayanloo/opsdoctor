package tui

import (
	"fmt"
	"opsdoctor/pkg/models"

	"github.com/charmbracelet/lipgloss"
)

func (m MainModel) View() string {
	// If screen size is too small, prompt user to enlarge terminal
	if m.Width < 80 || m.Height < 24 {
		return lipgloss.NewStyle().
			Foreground(ColorError).
			Bold(true).
			Render(fmt.Sprintf("Terminal size too small (%dx%d).\nPlease enlarge your terminal to at least 80x24.", m.Width, m.Height))
	}

	// 1. Sidebar rendering
	sidebarActive := m.ActivePanel == PanelSidebar
	sidebarView := RenderSidebar(m.SidebarIndex, sidebarActive, m.Height)

	// 2. Right Workspace & Taskbar rendering
	rightWidth := m.Width - lipgloss.Width(sidebarView) - 2
	if rightWidth < 40 {
		rightWidth = 40
	}

	// Find the currently active task for workspace
	var currentTask *models.Task
	if m.SelectedTaskID != "" {
		for _, t := range m.AllTasks {
			if t.ID == m.SelectedTaskID {
				currentTask = t
				break
			}
		}
	}

	workspaceActive := m.ActivePanel == PanelWorkspace
	taskbarHeight := 8
	workspaceHeight := m.Height - taskbarHeight - 4
	if workspaceHeight < 10 {
		workspaceHeight = 10
	}

	viewportContent := ""
	if m.WorkspaceTab == TabRaw || m.WorkspaceTab == TabDetails {
		m.Viewport.Width = rightWidth - 4
		m.Viewport.Height = workspaceHeight - 10
		if m.Viewport.Height < 5 {
			m.Viewport.Height = 5
		}
		viewportContent = m.Viewport.View()
	}

	workspaceView := RenderWorkspaceWithMonitors(
		ToolsList[m.SidebarIndex],
		currentTask,
		m.WorkspaceTab,
		workspaceActive,
		rightWidth,
		workspaceHeight,
		m.AllTasks,
		viewportContent,
		m.Config,
		m.MonitorItems,
	)

	taskbarActive := m.ActivePanel == PanelTaskbar
	taskbarView := RenderTaskbar(
		m.AllTasks,
		m.SelectedTaskID,
		taskbarActive,
		rightWidth,
		taskbarHeight,
	)

	// Stack workspace and taskbar vertically
	rightPane := lipgloss.JoinVertical(
		lipgloss.Left,
		workspaceView,
		taskbarView,
	)

	// Combine sidebar and right pane horizontally
	mainLayout := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebarView,
		rightPane,
	)

	// 3. Render optional Toast notification above Status bar
	toastView := ""
	if m.Toast != nil {
		toastView = RenderToast(m.Toast, m.Width)
	}

	// 4. Status Bar
	statusbarView := RenderStatusbar(
		ToolsList[m.SidebarIndex],
		string(m.ActivePanel),
		m.AllTasks,
		m.Width,
	)

	// Stack everything: Main Layout -> Toast -> Statusbar
	var finalView string
	if toastView != "" {
		finalView = lipgloss.JoinVertical(
			lipgloss.Left,
			mainLayout,
			toastView,
			statusbarView,
		)
	} else {
		finalView = lipgloss.JoinVertical(
			lipgloss.Left,
			mainLayout,
			statusbarView,
		)
	}

	// 5. Render Modals over the entire screen
	if m.ShowModal == ModalHelp {
		return RenderHelpModal(m.Width, m.Height)
	} else if m.ShowModal == ModalNewTask {
		return m.NewTaskForm.Render(m.Width, m.Height)
	} else if m.ShowModal == ModalClipboardSelect {
		return m.renderClipboardSelectModal(m.Width, m.Height)
	} else if m.ShowModal == ModalAIAnalyze {
		return m.renderAIAnalyzeModal(m.Width, m.Height)
	} else if m.ShowModal == ModalAIConfig {
		return m.AIConfigForm.Render(m.Width, m.Height)
	} else if m.ShowModal == ModalAddMonitor {
		return m.AddMonitorForm.Render(m.Width, m.Height)
	}

	return finalView
}
