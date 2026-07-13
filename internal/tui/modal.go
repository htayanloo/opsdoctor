package tui

import (
	"fmt"
	"strings"

	"opsdoctor/internal/config"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FormFieldType string

const (
	FieldText FormFieldType = "text"
	FieldEnum FormFieldType = "enum"
	FieldMultiEnum FormFieldType = "multi_enum"
)

type FormField struct {
	Label       string
	Key         string
	Type        FormFieldType
	TextInput   textinput.Model
	EnumChoices []string
	EnumIndex   int
	MultiEnumChoices []string
	MultiEnumSelected []bool
}

type AddMonitorForm struct {
	Fields        []FormField
	SelectedIndex int
}

func NewAddMonitorForm() AddMonitorForm {
	tools := []string{"Ping Doctor", "Traceroute", "DNS Checker", "SSL Checker", "HTTP Inspector", "TCP Port Checker"}
	selected := make([]bool, len(tools))
	for i := range selected {
		selected[i] = true
	}

	hostInput := textinput.New()
	hostInput.Placeholder = "e.g. google.com or 8.8.8.8"
	hostInput.Width = 30

	intervalInput := textinput.New()
	intervalInput.Placeholder = "300"
	intervalInput.SetValue("300")
	intervalInput.Width = 10

	fields := []FormField{
		{Label: "Host / Target", Key: "host", Type: FieldText, TextInput: hostInput},
		{Label: "Tools (space=toggle)", Key: "tools", Type: FieldMultiEnum, MultiEnumChoices: tools, MultiEnumSelected: selected},
		{Label: "Interval (sec)", Key: "interval", Type: FieldText, TextInput: intervalInput},
	}

	form := AddMonitorForm{
		Fields:        fields,
		SelectedIndex: 0,
	}
	form.updateFocus()
	return form
}

func (f *AddMonitorForm) updateFocus() {
	for i := range f.Fields {
		if i == f.SelectedIndex && f.Fields[i].Type == FieldText {
			f.Fields[i].TextInput.Focus()
		} else if f.Fields[i].Type == FieldText {
			f.Fields[i].TextInput.Blur()
		}
	}
}

func (f *AddMonitorForm) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if f.SelectedIndex > 0 {
				f.SelectedIndex--
			} else {
				f.SelectedIndex = len(f.Fields) - 1
			}
			f.updateFocus()
		case "down":
			if f.SelectedIndex < len(f.Fields)-1 {
				f.SelectedIndex++
			} else {
				f.SelectedIndex = 0
			}
			f.updateFocus()
		case "left":
			field := &f.Fields[f.SelectedIndex]
			if field.Type == FieldEnum && field.EnumIndex > 0 {
				field.EnumIndex--
			}
		case "right":
			field := &f.Fields[f.SelectedIndex]
			if field.Type == FieldEnum && field.EnumIndex < len(field.EnumChoices)-1 {
				field.EnumIndex++
			}
		case " ":
			field := &f.Fields[f.SelectedIndex]
			if field.Type == FieldMultiEnum && len(field.MultiEnumSelected) > 0 {
				field.MultiEnumSelected[field.EnumIndex%len(field.MultiEnumSelected)] = !field.MultiEnumSelected[field.EnumIndex%len(field.MultiEnumSelected)]
				field.EnumIndex = (field.EnumIndex + 1) % len(field.MultiEnumSelected)
			}
		default:
			if f.SelectedIndex < len(f.Fields) {
				field := &f.Fields[f.SelectedIndex]
				if field.Type == FieldText {
					field.TextInput, cmd = field.TextInput.Update(msg)
				}
			}
		}
	}

	return cmd, false
}

