package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"opsdoctor/internal/ai"
	"opsdoctor/internal/history"
	"opsdoctor/pkg/models"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		// Resize viewport
		m.Viewport.Width = msg.Width - 32
		m.Viewport.Height = msg.Height - 12
		return m, nil

	case spinner.TickMsg:
		m.Spinner, cmd = m.Spinner.Update(msg)
		return m, cmd

	case ClearToastMsg:
		if m.Toast != nil && m.Toast.ExpiresAt.Equal(msg.Timestamp) {
			m.Toast = nil
		}
		return m, nil

	case MonitorUpdateMsg:
		m.loadMonitors()
		return m, nil

	case AIResponseMsg:
		m.ChatLoading = false
		m.ChatInput.SetValue("")
		m.ChatInput.Focus()
		aiMsg := history.ChatMessage{
			TaskID:    m.SelectedTaskID,
			Role:      "assistant",
			Content:   msg.Text,
		}
		m.ChatMessages = append(m.ChatMessages, aiMsg)
		if m.ChatStore != nil {
			m.ChatStore.SaveMessage(m.SelectedTaskID, "assistant", msg.Text)
		}
		m.scrollToBottom()
		return m, m.Spinner.Tick

	case AIErrorMsg:
		m.ChatLoading = false
		m.ChatInput.SetValue("")
		m.ChatInput.Focus()
		errMsg := history.ChatMessage{
			TaskID:    m.SelectedTaskID,
			Role:      "assistant",
			Content:   "Error: " + msg.Err.Error(),
		}
		m.ChatMessages = append(m.ChatMessages, errMsg)
		return m, m.Spinner.Tick

	case TaskUpdateMsg:
		// Find and update or append task
		found := false
		for i, t := range m.AllTasks {
			if t.ID == msg.Task.ID {
				m.AllTasks[i] = msg.Task
				found = true
				break
			}
		}
		if !found {
			m.AllTasks = append(m.AllTasks, msg.Task)
		}

		// Auto-select task if none selected
		if m.SelectedTaskID == "" {
			m.SelectedTaskID = msg.Task.ID
		}

		// Trigger toast on task completion
		if msg.Task.Status == models.StatusSuccess || msg.Task.Status == models.StatusWarning || msg.Task.Status == models.StatusFailed {
			var toastType ToastType
			switch msg.Task.Status {
			case models.StatusSuccess:
				toastType = ToastSuccess
			case models.TaskStatus(models.StatusWarning):
				toastType = ToastWarning
			default:
				toastType = ToastError
			}
			m.showToast(fmt.Sprintf("Task %s completed: %s", msg.Task.ID[:6], msg.Task.ResultSummary), toastType)
		}
		if m.SelectedTaskID == msg.Task.ID {
			m.updateViewportContent()
		}
		return m, nil

	case TaskEventMsg:
		ev := msg.Event
		if ev.Type == models.EventLog {
			m.LogsBuffer[ev.TaskID] = append(m.LogsBuffer[ev.TaskID], ev.Timestamp.Format("15:04:05")+" "+ev.Message)

			// Update view if we are looking at this task
			if m.SelectedTaskID == ev.TaskID {
				m.updateViewportContent()
				if m.WorkspaceTab == TabRaw {
					m.Viewport.GotoBottom()
				}
			}
		}
		return m, nil

	case tea.KeyMsg:
		// Check for global quit even during modals
		if msg.String() == "ctrl+d" {
			return m, tea.Quit
		}

		// Handle Modal keyboard interactions
		if m.ShowModal != ModalNone {
			if msg.String() == "esc" || (msg.String() == "?" && m.ShowModal == ModalHelp) {
				m.ShowModal = ModalNone
				return m, nil
			}

			if m.ShowModal == ModalNewTask {
				if msg.String() == "enter" {
					// Submit New Task
					submitCmd := m.submitForm()
					return m, submitCmd
				}

				// Forward to form
				var formCmd tea.Cmd
				formCmd, _ = m.NewTaskForm.Update(msg)
				return m, formCmd
			}

			if m.ShowModal == ModalClipboardSelect {
				switch msg.String() {
				case "up":
					if m.ClipboardChoiceIndex > 0 {
						m.ClipboardChoiceIndex--
					} else {
						m.ClipboardChoiceIndex = len(m.ClipboardChoices) - 1
					}
				case "down":
					if m.ClipboardChoiceIndex < len(m.ClipboardChoices)-1 {
						m.ClipboardChoiceIndex++
					} else {
						m.ClipboardChoiceIndex = 0
					}
				case "enter":
					submitCmd := m.submitClipboardTask()
					return m, submitCmd
				}
				return m, nil
			}

			if m.ShowModal == ModalAIAnalyze {
				if msg.String() == "esc" {
					m.ShowModal = ModalNone
					m.ChatInput.SetValue("")
					m.ChatInput.Blur()
					return m, nil
				}

				// Always update the textinput first
				var cmd tea.Cmd
				m.ChatInput, cmd = m.ChatInput.Update(msg)

				// Check for enter AFTER updating input
				if msg.String() == "enter" && m.ChatInput.Value() != "" && !m.ChatLoading {
					return m.sendChatMessage()
				}
				if msg.String() == "up" {
					var aiCmd tea.Cmd
					m.AIViewport, aiCmd = m.AIViewport.Update(msg)
					return m, aiCmd
				}
				if msg.String() == "down" {
					var aiCmd tea.Cmd
					m.AIViewport, aiCmd = m.AIViewport.Update(msg)
					return m, aiCmd
				}
				return m, cmd
			}

			if m.ShowModal == ModalAIConfig {
				if msg.String() == "esc" {
					m.ShowModal = ModalNone
					return m, nil
				}
				if msg.String() == "enter" {
					m.saveAIConfig()
					m.ShowModal = ModalNone
					return m, nil
				}
				var aiCfgCmd tea.Cmd
				aiCfgCmd, _ = m.AIConfigForm.Update(msg)
				return m, aiCfgCmd
			}

			if m.ShowModal == ModalAddMonitor {
				if msg.String() == "esc" {
					m.ShowModal = ModalNone
					return m, nil
				}
				if msg.String() == "enter" {
					m.submitAddMonitor()
					m.ShowModal = ModalNone
					return m, nil
				}
				var addMonCmd tea.Cmd
				addMonCmd, _ = m.AddMonitorForm.Update(msg)
				return m, addMonCmd
			}

			return m, nil
		}

		// Handle Main view keyboard interactions
		switch msg.String() {
		case "q":
			return m, tea.Quit

		case "?":
			m.ShowModal = ModalHelp
			return m, nil

		case "ctrl+n":
			m.NewTaskForm = NewNewTaskForm(ToolsList[m.SidebarIndex])
			m.ShowModal = ModalNewTask
			return m, nil

		case "alt+s":
			m.openNewTaskFormForTool("SSL Checker")
			return m, nil
		case "alt+d":
			m.openNewTaskFormForTool("DNS Checker")
			return m, nil
		case "alt+h":
			m.openNewTaskFormForTool("HTTP Inspector")
			return m, nil
		case "alt+p":
			m.openNewTaskFormForTool("Ping Doctor")
			return m, nil
		case "alt+t":
			m.openNewTaskFormForTool("Traceroute")
			return m, nil
		case "alt+m":
			m.openNewTaskFormForTool("MTR-like Trace")
			return m, nil
		case "alt+b":
			m.openNewTaskFormForTool("BGP / ASN Trace")
			return m, nil
		case "alt+k":
			m.openNewTaskFormForTool("TCP Port Checker")
			return m, nil
		case "alt+w":
			m.openNewTaskFormForTool("WHOIS Lookup")
			return m, nil
		case "alt+i":
			m.openNewTaskFormForTool("IP Information")
			return m, nil
		case "alt+r":
			m.openNewTaskFormForTool("Reverse DNS")
			return m, nil
		case "alt+u":
			m.openNewTaskFormForTool("MTU Checker")
			return m, nil
		case "alt+f":
			m.openNewTaskFormForTool("Network Interface Inspector")
			return m, nil

		case "v":
			m.checkClipboard()
			return m, nil

		case "a":
			if ToolsList[m.SidebarIndex] == "Dashboard" && m.ShowModal == ModalNone {
				m.AddMonitorForm = NewAddMonitorForm()
				m.ShowModal = ModalAddMonitor
				return m, nil
			}
			if m.SelectedTaskID != "" && m.ShowModal == ModalNone {
				return m.startAIAnalysis()
			}

		case "ctrl+c":
			if m.SelectedTaskID != "" {
				err := m.TaskManager.Cancel(m.SelectedTaskID)
				if err != nil {
					m.showToast(err.Error(), ToastError)
				} else {
					m.showToast("Task cancel request sent", ToastInfo)
				}
			}

		case "c":
			if ToolsList[m.SidebarIndex] == "Settings" && m.ShowModal == ModalNone {
				m.AIConfigForm = NewAIConfigForm(m.Config.AI)
				m.ShowModal = ModalAIConfig
				return m, nil
			}

		case "tab":
			m.cyclePanel(true)
		case "shift+tab":
			m.cyclePanel(false)

		case "s":
			m.WorkspaceTab = TabSummary
		case "d":
			m.WorkspaceTab = TabDetails
			m.updateViewportContent()
		case "l":
			m.WorkspaceTab = TabRaw
			m.updateViewportContent()
			m.Viewport.GotoBottom()

		case "r":
			m.rerunSelectedTask()

		case "x":
			m.deleteSelectedTask()

		case "up":
			m.handleUpKey()

		case "down":
			m.handleDownKey()

		case "enter":
			if m.ActivePanel == PanelSidebar {
				// Select tool and focus workspace
				m.SelectedTaskID = m.findFirstTaskForTool(ToolsList[m.SidebarIndex])
				m.updateViewportContent()
				m.ActivePanel = PanelWorkspace
			}

		default:
			// Quick numeric switch (1-9) for sidebar
			if i, err := strconv.Atoi(msg.String()); err == nil && i >= 1 && i <= 9 {
				idx := i - 1
				if idx < len(ToolsList) {
					m.SidebarIndex = idx
					m.SelectedTaskID = m.findFirstTaskForTool(ToolsList[m.SidebarIndex])
					m.updateViewportContent()
				}
			}
		}
	}

	// Handle Viewport updates if workspace/logs are active
	if m.ActivePanel == PanelWorkspace && (m.WorkspaceTab == TabRaw || m.WorkspaceTab == TabDetails) {
		m.Viewport, cmd = m.Viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *MainModel) cyclePanel(forward bool) {
	if forward {
		switch m.ActivePanel {
		case PanelSidebar:
			m.ActivePanel = PanelWorkspace
		case PanelWorkspace:
			m.ActivePanel = PanelTaskbar
		case PanelTaskbar:
			m.ActivePanel = PanelSidebar
		}
	} else {
		switch m.ActivePanel {
		case PanelSidebar:
			m.ActivePanel = PanelTaskbar
		case PanelWorkspace:
			m.ActivePanel = PanelSidebar
		case PanelTaskbar:
			m.ActivePanel = PanelWorkspace
		}
	}
}

