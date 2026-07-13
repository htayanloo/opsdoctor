package tui

import (
	"github.com/charmbracelet/bubbles/key"
)

type KeyMap struct {
	Quit        key.Binding
	Help        key.Binding
	CancelTask  key.Binding
	NewTask     key.Binding
	Tab         key.Binding
	ShiftTab    key.Binding
	Enter       key.Binding
	Esc         key.Binding
	Search      key.Binding
	Rerun       key.Binding
	Details     key.Binding
	Summary     key.Binding
	Logs           key.Binding
	DeleteTask     key.Binding
	PauseResume    key.Binding
	ClipboardCheck key.Binding
}

var Keys = KeyMap{
	Quit: key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
	CancelTask: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "cancel task"),
	),
	NewTask: key.NewBinding(
		key.WithKeys("ctrl+n"),
		key.WithHelp("ctrl+n", "new task"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "next panel"),
	),
	ShiftTab: key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("shift+tab", "prev panel"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Esc: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "close modal"),
	),
	Search: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "search"),
	),
	Rerun: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "rerun test"),
	),
	Details: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "details view"),
	),
	Summary: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "summary view"),
	),
	Logs: key.NewBinding(
		key.WithKeys("l"),
		key.WithHelp("l", "raw logs"),
	),
	DeleteTask: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "delete task"),
	),
	PauseResume: key.NewBinding(
		key.WithKeys("space"),
		key.WithHelp("space", "pause/resume"),
	),
	ClipboardCheck: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "paste from clipboard"),
	),
}
