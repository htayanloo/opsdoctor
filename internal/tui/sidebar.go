package tui

import (
	"strings"
)

var ToolsList = []string{
	"Dashboard",
	"SSL Checker",
	"DNS Checker",
	"HTTP Inspector",
	"Ping Doctor",
	"Traceroute",
	"MTR-like Trace",
	"BGP / ASN Trace",
	"TCP Port Checker",
	"WHOIS Lookup",
	"IP Information",
	"Reverse DNS",
	"MTU Checker",
	"Network Interface Inspector",
	"Task Manager",
	"History",
	"Settings",
}

var ToolIcons = map[string]string{
	"Dashboard":                   "[=]",
	"SSL Checker":                 "[S]",
	"DNS Checker":                 "[D]",
	"HTTP Inspector":              "[H]",
	"Ping Doctor":                 "[P]",
	"Traceroute":                  "[T]",
	"MTR-like Trace":              "[M]",
	"BGP / ASN Trace":             "[B]",
	"TCP Port Checker":            "[C]",
	"WHOIS Lookup":                "[W]",
	"IP Information":              "[I]",
	"Reverse DNS":                 "[R]",
	"MTU Checker":                 "[U]",
	"Network Interface Inspector": "[N]",
	"Task Manager":                "[*]",
	"History":                     "[~]",
	"Settings":                    "[+]",
}

func RenderSidebar(selected int, active bool, height int) string {
	var sb strings.Builder

	titleText := " OPSDOCTOR"
	sb.WriteString(StyleTitle.Render(titleText))
	sb.WriteString("\n\n")

	for i, tool := range ToolsList {
		icon := ToolIcons[tool]
		if icon == "" {
			icon = "[.]"
		}
		itemText := icon + " " + tool

		if i == selected {
			sb.WriteString(StyleSidebarItemActive.Render("-> " + itemText))
		} else {
			sb.WriteString(StyleSidebarItem.Render("   " + itemText))
		}
		sb.WriteString("\n")
	}

	content := sb.String()

	// Fill height
	lines := strings.Count(content, "\n")
	targetHeight := height - 4
	if targetHeight < 20 {
		targetHeight = 20
	}
	if lines < targetHeight {
		content += strings.Repeat("\n", targetHeight-lines)
	}

	if active {
		return StyleSidebarActive.Height(targetHeight).Render(content)
	}
	return StyleSidebar.Height(targetHeight).Render(content)
}