func (m *MainModel) handleUpKey() {
	switch m.ActivePanel {
	case PanelSidebar:
		if m.SidebarIndex > 0 {
			m.SidebarIndex--
		} else {
			m.SidebarIndex = len(ToolsList) - 1
		}
		m.SelectedTaskID = m.findFirstTaskForTool(ToolsList[m.SidebarIndex])
		m.updateViewportContent()

	case PanelTaskbar:
		if len(m.AllTasks) == 0 {
			return
		}
		// Find index of current selected task
		currIdx := -1
		for i, t := range m.AllTasks {
			if t.ID == m.SelectedTaskID {
				currIdx = i
				break
			}
		}
		if currIdx > 0 {
			m.SelectedTaskID = m.AllTasks[currIdx-1].ID
			m.syncWorkspaceTool()
			m.updateViewportContent()
		}

	case PanelWorkspace:
		if m.WorkspaceTab == TabRaw || m.WorkspaceTab == TabDetails {
			m.Viewport.LineUp(1)
		}
	}
}

func (m *MainModel) handleDownKey() {
	switch m.ActivePanel {
	case PanelSidebar:
		if m.SidebarIndex < len(ToolsList)-1 {
			m.SidebarIndex++
		} else {
			m.SidebarIndex = 0
		}
		m.SelectedTaskID = m.findFirstTaskForTool(ToolsList[m.SidebarIndex])
		m.updateViewportContent()

	case PanelTaskbar:
		if len(m.AllTasks) == 0 {
			return
		}
		currIdx := -1
		for i, t := range m.AllTasks {
			if t.ID == m.SelectedTaskID {
				currIdx = i
				break
			}
		}
		if currIdx >= 0 && currIdx < len(m.AllTasks)-1 {
			m.SelectedTaskID = m.AllTasks[currIdx+1].ID
			m.syncWorkspaceTool()
			m.updateViewportContent()
		}

	case PanelWorkspace:
		if m.WorkspaceTab == TabRaw || m.WorkspaceTab == TabDetails {
			m.Viewport.LineDown(1)
		}
	}
}

