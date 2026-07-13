package tui

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

func detectClipboardType(text string) (string, string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", ""
	}

	// 1. If it looks like a URL, parse it first
	if strings.HasPrefix(strings.ToLower(text), "http://") || strings.HasPrefix(strings.ToLower(text), "https://") {
		if parsed, err := url.Parse(text); err == nil {
			host := parsed.Hostname()
			if host != "" {
				text = host
			}
		}
	}

	// 2. If it has a port, try to split host and port
	if host, _, err := net.SplitHostPort(text); err == nil {
		text = host
	}

	// 3. Try parsing directly as IP Address
	if ip := net.ParseIP(text); ip != nil {
		return "ip", text
	}

	// 4. Try parsing directly as CIDR
	if _, _, err := net.ParseCIDR(text); err == nil {
		return "cidr", text
	}

	// 5. Try matching domain pattern exactly
	domainRegex := regexp.MustCompile(`^(?i)([a-z0-9]+(-[a-z0-9]+)*\.)+[a-z]{2,}$`)
	if domainRegex.MatchString(text) {
		return "domain", text
	}

	// 6. Regex search fallback: try finding a CIDR within the text
	cidrRegex := regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}/\d{1,2}\b`)
	if foundCIDR := cidrRegex.FindString(text); foundCIDR != "" {
		if _, _, err := net.ParseCIDR(foundCIDR); err == nil {
			return "cidr", foundCIDR
		}
	}

	// 7. Regex search fallback: try finding an IP within the text
	ipRegex := regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`)
	if foundIP := ipRegex.FindString(text); foundIP != "" {
		if ip := net.ParseIP(foundIP); ip != nil {
			return "ip", foundIP
		}
	}

	return "", ""
}

func getChoicesForType(clipType string) []string {
	switch clipType {
	case "domain":
		return []string{
			"SSL Checker",
			"DNS Checker",
			"HTTP Inspector",
			"Ping Doctor",
			"Traceroute",
			"MTR-like Trace",
			"TCP Port Checker",
			"WHOIS Lookup",
			"IP Information",
		}
	case "ip":
		return []string{
			"Ping Doctor",
			"Traceroute",
			"MTR-like Trace",
			"TCP Port Checker",
			"WHOIS Lookup",
			"IP Information",
			"Reverse DNS",
		}
	case "cidr":
		return []string{
			"Ping Doctor",
			"TCP Port Checker",
		}
	default:
		return nil
	}
}
