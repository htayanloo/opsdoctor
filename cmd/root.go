package cmd

import (
	"context"
	"fmt"
	"os"

	"opsdoctor/internal/config"
	"opsdoctor/internal/monitor"
	"opsdoctor/internal/task"
	"opsdoctor/internal/tools/mocktool"
	"opsdoctor/internal/tui"
	"opsdoctor/pkg/models"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "opsdoctor",
	Short: "OpsDoctor is a modular DevOps & Network Diagnostics Toolbox",
	Long:  `A professional terminal user interface (TUI) and command-line tool for network diagnostics, DNS resolver testing, SSL certificates checks, and concurrent task management.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Default action is to run TUI if no subcommand is given
		return launchTUI()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/opsdoctor/config.yaml)")
}

func initConfig() {
	var err error
	cfg, err = config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
	}
}

func launchTUI() error {
	ctx := context.Background()
	tm := task.NewTaskManager(cfg.WorkerCount, ctx)

	// Register tools (Phase 1: mock tools for all components)
	for _, toolName := range tui.ToolsList {
		tm.RegisterTool(toolName, mocktool.NewMockTool(toolName))
	}

	tm.Start()
	defer tm.Stop()

	model := tui.NewModel(tm, cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())

	// Initialize monitor scheduler
	monitorStore, err := monitor.NewStore()
	if err == nil {
		scheduler := monitor.NewScheduler(monitorStore, tm, func() {
			p.Send(tui.MonitorUpdateMsg{})
		})
		model.MonitorStore = monitorStore
		model.MonitorScheduler = scheduler
		model.LoadMonitors()
		scheduler.Start()
		defer scheduler.Stop()
		defer monitorStore.Close()
	}

	// Connect Task Manager callbacks to program
	tm.RegisterCallbacks(
		func(task *models.Task) {
			p.Send(tui.TaskUpdateMsg{Task: task})
		},
		func(ev models.Event) {
			p.Send(tui.TaskEventMsg{Event: ev})
		},
	)

	_, err = p.Run()
	return err
}