func (m *MainModel) syncWorkspaceTool() {
	if m.SelectedTaskID == "" {
		return
	}
	// Set sidebar index to match the selected task tool type
	var taskType string
	for _, t := range m.AllTasks {
		if t.ID == m.SelectedTaskID {
			taskType = t.Type
			break
		}
	}
	if taskType != "" {
		for i, tool := range ToolsList {
			if tool == taskType {
				m.SidebarIndex = i
				break
			}
		}
	}
}

func (m *MainModel) findFirstTaskForTool(toolName string) string {
	for i := len(m.AllTasks) - 1; i >= 0; i-- {
		if m.AllTasks[i].Type == toolName {
			return m.AllTasks[i].ID
		}
	}
	return ""
}

func (m *MainModel) showToast(message string, t ToastType) {
	exp := time.Now().Add(4 * time.Second)
	m.Toast = &Toast{
		Message:   message,
		Type:      t,
		ExpiresAt: exp,
	}
}

func (m *MainModel) submitForm() tea.Cmd {
	toolName := m.NewTaskForm.SelectedTool
	var target string
	input := make(models.Input)

	for _, field := range m.NewTaskForm.Fields {
		if field.Key == "target" {
			target = field.TextInput.Value()
		}

		if field.Type == FieldText {
			val := field.TextInput.Value()
			// Parse numbers if applicable
			if field.Key == "duration" || field.Key == "count" || field.Key == "port" {
				if num, err := strconv.Atoi(val); err == nil {
					input[field.Key] = num
				} else {
					input[field.Key] = val
				}
			} else {
				input[field.Key] = val
			}
		} else if field.Type == FieldEnum {
			input[field.Key] = field.EnumChoices[field.EnumIndex]
		}
	}

	if target == "" {
		m.showToast("Target cannot be empty", ToastError)
		return nil
	}

	// Submit task
	taskID, err := m.TaskManager.Submit(toolName, target, input)
	if err != nil {
		m.showToast(err.Error(), ToastError)
		return nil
	}

	m.SelectedTaskID = taskID
	m.ShowModal = ModalNone
	m.ActivePanel = PanelTaskbar

	// Sync sidebar
	for i, tool := range ToolsList {
		if tool == toolName {
			m.SidebarIndex = i
			break
		}
	}

	m.showToast(fmt.Sprintf("Task queued successfully with ID %s", taskID[:6]), ToastSuccess)
	return nil
}