func (f *AddMonitorForm) Render(width int, height int) string {
	var sb strings.Builder

	sb.WriteString(StyleModalTitle.Render("ADD MONITORED HOST"))
	sb.WriteString("\n\n")

	for i, field := range f.Fields {
		cursor := "  "
		labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4"))
		if i == f.SelectedIndex {
			cursor = "-> "
			labelStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
		}

		sb.WriteString(labelStyle.Render(cursor + fmt.Sprintf("%-20s: ", field.Label)))

		if field.Type == FieldText {
			sb.WriteString(field.TextInput.View())
		} else if field.Type == FieldMultiEnum {
			for j, choice := range field.MultiEnumChoices {
				if j >= len(field.MultiEnumSelected) {
					break
				}
				check := "○"
				if field.MultiEnumSelected[j] {
					check = "●"
				}
				style := lipgloss.NewStyle().Foreground(ColorMuted)
				if field.MultiEnumSelected[j] {
					style = lipgloss.NewStyle().Foreground(ColorSuccess)
				}
				sb.WriteString(style.Render(fmt.Sprintf(" [%s] %s ", check, choice)))
				if j < len(field.MultiEnumChoices)-1 {
					sb.WriteString(" ")
				}
			}
		} else if field.Type == FieldEnum {
			choice := field.EnumChoices[field.EnumIndex]
			sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Background(lipgloss.Color("#2E2E3E")).Render(" < " + choice + " > "))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  [Enter] Save  |  [Esc] Cancel  |  [Space] Toggle Tool  |  [Up/Down] Navigate"))

	dialog := StyleModal.Width(width - 8).Height(height - 6).Render(sb.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, dialog)
}

type NewTaskForm struct {
	Fields         []FormField
	SelectedIndex  int
	SelectedTool   string
	AvailableTools []string
	ToolIndex      int
}

func NewNewTaskForm(defaultTool string) NewTaskForm {
	availableTools := []string{"SSL Checker", "DNS Checker", "HTTP Inspector", "Ping Doctor", "Traceroute", "MTR-like Trace", "BGP / ASN Trace", "TCP Port Checker", "WHOIS Lookup", "IP Information", "Reverse DNS", "MTU Checker", "Network Interface Inspector"}

	toolIndex := 0
	selectedTool := availableTools[0]
	for i, t := range availableTools {
		if t == defaultTool {
			toolIndex = i
			selectedTool = t
			break
		}
	}

	form := NewTaskForm{
		AvailableTools: availableTools,
		ToolIndex:      toolIndex,
		SelectedTool:   selectedTool,
		SelectedIndex:  0,
	}

	form.rebuildFields()
	return form
}

func (f *NewTaskForm) rebuildFields() {
	var oldTarget string
	isInit := (f.Fields == nil)
	wasToolSelectorSelected := false

	if !isInit {
		wasToolSelectorSelected = (f.SelectedIndex == len(f.Fields))
		if len(f.Fields) > 0 {
			oldTarget = f.Fields[0].TextInput.Value()
		}
	}

	f.Fields = nil

	// Target Input field
	targetInput := textinput.New()
	targetInput.Placeholder = "e.g., google.com or 1.1.1.1"
	targetInput.Width = 30
	if oldTarget != "" {
		targetInput.SetValue(oldTarget)
	}

	f.Fields = append(f.Fields, FormField{
		Label:     "Target Host/IP",
		Key:       "target",
		Type:      FieldText,
		TextInput: targetInput,
	})

	// Add tool-specific options
	switch f.SelectedTool {
	case "SSL Checker":
		portInput := textinput.New()
		portInput.Placeholder = "443"
		portInput.SetValue("443")
		portInput.Width = 10
		f.Fields = append(f.Fields, FormField{
			Label:     "Port",
			Key:       "port",
			Type:      FieldText,
			TextInput: portInput,
		})
		timeoutInput := textinput.New()
		timeoutInput.Placeholder = "10"
		timeoutInput.SetValue("10")
		timeoutInput.Width = 10
		f.Fields = append(f.Fields, FormField{
			Label:     "Timeout (s)",
			Key:       "timeout",
			Type:      FieldText,
			TextInput: timeoutInput,
		})

	case "DNS Checker":
		f.Fields = append(f.Fields, FormField{
			Label:       "Record Type",
			Key:         "record_type",
			Type:        FieldEnum,
			EnumChoices: []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "SRV"},
			EnumIndex:   0,
		})
		f.Fields = append(f.Fields, FormField{
			Label:       "Resolver Group",
			Key:         "resolver_group",
			Type:        FieldEnum,
			EnumChoices: []string{"Public Global", "Public Iranian", "Custom"},
			EnumIndex:   0,
		})

	case "HTTP Inspector":
		f.Fields = append(f.Fields, FormField{
			Label:       "HTTP Method",
			Key:         "method",
			Type:        FieldEnum,
			EnumChoices: []string{"GET", "POST", "HEAD", "PUT", "DELETE"},
			EnumIndex:   0,
		})
		uaInput := textinput.New()
		uaInput.Placeholder = "OpsDoctor/1.0"
		uaInput.SetValue("OpsDoctor/1.0")
		uaInput.Width = 20
		f.Fields = append(f.Fields, FormField{
			Label:     "User-Agent",
			Key:       "user_agent",
			Type:      FieldText,
			TextInput: uaInput,
		})

	case "Ping Doctor":
		countInput := textinput.New()
		countInput.Placeholder = "4"
		countInput.SetValue("4")
		countInput.Width = 10
		f.Fields = append(f.Fields, FormField{
			Label:     "Packets Count",
			Key:       "count",
			Type:      FieldText,
			TextInput: countInput,
		})
		intervalInput := textinput.New()
		intervalInput.Placeholder = "1000"
		intervalInput.SetValue("1000")
		intervalInput.Width = 10
		f.Fields = append(f.Fields, FormField{
			Label:     "Interval (ms)",
			Key:       "interval",
			Type:      FieldText,
			TextInput: intervalInput,
		})

	case "Traceroute":
		f.Fields = append(f.Fields, FormField{
			Label:       "Mode",
			Key:         "mode",
			Type:        FieldEnum,
			EnumChoices: []string{"UDP", "ICMP", "TCP"},
			EnumIndex:   0,
		})
		hopsInput := textinput.New()
		hopsInput.Placeholder = "30"
		hopsInput.SetValue("30")
		hopsInput.Width = 10
		f.Fields = append(f.Fields, FormField{
			Label:     "Max Hops",
			Key:       "max_hops",
			Type:      FieldText,
			TextInput: hopsInput,
		})

	case "MTR-like Trace":
		probesInput := textinput.New()
		probesInput.Placeholder = "10"
		probesInput.SetValue("10")
		probesInput.Width = 10
		f.Fields = append(f.Fields, FormField{
			Label:     "Probe Count",
			Key:       "probes",
			Type:      FieldText,
			TextInput: probesInput,
		})

	case "TCP Port Checker":
		portsInput := textinput.New()
		portsInput.Placeholder = "80,443,22"
		portsInput.SetValue("80,443,22")
		portsInput.Width = 25
		f.Fields = append(f.Fields, FormField{
			Label:     "TCP Ports",
			Key:       "ports",
			Type:      FieldText,
			TextInput: portsInput,
		})

	case "BGP / ASN Trace", "WHOIS Lookup", "IP Information", "Reverse DNS", "MTU Checker":
		// No extra options

	case "Network Interface Inspector":
		// No extra options
	}

	// Status behavior for Phase 1 Mocking
	f.Fields = append(f.Fields, FormField{
		Label:       "Mock Final Status",
		Key:         "final_status",
		Type:        FieldEnum,
		EnumChoices: []string{"Success", "Warning", "Failed"},
		EnumIndex:   0,
	})

	if isInit {
		f.SelectedIndex = 0
	} else if wasToolSelectorSelected {
		f.SelectedIndex = len(f.Fields)
	} else {
		if f.SelectedIndex >= len(f.Fields) {
			f.SelectedIndex = len(f.Fields) - 1
		}
	}

	f.updateFocus()
}

