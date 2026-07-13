package tui

import (
	"time"

	"opsdoctor/internal/ai"
	"opsdoctor/internal/config"
	"opsdoctor/internal/history"
	"opsdoctor/internal/monitor"
	"opsdoctor/internal/task"
	"opsdoctor/pkg/models"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Panel string

const (
	PanelSidebar   Panel = "sidebar"
	PanelWorkspace Panel = "workspace"
	PanelTaskbar   Panel = "taskbar"
)

type ModalType string

const (
	ModalNone            ModalType = ""
	ModalHelp            ModalType = "help"
	ModalNewTask         ModalType = "newtask"
	ModalClipboardSelect ModalType = "clipboardselect"
	ModalAIAnalyze       ModalType = "aianalyze"
	ModalAIConfig        ModalType = "aiconfig"
	ModalAddMonitor      ModalType = "addmonitor"
)

type AIResponseMsg struct {
	Text string
}

type AIErrorMsg struct {
	Err error
}

type TaskUpdateMsg struct {
	Task *models.Task
}

type TaskEventMsg struct {
	Event models.Event
}

type ClearToastMsg struct {
	Timestamp time.Time
}

type MonitorUpdateMsg struct {
}

type MainModel struct {
	ActivePanel          Panel
	SidebarIndex         int
	WorkspaceTab         WorkspaceTab
	SelectedTaskID       string
	TaskManager          *task.TaskManager
	Config               *config.Config
	Width                int
	Height               int
	ShowModal            ModalType
	NewTaskForm          NewTaskForm
	Toast                *Toast
	Spinner              spinner.Model
	Viewport             viewport.Model
	AllTasks             []*models.Task
	LogsBuffer           map[string][]string // Logs buffer indexed by task ID
	ClipboardValue       string
	ClipboardType        string
	ClipboardChoices     []string
	ClipboardChoiceIndex int
	AIClient             *ai.Client
	AIViewport           viewport.Model
	AIConfigForm         AIConfigForm
	ChatMessages         []history.ChatMessage
	ChatInput            textinput.Model
	ChatLoading          bool
	ChatStore            *history.Store
	MonitorStore         *monitor.Store
	MonitorScheduler     *monitor.Scheduler
	MonitorItems         []monitorItem
	AddMonitorForm       AddMonitorForm
}

func NewModel(tm *task.TaskManager, cfg *config.Config) MainModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorSecondary)

	vp := viewport.New(0, 0)
	aiVp := viewport.New(0, 0)

	chatInput := textinput.New()
	chatInput.Placeholder = "Type your message..."
	chatInput.Width = 60

	store, _ := history.NewStore()
	monitorStore, _ := monitor.NewStore()

	return MainModel{
		ActivePanel:  PanelSidebar,
		SidebarIndex: 0,
		WorkspaceTab: TabSummary,
		TaskManager:  tm,
		Config:       cfg,
		ShowModal:    ModalNone,
		NewTaskForm:  NewNewTaskForm(""),
		Spinner:      s,
		Viewport:     vp,
		LogsBuffer:   make(map[string][]string),
		AIClient:     ai.NewClient(cfg.AI),
		AIViewport:   aiVp,
		AIConfigForm: NewAIConfigForm(cfg.AI),
		ChatInput:    chatInput,
		ChatStore:    store,
		MonitorStore: monitorStore,
		AddMonitorForm: NewAddMonitorForm(),
	}
}

func (m MainModel) Init() tea.Cmd {
	return m.Spinner.Tick
}