func (m *MainModel) rerunSelectedTask() {
	if m.SelectedTaskID == "" {
		return
	}
	taskInfo, ok := m.TaskManager.GetTask(m.SelectedTaskID)
	if !ok {
		return
	}

	// Submit task with same inputs
	taskID, err := m.TaskManager.Submit(taskInfo.Type, taskInfo.Target, taskInfo.Input)
	if err != nil {
		m.showToast(err.Error(), ToastError)
		return
	}

	m.SelectedTaskID = taskID
	m.showToast(fmt.Sprintf("Task rerun queued with ID %s", taskID[:6]), ToastSuccess)
}

func (m *MainModel) deleteSelectedTask() {
	if m.SelectedTaskID == "" {
		return
	}
	taskIDToDelete := m.SelectedTaskID
	m.TaskManager.Delete(taskIDToDelete)

	// Refresh task cache
	m.AllTasks = m.TaskManager.GetTasks()

	// Clean log buffer
	delete(m.LogsBuffer, taskIDToDelete)

	// Pick new selected task
	if len(m.AllTasks) > 0 {
		m.SelectedTaskID = m.AllTasks[len(m.AllTasks)-1].ID
		m.syncWorkspaceTool()
	} else {
		m.SelectedTaskID = ""
	}

	m.updateViewportContent()
	m.showToast("Task removed from session list", ToastInfo)
}

