package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Palettes
	ColorPrimary   = lipgloss.Color("#7D56F4") // Vibrant Violet
	ColorSecondary = lipgloss.Color("#00D2C4") // Neon Cyan
	ColorSuccess   = lipgloss.Color("#00E676") // Emerald Green
	ColorWarning   = lipgloss.Color("#FFB300") // Warm Amber
	ColorError     = lipgloss.Color("#FF4B5C") // Crimson Coral
	ColorMuted     = lipgloss.Color("#6C7086") // Cool Grey
	ColorBgDark    = lipgloss.Color("#181825") // Deep Slate
	ColorBgSidebar = lipgloss.Color("#11111B") // Jet Black
	ColorHighlight = lipgloss.Color("#F5C2E7") // Soft Rose

	// Borders
	BorderActive = lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "╰",
		BottomRight: "╯",
	}

	BorderInactive = lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "┌",
		TopRight:    "┐",
		BottomLeft:  "└",
		BottomRight: "┘",
	}

	// Styles
	StyleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(ColorPrimary).
			Padding(0, 1)

	StyleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(ColorMuted).
			PaddingBottom(1).
			MarginBottom(1)

	StyleSidebar = lipgloss.NewStyle().
			Border(BorderInactive).
			BorderForeground(ColorMuted).
			Background(ColorBgSidebar).
			Padding(1).
			Width(26)

	StyleSidebarActive = lipgloss.NewStyle().
				Border(BorderActive).
				BorderForeground(ColorPrimary).
				Background(ColorBgSidebar).
				Padding(1).
				Width(26)

	StyleSidebarItem = lipgloss.NewStyle().
				Foreground(ColorMuted).
				PaddingLeft(1)

	StyleSidebarItemActive = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorSecondary).
				Background(lipgloss.Color("#2E2E3E")).
				PaddingLeft(1)

	StyleWorkspace = lipgloss.NewStyle().
			Border(BorderInactive).
			BorderForeground(ColorMuted).
			Padding(1)

	StyleWorkspaceActive = lipgloss.NewStyle().
				Border(BorderActive).
				BorderForeground(ColorPrimary).
				Padding(1)

	StyleTaskbar = lipgloss.NewStyle().
			Border(BorderInactive).
			BorderForeground(ColorMuted).
			Padding(0, 1).
			Height(8)

	StyleTaskbarActive = lipgloss.NewStyle().
				Border(BorderActive).
				BorderForeground(ColorPrimary).
				Padding(0, 1).
				Height(8)

	StyleStatusbar = lipgloss.NewStyle().
			Background(ColorBgSidebar).
			Foreground(ColorMuted).
			Height(1)

	StyleStatusKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSecondary).
			Background(ColorBgSidebar)

	StyleStatusValue = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#CDD6F4")).
				Background(ColorBgSidebar)

	StyleBadgeSuccess = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(ColorSuccess).
				Padding(0, 1)

	StyleBadgeWarning = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(ColorWarning).
				Padding(0, 1)

	StyleBadgeError = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(ColorError).
			Padding(0, 1)

	StyleBadgeInfo = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(ColorSecondary).
			Padding(0, 1)

	StyleBadgeMuted = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(ColorMuted).
			Padding(0, 1)

	// Modals
	StyleModal = lipgloss.NewStyle().
			Border(BorderActive).
			BorderForeground(ColorPrimary).
			Background(ColorBgDark).
			Padding(1, 2).
			Width(60).
			Height(18)

	StyleModalTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorHighlight).
			MarginBottom(1)

	StyleHelpKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSecondary).
			Width(12)

	StyleHelpDesc = lipgloss.NewStyle().
			Foreground(ColorMuted)
)