func (f *NewTaskForm) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if f.SelectedIndex > 0 {
				f.SelectedIndex--
			} else {
				f.SelectedIndex = len(f.Fields) // Wrap to Tool selection
			}
			f.updateFocus()

		case "down":
			if f.SelectedIndex < len(f.Fields) {
				f.SelectedIndex++
			} else {
				f.SelectedIndex = 0 // Wrap to first field
			}
			f.updateFocus()

		case "left":
			if f.SelectedIndex == len(f.Fields) {
				// Tool selector
				if f.ToolIndex > 0 {
					f.ToolIndex--
				} else {
					f.ToolIndex = len(f.AvailableTools) - 1
				}
				f.SelectedTool = f.AvailableTools[f.ToolIndex]
				f.rebuildFields()
			} else {
				// Enum selector
				field := &f.Fields[f.SelectedIndex]
				if field.Type == FieldEnum {
					if field.EnumIndex > 0 {
						field.EnumIndex--
					} else {
						field.EnumIndex = len(field.EnumChoices) - 1
					}
				}
			}

		case "right":
			if f.SelectedIndex == len(f.Fields) {
				// Tool selector
				if f.ToolIndex < len(f.AvailableTools)-1 {
					f.ToolIndex++
				} else {
					f.ToolIndex = 0
				}
				f.SelectedTool = f.AvailableTools[f.ToolIndex]
				f.rebuildFields()
			} else {
				// Enum selector
				field := &f.Fields[f.SelectedIndex]
				if field.Type == FieldEnum {
					if field.EnumIndex < len(field.EnumChoices)-1 {
						field.EnumIndex++
					} else {
						field.EnumIndex = 0
					}
				}
			}

		default:
			// Forward key to the focused text input if it is active
			if f.SelectedIndex < len(f.Fields) {
				field := &f.Fields[f.SelectedIndex]
				if field.Type == FieldText {
					field.TextInput, cmd = field.TextInput.Update(msg)
				}
			}
		}
	}

	return cmd, false
}