func (m *MainModel) checkClipboard() {
	text, err := clipboard.ReadAll()
	if err != nil {
		m.showToast("Failed to read clipboard: "+err.Error(), ToastError)
		return
	}

	clipType, val := detectClipboardType(text)
	if clipType == "" {
		m.showToast("No valid IP, Domain, or CIDR found in clipboard", ToastWarning)
		return
	}

	m.ClipboardValue = val
	m.ClipboardType = clipType
	m.ClipboardChoices = getChoicesForType(clipType)
	m.ClipboardChoiceIndex = 0
	m.ShowModal = ModalClipboardSelect
}

func (m *MainModel) submitClipboardTask() tea.Cmd {
	if len(m.ClipboardChoices) == 0 {
		m.ShowModal = ModalNone
		return nil
	}

	toolName := m.ClipboardChoices[m.ClipboardChoiceIndex]
	input := make(models.Input)
	input["target"] = m.ClipboardValue

	// Tool specific defaults
	if toolName == "SSL Checker" {
		input["port"] = 443
	} else if toolName == "DNS Checker" {
		input["record_type"] = "A"
	} else if toolName == "Ping Doctor" {
		input["count"] = 4
	} else {
		input["duration"] = 5
	}
	input["final_status"] = "Success"

	taskID, err := m.TaskManager.Submit(toolName, m.ClipboardValue, input)
	if err != nil {
		m.showToast(err.Error(), ToastError)
	} else {
		m.SelectedTaskID = taskID
		m.ActivePanel = PanelTaskbar
		// Sync sidebar
		for i, tool := range ToolsList {
			if tool == toolName {
				m.SidebarIndex = i
				break
			}
		}
		m.showToast(fmt.Sprintf("Task queued successfully with ID %s", taskID[:6]), ToastSuccess)
	}

	m.updateViewportContent()
	m.ShowModal = ModalNone
	return nil
}

func (m *MainModel) getViewportContent(task *models.Task) string {
	if task == nil {
		return ""
	}

	if m.WorkspaceTab == TabRaw {
		if task.Result == nil {
			return "\n[Waiting for raw output...]"
		}
		logs := m.LogsBuffer[task.ID]
		if len(logs) > 0 {
			return strings.Join(logs, "\n")
		}
		return task.Result.Raw
	}

	if m.WorkspaceTab == TabDetails {
		if task.Result == nil {
			return "\n[Waiting for details...]"
		}

		if task.Type == "Traceroute" {
			return m.renderTracerouteGraph(task)
		}

		var sb strings.Builder
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render("📋 TECHNICAL DETAILS:\n\n"))

		detailsMap, ok := task.Result.Details.(map[string]any)
		if !ok {
			sb.WriteString(fmt.Sprintf("  %+v\n", task.Result.Details))
			return sb.String()
		}

		for k, v := range detailsMap {
			sb.WriteString(fmt.Sprintf("  • %-20s : %v\n", lipgloss.NewStyle().Bold(true).Render(k), v))
		}

		if len(task.Result.Findings) > 0 {
			sb.WriteString("\n")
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
		}

		return sb.String()
	}

	return ""
}

type hopInfo struct {
	TTL    int     `json:"ttl"`
	IP     string  `json:"ip"`
	Host   string  `json:"host"`
	RTT1   float64 `json:"rtt1"`
	RTT2   float64 `json:"rtt2"`
	RTT3   float64 `json:"rtt3"`
	ASN    string  `json:"asn,omitempty"`
	Region string  `json:"region,omitempty"`
	Status string  `json:"status"`
}

