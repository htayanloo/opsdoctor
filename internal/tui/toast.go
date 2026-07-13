package tui

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

type ToastType string

const (
	ToastInfo    ToastType = "info"
	ToastSuccess ToastType = "success"
	ToastWarning ToastType = "warning"
	ToastError   ToastType = "error"
)

type Toast struct {
	Message   string
	Type      ToastType
	ExpiresAt time.Time
}

func RenderToast(toast *Toast, width int) string {
	if toast == nil || time.Now().After(toast.ExpiresAt) {
		return ""
	}

	var style lipgloss.Style
	prefix := ""

	switch toast.Type {
	case ToastSuccess:
		style = lipgloss.NewStyle().Background(ColorSuccess).Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
		prefix = " [OK] SUCCESS: "
	case ToastWarning:
		style = lipgloss.NewStyle().Background(ColorWarning).Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
		prefix = " [!!] WARNING: "
	case ToastError:
		style = lipgloss.NewStyle().Background(ColorError).Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
		prefix = " [XX] ERROR: "
	default:
		style = lipgloss.NewStyle().Background(ColorSecondary).Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
		prefix = " [i] INFO: "
	}

	content := prefix + toast.Message
	return style.Width(width-4).Padding(0, 1).Render(content)
}