func (f *NewTaskForm) updateFocus() {
	for i := range f.Fields {
		if i == f.SelectedIndex && f.Fields[i].Type == FieldText {
			f.Fields[i].TextInput.Focus()
		} else {
			f.Fields[i].TextInput.Blur()
		}
	}
}

func (f *NewTaskForm) Render(width int, height int) string {
	var sb strings.Builder

	sb.WriteString(StyleModalTitle.Render("🚀 CREATE NEW DEVOPS TASK"))
	sb.WriteString("\n\n")

	// Render Tool Selection Row
	toolSelectorLabel := "Select Tool: "
	if f.SelectedIndex == len(f.Fields) {
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render("-> " + toolSelectorLabel))
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Background(lipgloss.Color("#2E2E3E")).Render(" < " + f.SelectedTool + " > "))
	} else {
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4")).Render("  " + toolSelectorLabel))
		sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("   " + f.SelectedTool + "  "))
	}
	sb.WriteString("\n\n")

	// Render Form Fields
	for i, field := range f.Fields {
		marker := "  "
		labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4"))
		if i == f.SelectedIndex {
			marker = "-> "
			labelStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
		}

		sb.WriteString(labelStyle.Render(marker + field.Label + ": "))

		if field.Type == FieldText {
			sb.WriteString(field.TextInput.View())
		} else if field.Type == FieldEnum {
			var choiceStr []string
			for idx, choice := range field.EnumChoices {
				if idx == field.EnumIndex {
					choiceStr = append(choiceStr, lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Background(lipgloss.Color("#2E2E3E")).Render("["+choice+"]"))
				} else {
					choiceStr = append(choiceStr, lipgloss.NewStyle().Foreground(ColorMuted).Render(choice))
				}
			}
			sb.WriteString(strings.Join(choiceStr, "  "))
		}
		sb.WriteString("\n\n")
	}

	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("Press [Enter] to Run Task  |  [Esc] to Close"))

	dialog := StyleModal.Render(sb.String())

	// Center modal on screen
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, dialog)
}

func RenderHelpModal(width int, height int) string {
	var sb strings.Builder

	sb.WriteString(StyleModalTitle.Render("💡 KEYBOARD SHORTCUTS REFERENCE"))
	sb.WriteString("\n\n")

	shortcuts := [][]string{
		{"q", "Exit application immediately"},
		{"?", "Toggle this Keyboard Shortcuts reference modal"},
		{"Ctrl+N", "Open 'New Task' setup form modal"},
		{"Ctrl+C", "Force cancel currently running selected task"},
		{"v", "Check clipboard for IP/Domain/CIDR and query"},
		{"Tab", "Cycle focus forward: Sidebar -> Workspace -> Task Manager"},
		{"Shift+Tab", "Cycle focus backward through main panels"},
		{"Enter", "Select active item / Confirm task creation"},
		{"Esc", "Dismiss active modal window and return to main interface"},
		{"s", "Switch Workspace to Summary view"},
		{"d", "Switch Workspace to Technical Details view"},
		{"l", "Switch Workspace to Raw Logs/Output view"},
		{"x", "Delete selected task from history"},
		{"r", "Rerun the currently selected task"},
		{"Alt+[S/D/H/P/T/M/B/K/W/I/R/U/F]", "Create task directly: SSL/DNS/HTTP/Ping/Trace/MTR/BGP/TCP/WHOIS/IP/RevDNS/MTU/Interface"},
	}

	for _, sc := range shortcuts {
		sb.WriteString(fmt.Sprintf("%s %s\n", StyleHelpKey.Render(sc[0]), StyleHelpDesc.Render(sc[1])))
	}

	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("Press [Esc] or [?] to close this help window"))

	dialog := StyleModal.Render(sb.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, dialog)
}