func (m *MainModel) renderTracerouteGraph(task *models.Task) string {
	var sb strings.Builder

	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render("🌐 NETWORK HOP GRAPH"))
	sb.WriteString("\n\n")

	detailsMap, ok := task.Result.Details.(map[string]any)
	if !ok {
		return sb.String()
	}

	hopsRaw, ok := detailsMap["Hops"]
	if !ok {
		return sb.String()
	}

	hopsJSON, err := json.Marshal(hopsRaw)
	if err != nil {
		return sb.String()
	}

	var hops []hopInfo
	if err := json.Unmarshal(hopsJSON, &hops); err != nil {
		return sb.String()
	}

	if len(hops) == 0 {
		return sb.String()
	}

	// Find max RTT for scaling
	maxRTT := 0.0
	for _, h := range hops {
		if h.RTT1 > maxRTT {
			maxRTT = h.RTT1
		}
	}
	if maxRTT == 0 {
		maxRTT = 1
	}

	graphWidth := 30
	privateNetworks := []string{"10.", "172.16.", "172.17.", "172.18.", "172.19.", "172.2", "172.3", "192.168.", "127."}

	for i, hop := range hops {
		ttlStr := fmt.Sprintf("%2d", hop.TTL)
		isPrivate := false
		for _, pn := range privateNetworks {
			if strings.HasPrefix(hop.IP, pn) {
				isPrivate = true
				break
			}
		}

		// TTL label
		ttlStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary)
		if hop.Status == "TIMEOUT" {
			ttlStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorMuted)
		}
		sb.WriteString(ttlStyle.Render(fmt.Sprintf("  %s ─ ", ttlStr)))

		// RTT bar
		if hop.Status == "TIMEOUT" {
			barStyle := lipgloss.NewStyle().Foreground(ColorMuted)
			sb.WriteString(barStyle.Render(strings.Repeat("░", graphWidth)))
			sb.WriteString(barStyle.Render(" * * *"))
		} else {
			barLen := int((hop.RTT1 / maxRTT) * float64(graphWidth))
			if barLen < 1 {
				barLen = 1
			}

			var barColor lipgloss.Color
			switch {
			case hop.RTT1 < 20:
				barColor = ColorSuccess
			case hop.RTT1 < 50:
				barColor = ColorSecondary
			case hop.RTT1 < 100:
				barColor = ColorWarning
			default:
				barColor = ColorError
			}

			barStyle := lipgloss.NewStyle().Foreground(barColor)
			sb.WriteString(barStyle.Render(strings.Repeat("█", barLen)))
			sb.WriteString(barStyle.Render(strings.Repeat("░", graphWidth-barLen)))

			// RTT value
			rttStyle := lipgloss.NewStyle().Bold(true).Foreground(barColor)
			sb.WriteString(rttStyle.Render(fmt.Sprintf(" %6.1fms", hop.RTT1)))
		}

		sb.WriteString("\n")

		// Hop info line
		infoStyle := lipgloss.NewStyle().Foreground(ColorMuted)
		info := "        "
		if hop.Status == "TIMEOUT" {
			info += infoStyle.Render("└── * * * (Request Timed Out)")
		} else {
			label := hop.IP
			if hop.Host != hop.IP && hop.Host != "*" {
				label = hop.Host
			}

			privateTag := ""
			if isPrivate {
				privateTag = lipgloss.NewStyle().Foreground(ColorSecondary).Render(" [PRIVATE]")
			}

			asnTag := ""
			if hop.ASN != "" {
				asnTag = lipgloss.NewStyle().Foreground(ColorPrimary).Render(fmt.Sprintf(" %s", hop.ASN))
			}

			regionTag := ""
			if hop.Region != "" {
				regionTag = lipgloss.NewStyle().Foreground(ColorMuted).Render(fmt.Sprintf(" (%s)", hop.Region))
			}

			sb.WriteString(infoStyle.Render(fmt.Sprintf("└── %s%s%s%s", label, privateTag, asnTag, regionTag)))
		}
		sb.WriteString("\n")

		// Connection line (except for last hop)
		if i < len(hops)-1 {
			if hop.Status == "TIMEOUT" {
				sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("        │"))
			} else {
				sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("        │"))
			}
			sb.WriteString("\n")
		}
	}

	// Legend
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render("  LEGEND:"))
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorSuccess).Render("    █ <20ms    "))
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorSecondary).Render("█ 20-50ms    "))
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorWarning).Render("█ 50-100ms   "))
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorError).Render("█ >100ms"))
	sb.WriteString("\n\n")

	// Summary stats
	if len(task.Result.Findings) > 0 {
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("  ⚠️ FINDINGS:\n"))
		for _, f := range task.Result.Findings {
			sb.WriteString(fmt.Sprintf("    • %s: %s\n", f.Title, f.Description))
		}
	}

	return sb.String()
}