func (m *MainModel) renderClipboardSelectModal(width int, height int) string {
	var sb strings.Builder

	sb.WriteString(StyleModalTitle.Render("📋 DETECTED CLIPBOARD TARGET"))
	sb.WriteString("\n\n")

	sb.WriteString(fmt.Sprintf("Found %s in clipboard:\n  ", lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render(strings.ToUpper(m.ClipboardType))))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSuccess).Background(lipgloss.Color("#2E2E3E")).Padding(0, 1).Render(m.ClipboardValue))
	sb.WriteString("\n\n")
	sb.WriteString("Select the diagnostic tool you wish to run:\n\n")

	for i, choice := range m.ClipboardChoices {
		marker := "  "
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4"))
		if i == m.ClipboardChoiceIndex {
			marker = "-> "
			style = lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
		}
		sb.WriteString(style.Render(marker+choice) + "\n")
	}

	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("Press [Enter] to Run  |  [Esc] to Cancel"))

	dialog := StyleModal.Height(12 + len(m.ClipboardChoices)).Render(sb.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, dialog)
}

func (m *MainModel) renderAIAnalyzeModal(width int, height int) string {
	// Ensure input stays focused
	m.ChatInput.Focus()

	var sb strings.Builder

	sb.WriteString(StyleModalTitle.Render("🤖 OPSDOCTOR CO-PILOT CHAT"))
	sb.WriteString("\n\n")

	chatContentHeight := height - 14
	if chatContentHeight < 3 {
		chatContentHeight = 3
	}

	var chatLines strings.Builder
	for _, msg := range m.ChatMessages {
		if msg.Role == "system" {
			continue
		}
		if msg.Role == "user" {
			chatLines.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render("You: "))
			chatLines.WriteString(msg.Content)
		} else {
			chatLines.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("AI: "))
			chatLines.WriteString(msg.Content)
		}
		chatLines.WriteString("\n\n")
	}

	if m.ChatLoading {
		chatLines.WriteString(m.Spinner.View() + " Thinking...\n")
	}

	m.AIViewport.Width = width - 12
	m.AIViewport.Height = chatContentHeight
	m.AIViewport.SetContent(chatLines.String())
	sb.WriteString(m.AIViewport.View())

	sb.WriteString("\n\n")
	m.ChatInput.Width = width - 16
	sb.WriteString("  " + m.ChatInput.View())
	sb.WriteString("\n\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("  [Enter] Send  |  [Esc] Close  |  [Up/Down] Scroll"))

	dialog := StyleModal.Width(width - 8).Height(height - 6).Render(sb.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, dialog)
}

type AIConfigForm struct {
	Fields        []FormField
	SelectedIndex int
}

func NewAIConfigForm(cfg config.AIConfig) AIConfigForm {
	var fields []FormField

	enabledIndex := 0
	if cfg.Enabled {
		enabledIndex = 1
	}
	fields = append(fields, FormField{
		Label:       "AI Diagnostics",
		Key:         "enabled",
		Type:        FieldEnum,
		EnumChoices: []string{"Disabled", "Enabled"},
		EnumIndex:   enabledIndex,
	})

	providers := []string{"openai", "gemini", "claude", "deepseek", "glm", "ollama", "custom"}
	providerIndex := 0
	for i, p := range providers {
		if p == cfg.Provider {
			providerIndex = i
			break
		}
	}
	fields = append(fields, FormField{
		Label:       "AI Provider",
		Key:         "provider",
		Type:        FieldEnum,
		EnumChoices: providers,
		EnumIndex:   providerIndex,
	})

	modelInput := textinput.New()
	modelInput.Placeholder = "e.g. gpt-4o or gemini-1.5-flash"
	modelInput.SetValue(cfg.Model)
	modelInput.Width = 25
	fields = append(fields, FormField{
		Label:     "AI Model Name",
		Key:       "model",
		Type:      FieldText,
		TextInput: modelInput,
	})

	urlInput := textinput.New()
	urlInput.Placeholder = "e.g. http://localhost:11434/v1"
	urlInput.SetValue(cfg.BaseURL)
	urlInput.Width = 35
	fields = append(fields, FormField{
		Label:     "API Base URL",
		Key:       "base_url",
		Type:      FieldText,
		TextInput: urlInput,
	})

	keyInput := textinput.New()
	keyInput.Placeholder = "API Key"
	keyInput.SetValue(cfg.APIKey)
	keyInput.EchoMode = textinput.EchoPassword
	keyInput.Width = 35
	fields = append(fields, FormField{
		Label:     "API Secret Key",
		Key:       "api_key",
		Type:      FieldText,
		TextInput: keyInput,
	})

	form := AIConfigForm{
		Fields:        fields,
		SelectedIndex: 0,
	}
	form.syncDefaultBaseURL()
	form.updateFocus()
	return form
}