func (m *MainModel) updateViewportContent() {
	if m.SelectedTaskID == "" {
		m.Viewport.SetContent("")
		return
	}

	var activeTask *models.Task
	for _, t := range m.AllTasks {
		if t.ID == m.SelectedTaskID {
			activeTask = t
			break
		}
	}

	if activeTask == nil {
		m.Viewport.SetContent("")
		return
	}

	content := m.getViewportContent(activeTask)
	m.Viewport.SetContent(content)
}

func (m *MainModel) openNewTaskFormForTool(toolName string) {
	for i, tool := range ToolsList {
		if tool == toolName {
			m.SidebarIndex = i
			break
		}
	}
	m.NewTaskForm = NewNewTaskForm(toolName)
	m.ShowModal = ModalNewTask
}

func (m *MainModel) startAIAnalysis() (tea.Model, tea.Cmd) {
	if !m.Config.AI.Enabled {
		m.showToast("AI diagnostics is disabled. Enable it in config.yaml", ToastWarning)
		return m, nil
	}

	var activeTask *models.Task
	for _, t := range m.AllTasks {
		if t.ID == m.SelectedTaskID {
			activeTask = t
			break
		}
	}

	if activeTask == nil || activeTask.Result == nil {
		m.showToast("No diagnostics result available to analyze yet.", ToastWarning)
		return m, nil
	}

	m.ShowModal = ModalAIAnalyze
	m.ChatInput.SetValue("")
	m.ChatInput.Focus()

	// Load existing chat history
	m.ChatMessages = nil
	if m.ChatStore != nil {
		msgs, err := m.ChatStore.GetMessages(m.SelectedTaskID)
		if err == nil && len(msgs) > 0 {
			m.ChatMessages = msgs
			m.scrollToBottom()
			return m, nil
		}
	}

	// First time: send initial analysis
	m.ChatLoading = true
	taskCopy := *activeTask

	return m, func() tea.Msg {
		sysPrompt := ai.SystemPrompt
		userPrompt := ai.FormatUserPrompt(&taskCopy)

		if m.ChatStore != nil {
			m.ChatStore.SaveMessage(taskCopy.ID, "user", userPrompt)
		}

		messages := []ai.Message{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt},
		}
		resp, err := m.AIClient.Chat(context.Background(), messages)
		if err != nil {
			return AIErrorMsg{Err: err}
		}
		return AIResponseMsg{Text: resp}
	}
}

func (m *MainModel) sendChatMessage() (tea.Model, tea.Cmd) {
	userMsg := m.ChatInput.Value()
	if userMsg == "" {
		return m, nil
	}

	m.ChatInput.SetValue("")
	m.ChatInput.Focus()
	m.ChatLoading = true

	chatMsg := history.ChatMessage{
		TaskID:  m.SelectedTaskID,
		Role:    "user",
		Content: userMsg,
	}
	m.ChatMessages = append(m.ChatMessages, chatMsg)
	if m.ChatStore != nil {
		m.ChatStore.SaveMessage(m.SelectedTaskID, "user", userMsg)
	}
	m.scrollToBottom()

	var activeTask *models.Task
	for _, t := range m.AllTasks {
		if t.ID == m.SelectedTaskID {
			activeTask = t
			break
		}
	}
	taskCopy := *activeTask

	return m, tea.Batch(m.Spinner.Tick, func() tea.Msg {
		sysPrompt := ai.SystemPrompt
		messages := []ai.Message{
			{Role: "system", Content: sysPrompt},
		}
		for _, cm := range m.ChatMessages {
			messages = append(messages, ai.Message{Role: cm.Role, Content: cm.Content})
		}
		_ = taskCopy
		resp, err := m.AIClient.Chat(context.Background(), messages)
		if err != nil {
			return AIErrorMsg{Err: err}
		}
		return AIResponseMsg{Text: resp}
	})
}

func (m *MainModel) scrollToBottom() {
	var chatLines strings.Builder
	for _, msg := range m.ChatMessages {
		if msg.Role == "system" {
			continue
		}
		if msg.Role == "user" {
			chatLines.WriteString("You: " + msg.Content + "\n\n")
		} else if msg.Role == "assistant" {
			chatLines.WriteString("AI: " + msg.Content + "\n\n")
		}
	}
	if m.ChatLoading {
		chatLines.WriteString("Thinking...\n")
	}
	m.AIViewport.SetContent(chatLines.String())
	m.AIViewport.GotoBottom()
}

func (m *MainModel) saveAIConfig() {
	m.Config.AI.Enabled = m.AIConfigForm.Fields[0].EnumIndex == 1
	m.Config.AI.Provider = m.AIConfigForm.Fields[1].EnumChoices[m.AIConfigForm.Fields[1].EnumIndex]
	m.Config.AI.Model = m.AIConfigForm.Fields[2].TextInput.Value()
	m.Config.AI.BaseURL = m.AIConfigForm.Fields[3].TextInput.Value()
	m.Config.AI.APIKey = m.AIConfigForm.Fields[4].TextInput.Value()

	m.AIClient = ai.NewClient(m.Config.AI)

	err := m.Config.Save()
	if err != nil {
		m.showToast("Failed to save config: "+err.Error(), ToastError)
	} else {
		m.showToast("AI Configuration saved and applied successfully", ToastSuccess)
	}
}

func (m *MainModel) submitAddMonitor() {
	host := m.AddMonitorForm.Fields[0].TextInput.Value()
	if host == "" {
		m.showToast("Host cannot be empty", ToastError)
		return
	}

	var selectedTools []string
	toolsField := m.AddMonitorForm.Fields[1]
	for i, selected := range toolsField.MultiEnumSelected {
		if selected && i < len(toolsField.MultiEnumChoices) {
			selectedTools = append(selectedTools, toolsField.MultiEnumChoices[i])
		}
	}
	if len(selectedTools) == 0 {
		m.showToast("Select at least one tool", ToastError)
		return
	}

	interval := 300
	if val, err := strconv.Atoi(m.AddMonitorForm.Fields[2].TextInput.Value()); err == nil && val >= 30 {
		interval = val
	}

	if m.MonitorStore == nil {
		m.showToast("Monitor store not available", ToastError)
		return
	}

	_, err := m.MonitorStore.AddItem(host, selectedTools, interval)
	if err != nil {
		m.showToast("Failed to add monitor: "+err.Error(), ToastError)
		return
	}

	m.loadMonitors()
	m.showToast(fmt.Sprintf("Added %s to monitoring", host), ToastSuccess)

	if m.MonitorScheduler != nil {
		m.MonitorScheduler.Refresh()
	}
}

func (m *MainModel) loadMonitors() {
	if m.MonitorStore == nil {
		return
	}
	items, err := m.MonitorStore.GetItems()
	if err != nil {
		return
	}
	m.MonitorItems = nil
	for _, item := range items {
		mi := monitorItem{
			ID:       item.ID,
			Host:     item.Host,
			Tools:    item.Tools,
			Interval: item.Interval,
			Enabled:  item.Enabled,
			ToolStats: make(map[string]string),
		}
		if lastResults, err := m.MonitorStore.GetLastResultPerTool(item.ID); err == nil {
			for tool, result := range lastResults {
				mi.ToolStats[tool] = result.Status
			}
		}
		m.MonitorItems = append(m.MonitorItems, mi)
	}
}

func (m *MainModel) LoadMonitors() {
	m.loadMonitors()
}