func (f *AIConfigForm) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if f.SelectedIndex > 0 {
				f.SelectedIndex--
			} else {
				f.SelectedIndex = len(f.Fields) - 1
			}
			f.updateFocus()

		case "down":
			if f.SelectedIndex < len(f.Fields)-1 {
				f.SelectedIndex++
			} else {
				f.SelectedIndex = 0
			}
			f.updateFocus()

		case "left":
			field := &f.Fields[f.SelectedIndex]
			if field.Type == FieldEnum {
				if field.EnumIndex > 0 {
					field.EnumIndex--
				} else {
					field.EnumIndex = len(field.EnumChoices) - 1
				}
				if field.Key == "provider" {
					f.syncDefaultBaseURL()
				}
			}

		case "right":
			field := &f.Fields[f.SelectedIndex]
			if field.Type == FieldEnum {
				if field.EnumIndex < len(field.EnumChoices)-1 {
					field.EnumIndex++
				} else {
					field.EnumIndex = 0
				}
				if field.Key == "provider" {
					f.syncDefaultBaseURL()
				}
			}

		default:
			if f.SelectedIndex < len(f.Fields) {
				field := &f.Fields[f.SelectedIndex]
				if field.Type == FieldText {
					field.TextInput, cmd = field.TextInput.Update(msg)
				}
			}
		}
	}

	return cmd, false
}

func (f *AIConfigForm) syncDefaultBaseURL() {
	providerField := &f.Fields[1]
	urlField := &f.Fields[3]
	modelField := &f.Fields[2]
	provider := providerField.EnumChoices[providerField.EnumIndex]

	defaultURL := ""
	defaultModel := ""
	switch provider {
	case "openai":
		defaultURL = "https://api.openai.com/v1"
		defaultModel = "gpt-4o"
	case "deepseek":
		defaultURL = "https://api.deepseek.com/v1"
		defaultModel = "deepseek-chat"
	case "glm":
		defaultURL = "https://open.bigmodel.cn/api/paas/v4"
		defaultModel = "GLM-4.5-Flash"
	case "ollama":
		defaultURL = "http://localhost:11434/v1"
		defaultModel = "llama3"
	case "gemini":
		defaultURL = "https://generativelanguage.googleapis.com"
		defaultModel = "gemini-2.0-flash"
	case "claude":
		defaultURL = "https://api.anthropic.com"
		defaultModel = "claude-sonnet-4-20250514"
	}

	urlField.TextInput.SetValue(defaultURL)
	modelField.TextInput.SetValue(defaultModel)
}

func (f *AIConfigForm) updateFocus() {
	for i := range f.Fields {
		if i == f.SelectedIndex && f.Fields[i].Type == FieldText {
			f.Fields[i].TextInput.Focus()
		} else {
			f.Fields[i].TextInput.Blur()
		}
	}
}

func (f *AIConfigForm) Render(width int, height int) string {
	var sb strings.Builder

	sb.WriteString(StyleModalTitle.Render("🛠️ CONFIGURE AI CO-PILOT SETTINGS"))
	sb.WriteString("\n\n")

	for i, field := range f.Fields {
		cursor := "  "
		labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4"))
		if i == f.SelectedIndex {
			cursor = "-> "
			labelStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary)
		}

		sb.WriteString(labelStyle.Render(cursor + fmt.Sprintf("%-20s: ", field.Label)))

		if field.Type == FieldText {
			sb.WriteString(field.TextInput.View())
		} else if field.Type == FieldEnum {
			choice := field.EnumChoices[field.EnumIndex]
			sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Background(lipgloss.Color("#2E2E3E")).Render(" < " + choice + " > "))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(ColorMuted).Render("Press [Enter] to Save  |  [Esc] to Cancel  |  [Tab] Navigation"))

	dialog := StyleModal.Width(60).Height(14).Render(sb.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, dialog)
}
