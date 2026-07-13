package mocktool

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"opsdoctor/pkg/models"
	"github.com/charmbracelet/lipgloss"
)

type MockTool struct {
	name string
}

func NewMockTool(name string) *MockTool {
	return &MockTool{name: name}
}

func (m *MockTool) Name() string {
	return m.name
}

func (m *MockTool) Validate(input models.Input) error {
	if _, ok := input["target"]; !ok {
		return errors.New("target parameter is required")
	}
	return nil
}

func (m *MockTool) Run(ctx context.Context, input models.Input, events chan<- models.Event) (models.Result, error) {
	startedAt := time.Now()

	taskID, _ := input["task_id"].(string)
	target, _ := input["target"].(string)
	durationSec := 3
	if val, ok := input["duration"].(int); ok {
		durationSec = val
	} else if val, ok := input["duration"].(float64); ok {
		durationSec = int(val)
	}

	finalStatus := "Success"
	if val, ok := input["final_status"].(string); ok {
		finalStatus = val
	}

	steps := durationSec * 2
	if steps <= 0 {
		steps = 1
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for i := 1; i <= steps; i++ {
		select {
		case <-ctx.Done():
			events <- models.Event{
				TaskID:    taskID,
				Type:      models.EventLog,
				Message:   fmt.Sprintf("[%s] Task cancelled by user or timeout", m.name),
				Timestamp: time.Now(),
			}
			return models.Result{
				Summary:     "Task cancelled",
				HealthScore: 0,
				StartedAt:   startedAt,
				EndedAt:     time.Now(),
			}, ctx.Err()

		case <-ticker.C:
			progress := float64(i) / float64(steps)
			msg := fmt.Sprintf("[%s] Scanning %s... (%d%%)", m.name, target, int(progress*100))
			events <- models.Event{
				TaskID:    taskID,
				Type:      models.EventProgress,
				Progress:  progress,
				Message:   msg,
				Timestamp: time.Now(),
			}
			events <- models.Event{
				TaskID:    taskID,
				Type:      models.EventLog,
				Message:   fmt.Sprintf("[%s] Executing step %d/%d successfully.", m.name, i, steps),
				Timestamp: time.Now(),
			}
		}
	}

	// Generate tailored results based on tool name
	switch m.name {
	case "SSL Checker":
		return runSSLMock(target, finalStatus, startedAt)
	case "DNS Checker":
		return runDNSMock(target, finalStatus, startedAt)
	case "Ping Doctor":
		return runPingMock(target, finalStatus, startedAt)
	case "Traceroute":
		return runTracerouteMock(target, finalStatus, startedAt)
	case "HTTP Inspector":
		return runHTTPMock(target, finalStatus, startedAt)
	case "TCP Port Checker":
		return runTCPMock(target, finalStatus, startedAt, input)
	case "MTR-like Trace":
		return runMTRMock(target, finalStatus, startedAt)
	case "BGP / ASN Trace":
		return runBGPMock(target, finalStatus, startedAt)
	case "WHOIS Lookup":
		return runWHOISMock(target, finalStatus, startedAt)
	case "IP Information":
		return runIPInfoMock(target, finalStatus, startedAt)
	case "Reverse DNS":
		return runReverseDNSMock(target, finalStatus, startedAt)
	case "MTU Checker":
		return runMTUMock(target, finalStatus, startedAt)
	case "Network Interface Inspector":
		return runInterfaceInspectorMock(target, finalStatus, startedAt)
	default:
		return runGenericMock(m.name, target, finalStatus, startedAt)
	}
}

func runSSLMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string
	var daysRemaining int

	if status == "Failed" {
		score = 25
		daysRemaining = -3
		summary = fmt.Sprintf("SSL certificate for %s has EXPIRED!", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "SSL_EXPIRED",
			Title:       "Certificate Expired",
			Description: "The SSL/TLS certificate presented by the server has expired.",
			Evidence:    []string{fmt.Sprintf("Expired at: %s", time.Now().AddDate(0, 0, -3).Format("2006-01-02"))},
			Suggestion:  "Renew the SSL certificate immediately through your certificate authority.",
		})
	} else if status == "Warning" {
		score = 70
		daysRemaining = 6
		summary = fmt.Sprintf("SSL Certificate for %s expires soon (under 14 days).", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "SSL_EXPIRY_SOON",
			Title:       "Certificate Expiring Soon",
			Description: "The SSL/TLS certificate will expire in less than two weeks.",
			Evidence:    []string{fmt.Sprintf("Expires in: %d days", daysRemaining)},
			Suggestion:  "Schedule and perform certificate renewal before expiry.",
		})
	} else {
		score = 98
		daysRemaining = 82
		summary = fmt.Sprintf("SSL Certificate configuration for %s is valid and healthy.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityHealthy,
			Code:        "SSL_OK",
			Title:       "Certificate Valid",
			Description: "The SSL certificate chain is fully trusted and matching hostnames.",
			Evidence:    []string{fmt.Sprintf("Expires in: %d days", daysRemaining), "CA: Google Trust Services"},
			Suggestion:  "No action needed.",
		})
	}

	details := map[string]any{
		"TLS Version":      "TLS 1.3 (Handshake Completed)",
		"Cipher Suite":     "TLS_AES_256_GCM_SHA384 (Strong)",
		"Issuer CommonName": "Google Trust Services WR2",
		"Days Remaining":   daysRemaining,
		"SNI Configured":   "Yes",
		"OCSP Stapling":    "Enabled (Status: Good)",
		"HSTS":             "Active (max-age=63072000)",
	}

	raw := fmt.Sprintf("--- SSL CERTIFICATE PEM DETAILS ---\nDomain: %s\nIssuer: GTS WR2\n\n-----BEGIN CERTIFICATE-----\nMIIFdzCCBF+gAwIBAgIQD/c12K2nQY5qIe5a4l0x2zANBgkqhkiG9w0BAQsFADBC\nMQswCQYDVQQGEwJVUzEeMBwGA1UEChMVR29vZ2xlIFRydXN0IFNlcnZpY2VzMRMw\nEQYDVQQDEwpHVFMgQ0EgMU8xMB4XDTI2MDQwNjA4NDMxMloXDTI2MDcwNjA4NDMx\nMlowZjELMAkGA1UEBhMCVVMxEzARBgNVBAgMCkNhbGlmb3JuaWExFjAUBgNVBAcM\nDVNvdW50YWluIFZpZXcxEzARBgNVBAoMCkdvb2dsZSBMTEMxFTATBgNVBAMMDCou\nZ29vZ2xlLmNvbTCCASIwDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEBAL07D8kS\n... (PEM truncated)\n-----END CERTIFICATE-----", target)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runDNSMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	// Define styled status outputs using Lip Gloss colors
	successStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E3A1")).Bold(true)
	warningStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#F9E2AF")).Bold(true)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#F38BA8")).Bold(true)

	statusOK := successStyle.Render("✔ Fully Synced")
	statusNotSync := warningStyle.Render("⚠️ Not Synced (Mismatch)")
	statusError := errorStyle.Render("❌ Resolution Failed (Timeout/NXDOMAIN)")

	details := make(map[string]any)

	if status == "Failed" {
		score = 10
		summary = fmt.Sprintf("DNS resolution failed globally for %s across all resolvers.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "DNS_GLOBAL_FAILURE",
			Title:       "Global DNS Lookup Failure",
			Description: "All queried nameservers returned errors or timed out.",
			Evidence:    []string{"Error: NXDOMAIN / Timeout", "Resolvers queried: 5/5"},
			Suggestion:  "Check registrar configurations, nameserver delegation records, and domain status.",
		})

		details["1.1.1.1 (Cloudflare)"] = fmt.Sprintf("%s | Latency: --", statusError)
		details["8.8.8.8 (Google)"] = fmt.Sprintf("%s | Latency: --", statusError)
		details["9.9.9.9 (Quad9)"] = fmt.Sprintf("%s | Latency: --", statusError)
		details["94.140.14.14 (AdGuard)"] = fmt.Sprintf("%s | Latency: --", statusError)
		details["178.22.122.100 (Tehran)"] = fmt.Sprintf("%s | Latency: --", statusError)

	} else if status == "Warning" {
		score = 55
		summary = fmt.Sprintf("DNS sync discrepancy / split-horizon detected for %s.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "DNS_SYNC_DISCREPANCY",
			Title:       "Resolver Records Out of Sync",
			Description: "DNS resolvers returned different IP mappings. Local Iranian resolver returned loopback or blocked IP.",
			Evidence:    []string{"Cloudflare IP: 142.250.180.142", "Tehran Resolver IP: 10.10.34.12 (Spoofed)"},
			Suggestion:  "Inspect local network DNS hijacking / filters, or verify DNS propagation delay.",
		})

		details["1.1.1.1 (Cloudflare)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 12ms", statusOK)
		details["8.8.8.8 (Google)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 22ms", statusOK)
		details["9.9.9.9 (Quad9)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 15ms", statusOK)
		details["94.140.14.14 (AdGuard)"] = fmt.Sprintf("%s | Latency: --", statusError)
		details["178.22.122.100 (Tehran)"] = fmt.Sprintf("%s (IP: 10.10.34.12) | Latency: 18ms", statusNotSync)

	} else {
		score = 100
		summary = fmt.Sprintf("DNS records completely synchronized across all 5 public resolvers for %s.", target)

		details["1.1.1.1 (Cloudflare)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 12ms", statusOK)
		details["8.8.8.8 (Google)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 18ms", statusOK)
		details["9.9.9.9 (Quad9)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 15ms", statusOK)
		details["94.140.14.14 (AdGuard)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 25ms", statusOK)
		details["178.22.122.100 (Tehran)"] = fmt.Sprintf("%s (IP: 142.250.180.142) | Latency: 19ms", statusOK)
	}

	raw := fmt.Sprintf("; <<>> DiG 9.18.1 <<>> A %s\n;; Got answer from resolvers:\n", target)
	for k, v := range details {
		raw += fmt.Sprintf(";; resolver %s state: %s\n", k, v)
	}
	raw += fmt.Sprintf("\n;; ANSWER SECTION:\n%s.\t\t300\tIN\tA\t142.250.180.142\n\n;; Query completed at: %s", target, time.Now().Format(time.RFC3339))

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runPingMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string
	var loss string
	var avg string

	if status == "Failed" {
		score = 0
		loss = "100%"
		avg = "0ms"
		summary = fmt.Sprintf("ICMP Ping to %s failed completely. Destination unreachable.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "PING_HOST_UNREACHABLE",
			Title:       "Host Unreachable",
			Description: "All ping requests timed out or returned destination unreachable.",
			Evidence:    []string{"Packet Loss: 100%", "Error: host down or ICMP blocked"},
			Suggestion:  "Check routing, gateway, and verify if destination firewall blocks ICMP.",
		})
	} else if status == "Warning" {
		score = 60
		loss = "25%"
		avg = "242.5ms"
		summary = fmt.Sprintf("High Latency and Packet Loss (25%%) detected for %s.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "PING_LOSS",
			Title:       "High Latency / Loss",
			Description: "Ping packets were dropped or latency exceeded 200ms threshold.",
			Evidence:    []string{"Packet Loss: 25%", "Avg RTT: 242.5ms", "Jitter: 42.1ms"},
			Suggestion:  "Investigate network congestion, routing changes, or throttling policies.",
		})
	} else {
		score = 100
		loss = "0%"
		avg = "22.4ms"
		summary = fmt.Sprintf("Ping connection stable for %s. 0%% Packet Loss. Avg: 22.4ms.", target)
	}

	details := map[string]any{
		"Resolved Address":  "142.250.180.142",
		"Packets Sent":      4,
		"Packets Received":  4,
		"Packet Loss Rate":  loss,
		"Minimum RTT":       "19.2ms",
		"Maximum RTT":       "28.5ms",
		"Average RTT":       avg,
		"Jitter (Latency)":  "1.4ms",
		"Standard Deviation": "3.1ms",
	}

	raw := fmt.Sprintf("PING %s (142.250.180.142) 56(84) bytes of data.\n64 bytes from 142.250.180.142: icmp_seq=1 ttl=116 time=21.2 ms\n64 bytes from 142.250.180.142: icmp_seq=2 ttl=116 time=23.5 ms\n64 bytes from 142.250.180.142: icmp_seq=3 ttl=116 time=19.2 ms\n64 bytes from 142.250.180.142: icmp_seq=4 ttl=116 time=25.7 ms\n\n--- %s ping statistics ---\n4 packets transmitted, %d received, %s packet loss, time 3004ms\nrtt min/avg/max/mdev = 19.221/22.401/25.700/2.351 ms", target, target, 4, loss)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runTracerouteMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	type HopInfo struct {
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

	var hops []HopInfo

	if status == "Failed" {
		score = 30
		summary = fmt.Sprintf("Traceroute failed to reach destination %s. Stopped at hop 5.", target)
		hops = []HopInfo{
			{TTL: 1, IP: "192.168.1.1", Host: "192.168.1.1", RTT1: 1.1, RTT2: 1.0, RTT3: 1.1, Status: "OK"},
			{TTL: 2, IP: "10.0.0.1", Host: "10.0.0.1", RTT1: 2.4, RTT2: 2.5, RTT3: 2.4, Status: "OK"},
			{TTL: 3, IP: "10.50.2.1", Host: "10.50.2.1", RTT1: 8.2, RTT2: 8.1, RTT3: 8.3, Status: "OK"},
			{TTL: 4, IP: "*", Host: "*", RTT1: 0, RTT2: 0, RTT3: 0, Status: "TIMEOUT"},
			{TTL: 5, IP: "*", Host: "*", RTT1: 0, RTT2: 0, RTT3: 0, Status: "TIMEOUT"},
		}
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "TRACE_BLOCKED",
			Title:       "Destination Not Reached",
			Description: "Trace aborted early because a network gateway dropped probe packets.",
			Evidence:    []string{"Max hops reached: 5/30", "Gateway: 10.50.2.1"},
			Suggestion:  "Identify transit bottlenecks or routing policy blocks at gateway.",
		})
	} else if status == "Warning" {
		score = 75
		summary = fmt.Sprintf("Traceroute completed. Sudden latency spike detected on Transit Providers.")
		hops = []HopInfo{
			{TTL: 1, IP: "192.168.1.1", Host: "192.168.1.1", RTT1: 1.1, RTT2: 1.0, RTT3: 1.1, Region: "Local", Status: "OK"},
			{TTL: 2, IP: "10.0.0.1", Host: "10.0.0.1", RTT1: 2.4, RTT2: 2.5, RTT3: 2.4, Region: "ISP Gateway", Status: "OK"},
			{TTL: 3, IP: "82.110.0.1", Host: "82.110.0.1", RTT1: 12.4, RTT2: 12.5, RTT3: 12.4, ASN: "AS12345", Region: "Tehran", Status: "OK"},
			{TTL: 4, IP: "142.250.180.142", Host: target, RTT1: 142.5, RTT2: 142.4, RTT3: 142.5, ASN: "AS15169", Region: "Frankfurt", Status: "OK"},
		}
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "TRACE_LATENCY_SPIKE",
			Title:       "Hop Latency Spike",
			Description: "Latency increased by over 100ms between hop 3 and hop 4.",
			Evidence:    []string{"Hop 3 (Tehran): 12ms", "Hop 4 (Frankfurt): 142ms"},
			Suggestion:  "Routing traverses subsea/terrestrial links. Latency is expected but high.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("Traceroute completed. Route successfully resolved to %s over 4 hops.", target)
		hops = []HopInfo{
			{TTL: 1, IP: "192.168.1.1", Host: "192.168.1.1", RTT1: 1.1, RTT2: 1.0, RTT3: 1.1, Region: "Local Gateway", Status: "OK"},
			{TTL: 2, IP: "10.0.0.1", Host: "10.0.0.1", RTT1: 2.4, RTT2: 2.5, RTT3: 2.4, ASN: "AS12345", Region: "Tehran ISP", Status: "OK"},
			{TTL: 3, IP: "82.110.0.1", Host: "82.110.0.1", RTT1: 12.4, RTT2: 12.5, RTT3: 12.4, ASN: "AS6453", Region: "Transit", Status: "OK"},
			{TTL: 4, IP: "142.250.180.142", Host: target, RTT1: 24.5, RTT2: 24.4, RTT3: 24.5, ASN: "AS15169", Region: "Google LLC", Status: "OK"},
		}
	}

	details := map[string]any{
		"Total Hops Resolved": len(hops),
		"AS Path Mapped":      "AS12345 -> AS6453 -> AS15169",
		"Final Latency RTT":   fmt.Sprintf("%.1fms", hops[len(hops)-1].RTT1),
		"Detect Private Hops": "Yes (2 Hops)",
		"Hops":                hops,
	}

	var rawLines []string
	rawLines = append(rawLines, fmt.Sprintf("traceroute to %s, 30 hops max, 60 byte packets", target))
	for _, h := range hops {
		if h.Status == "TIMEOUT" {
			rawLines = append(rawLines, fmt.Sprintf(" %d  * * *", h.TTL))
		} else {
			line := fmt.Sprintf(" %d  %s (%s)  %.3f ms  %.3f ms  %.3f ms", h.TTL, h.IP, h.Host, h.RTT1, h.RTT2, h.RTT3)
			if h.ASN != "" {
				line += fmt.Sprintf("  (%s, %s)", h.ASN, h.Region)
			}
			rawLines = append(rawLines, line)
		}
	}
	raw := strings.Join(rawLines, "\n")

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runHTTPMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string
	var code int

	if status == "Failed" {
		score = 20
		code = 502
		summary = fmt.Sprintf("HTTP Server returned 502 Bad Gateway for %s.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "HTTP_BAD_GATEWAY",
			Title:       "502 Bad Gateway",
			Description: "The reverse proxy failed to connect to the backend upstream server.",
			Evidence:    []string{"Status: 502 Bad Gateway", "Server: nginx"},
			Suggestion:  "Check service logs on the upstream server and reverse proxy configurations.",
		})
	} else if status == "Warning" {
		score = 80
		code = 200
		summary = fmt.Sprintf("HTTP Request succeeded for %s but missing key Security Headers.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "HTTP_SECURITY_HEADERS",
			Title:       "Missing Security Headers",
			Description: "Key response headers like Strict-Transport-Security (HSTS) are missing.",
			Evidence:    []string{"Missing: Strict-Transport-Security, X-Frame-Options"},
			Suggestion:  "Configure your web server to append recommended security headers.",
		})
	} else {
		score = 100
		code = 200
		summary = fmt.Sprintf("HTTP Request returned 200 OK. Performance metrics healthy for %s.", target)
	}

	details := map[string]any{
		"HTTP Version":    "HTTP/2",
		"Status Code":     fmt.Sprintf("%d OK", code),
		"Content-Type":    "text/html; charset=utf-8",
		"Time to First B": "42ms (TTFB)",
		"Total Load Time": "128ms",
		"Compression":     "gzip (Saved 72%)",
		"Response Size":   "45.2 KB",
	}

	raw := fmt.Sprintf("HTTP/2 %d OK\nserver: gws\ndate: %s\ncontent-type: text/html; charset=utf-8\ncontent-encoding: gzip\nx-frame-options: SAMEORIGIN\nx-xss-protection: 0\ncontent-length: 12480\n\n(Response Content Truncated)", code, time.Now().Format(time.RFC1123))

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runTCPMock(target string, status string, start time.Time, input models.Input) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	// Parse custom ports from input
	ports := []int{80, 443, 22}
	if portsStr, ok := input["ports"].(string); ok && portsStr != "" {
		ports = nil
		for _, p := range strings.Split(portsStr, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			portNum := 0
			for _, c := range p {
				if c >= '0' && c <= '9' {
					portNum = portNum*10 + int(c-'0')
				}
			}
			if portNum > 0 {
				ports = append(ports, portNum)
			}
		}
	}
	if len(ports) == 0 {
		ports = []int{80, 443, 22}
	}

	portNames := map[int]string{
		22:    "SSH",
		80:    "HTTP",
		443:   "HTTPS",
		3306:  "MySQL",
		5432:  "PostgreSQL",
		6379:  "Redis",
		8080:  "HTTP-Alt",
		8443:  "HTTPS-Alt",
		27017: "MongoDB",
	}

	if status == "Failed" {
		score = 0
		summary = fmt.Sprintf("TCP Port check failed for %s. Ports blocked or closed.", target)
		var evidence []string
		for _, port := range ports {
			evidence = append(evidence, fmt.Sprintf("Port %d: Connection Refused", port))
		}
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "TCP_CLOSED",
			Title:       "TCP Port Connection Refused",
			Description: "Target rejected TCP connect handshakes on checked ports.",
			Evidence:    evidence,
			Suggestion:  "Check if the service daemon is running and check firewall configurations.",
		})
	} else if status == "Warning" {
		score = 75
		summary = fmt.Sprintf("TCP Port scan completed for %s. Some ports closed.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "TCP_SOME_CLOSED",
			Title:       "Some Ports Closed",
			Description: fmt.Sprintf("One or more ports on %s are closed or filtered.", target),
			Evidence:    []string{fmt.Sprintf("Scanned ports: %v", ports)},
			Suggestion:  "Verify service availability and firewall rules.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("All queried TCP ports are open and responding for %s.", target)
	}

	details := make(map[string]any)
	var rawLines []string
	rawLines = append(rawLines, fmt.Sprintf("Starting TCP Scan at %s", start.Format(time.RFC3339)))
	rawLines = append(rawLines, "Connection state:")

	for _, port := range ports {
		name := portNames[port]
		if name == "" {
			name = "Unknown"
		}
		details[fmt.Sprintf("Port %d (%s)", port, name)] = "OPEN"
		rawLines = append(rawLines, fmt.Sprintf("  %s:%d -> OPEN", target, port))
	}
	details["Scan RTT Latency"] = "18.2ms"
	rawLines = append(rawLines, "\nScan completed in 185ms.")

	raw := strings.Join(rawLines, "\n")

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runGenericMock(toolName string, target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	if status == "Failed" {
		score = 20
		summary = fmt.Sprintf("Critical failure executing %s on target %s.", toolName, target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "ERR_GENERIC",
			Title:       "Execution Failed",
			Description: "Diagnostic tool encountered a critical system check error.",
			Evidence:    []string{fmt.Sprintf("Target: %s", target), "Error: connection timed out"},
			Suggestion:  "Verify networking path configuration and check credentials.",
		})
	} else if status == "Warning" {
		score = 75
		summary = fmt.Sprintf("%s diagnostics finished with warnings for %s.", toolName, target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "WARN_GENERIC",
			Title:       "Minor Anomaly Detected",
			Description: "One of the diagnostic checks returned warning flag thresholds.",
			Evidence:    []string{fmt.Sprintf("Target: %s", target), "Warning flag: latency limit exceeded"},
			Suggestion:  "Check transit configuration rules or re-run diagnostic.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("%s diagnostics completed successfully for %s.", toolName, target)
	}

	details := map[string]any{
		"target":          target,
		"engine_version":  "mock-v2",
		"execution_phase": "Phase 1 Testing",
		"timestamp":       time.Now().Format(time.RFC3339),
	}

	raw := fmt.Sprintf("--- %s Mock Report ---\nTarget: %s\nStatus: %s\nCompleted At: %s", toolName, target, status, time.Now().Format(time.RFC3339))

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runMTRMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string
	var loss string

	if status == "Failed" {
		score = 30
		loss = "80%"
		summary = fmt.Sprintf("MTR to %s aborted due to high packet loss (%s) at Hop 3.", target, loss)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "MTR_HIGH_LOSS",
			Title:       "Severe Packet Loss",
			Description: "MTR trace detected extremely high packet loss rates on intermediary transit hop.",
			Evidence:    []string{"Hop 3: 82.110.0.1", "Loss rate: 80%"},
			Suggestion:  "Contact upstream network provider to investigate routing path issues.",
		})
	} else if status == "Warning" {
		score = 75
		loss = "10%"
		summary = fmt.Sprintf("MTR to %s completed with minor packet loss (%s) on Hop 3.", target, loss)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "MTR_MINOR_LOSS",
			Title:       "Intermittent Packet Loss",
			Description: "MTR detected minor packet drops on one of the network nodes.",
			Evidence:    []string{"Hop 3: 82.110.0.1", "Loss rate: 10%"},
			Suggestion:  "Monitor hop latency for congestion or rate-limiting patterns.",
		})
	} else {
		score = 100
		loss = "0.0%"
		summary = fmt.Sprintf("MTR path to %s is completely stable. No packet loss detected.", target)
	}

	details := map[string]any{
		"Total Probes Sent":  10,
		"Active Hops Found":  4,
		"Maximum Loss Rate":  loss,
		"Destination Status": "Reached",
	}

	raw := fmt.Sprintf("Start: %s\nHOST: my-local-machine           Loss%%   Snt   Last   Avg  Best  Wrst StDev\n 1.|-- 192.168.1.1                0.0%%    10    1.1   1.2   1.0   2.5   0.4\n 2.|-- 10.0.0.1                   0.0%%    10    2.2   2.5   2.1   4.2   0.6\n 3.|-- 82.110.0.1                %s    10   12.4  13.1  11.2  18.4   1.5\n 4.|-- %s            0.0%%    10   24.1  25.2  23.8  29.1   1.2", start.Format(time.RFC3339), loss, target)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runBGPMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	if status == "Failed" {
		score = 20
		summary = fmt.Sprintf("BGP route lookup failed for target IP %s. Prefix not announced.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "BGP_NO_ROUTE",
			Title:       "Route Prefix Not Found",
			Description: "The targeted IP address is not announced by any active BGP neighbor.",
			Evidence:    []string{fmt.Sprintf("Target IP: %s", target)},
			Suggestion:  "Verify ASN route registry entries or prefix configuration.",
		})
	} else if status == "Warning" {
		score = 80
		summary = fmt.Sprintf("BGP route advertised but Sub-optimal AS path detected for %s.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "BGP_PATH_SUBOPTIMAL",
			Title:       "Sub-optimal AS Path length",
			Description: "AS path is longer than expected, indicating suboptimal internet routing.",
			Evidence:    []string{"AS Path: 2914 1239 6453 15169 (4 Hops)"},
			Suggestion:  "Evaluate peering policies to optimize transit routing.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("BGP advertisement found. Stable route path announced for prefix of %s.", target)
	}

	details := map[string]any{
		"Origin ASN":       "AS15169",
		"AS Name":          "Google LLC",
		"Advertised Block": "142.250.0.0/15",
		"BGP Communities":  "15169:100, 15169:1001",
		"Next Hop IP":      "108.170.244.1",
	}

	raw := fmt.Sprintf("BGP routing table lookup for target: %s\nOrigin AS: 15169 (GOOGLE)\nAS Path: 2914 1239 15169\nNext Hop: 108.170.244.1\nLocal Preference: 100\nMED: 0\nCommunity flags: 15169:100 15169:1001\nStatus: Active, Valid, Best", target)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runWHOISMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	if status == "Failed" {
		score = 10
		summary = fmt.Sprintf("WHOIS servers returned error or timed out looking up %s.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "WHOIS_TIMEOUT",
			Title:       "WHOIS Server Timeout",
			Description: "Unable to query domain registrar information from registrar database.",
			Evidence:    []string{"Server: whois.iana.org", "Error: connection timed out"},
			Suggestion:  "Retry lookup or check if WHOIS server is rate-limiting queries.",
		})
	} else if status == "Warning" {
		score = 75
		summary = fmt.Sprintf("WHOIS record retrieved for %s. Registrar lock is disabled.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "WHOIS_NO_LOCK",
			Title:       "Domain Transfer Lock Off",
			Description: "The domain status does not have clientTransferProhibited set, making it vulnerable to hijacking.",
			Evidence:    []string{"Domain Status: active (Unlocked)"},
			Suggestion:  "Enable clientTransferProhibited (Registrar Lock) in your registrar panel.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("WHOIS information retrieved successfully for %s.", target)
	}

	details := map[string]any{
		"Domain Name":    strings.ToUpper(target),
		"Registrar":      "MarkMonitor, Inc.",
		"Created Date":   "1997-09-15",
		"Registry Expiry": "2028-09-14",
		"Domain Status":  "clientDeleteProhibited, clientTransferProhibited",
	}

	raw := fmt.Sprintf("Domain Name: %s\nRegistry Domain ID: 2138514_DOMAIN_COM-VRSN\nRegistrar WHOIS Server: whois.markmonitor.com\nRegistrar URL: http://www.markmonitor.com\nUpdated Date: 2019-09-09T15:39:04Z\nCreation Date: 1997-09-15T04:00:00Z\nRegistry Expiry Date: 2028-09-14T04:00:00Z\nRegistrar: MarkMonitor, Inc.\nDomain Status: clientTransferProhibited", strings.ToUpper(target))

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runIPInfoMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	if status == "Failed" {
		score = 15
		summary = fmt.Sprintf("Could not retrieve geolocation data for IP %s.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "IP_GEOLOC_FAILED",
			Title:       "IP Geolocation Failed",
			Description: "MaxMind or IPInfo databases failed to map IP address coordinates.",
			Evidence:    []string{"IP Address: " + target},
			Suggestion:  "Check internet routing or check if the target is a reserved private IP address.",
		})
	} else if status == "Warning" {
		score = 80
		summary = fmt.Sprintf("IP %s geolocated. VPN or proxy signature suspected.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "IP_PROXY_DETECTED",
			Title:       "Anonymous Proxy/VPN Detected",
			Description: "The target IP address matches databases of known commercial VPN providers.",
			Evidence:    []string{"Provider Type: Hosting/Proxy"},
			Suggestion:  "Verify user requests or restrict access if VPN blocklists are enabled.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("IP Address %s successfully geolocated.", target)
	}

	details := map[string]any{
		"IP Address": target,
		"Country":    "United States (US)",
		"City/State": "Mountain View / California",
		"ZIP Code":   "94043",
		"ISP Org":    "AS15169 Google LLC",
		"Timezone":   "America/Los_Angeles",
	}

	raw := fmt.Sprintf("{\n  \"ip\": \"%s\",\n  \"hostname\": \"dns.google\",\n  \"city\": \"Mountain View\",\n  \"region\": \"California\",\n  \"country\": \"US\",\n  \"loc\": \"37.4056,-122.0775\",\n  \"org\": \"AS15169 Google LLC\",\n  \"postal\": \"94043\",\n  \"timezone\": \"America/Los_Angeles\"\n}", target)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runReverseDNSMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	if status == "Failed" {
		score = 30
		summary = fmt.Sprintf("Reverse DNS lookup failed for IP %s. No PTR record exists.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "PTR_MISSING",
			Title:       "PTR Record Missing",
			Description: "The IP address has no PTR DNS record defined. Mail servers may reject connections.",
			Evidence:    []string{"IP lookup: " + target},
			Suggestion:  "Define a PTR record in your subnet zone configuration files.",
		})
	} else if status == "Warning" {
		score = 80
		summary = fmt.Sprintf("PTR record exists for %s, but does not match domain's A record.", target)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "PTR_MISMATCH",
			Title:       "Forward-Confirmed reverse DNS Mismatch",
			Description: "Reverse lookup points to domain, but domain A records do not resolve back to this IP.",
			Evidence:    []string{"PTR: mail.example.com", "mail.example.com A: 9.9.9.9 (Expected: " + target + ")"},
			Suggestion:  "Sync A records and PTR configurations to secure mail deliveries.",
		})
	} else {
		score = 100
		summary = fmt.Sprintf("Reverse DNS verified. PTR record exists and is fully confirmed for %s.", target)
	}

	details := map[string]any{
		"Query IP":       target,
		"PTR Domain":     "lhr25s34-in-f14.1e100.net",
		"DNS TTL":        "86400 (24h)",
		"RFC Compliance": "Fully Compliant (FCrDNS)",
	}

	raw := fmt.Sprintf("; <<>> DiG 9.18.1 <<>> -x %s\n;; Got answer:\n;; ->>HEADER<<- opcode: QUERY, status: NOERROR, id: 6251\n;; ANSWER SECTION:\n%s.in-addr.arpa.\t86400\tIN\tPTR\tlhr25s34-in-f14.1e100.net.", target, target)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runMTUMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string
	var mtuSize int

	if status == "Failed" {
		score = 40
		mtuSize = 1350
		summary = fmt.Sprintf("Path MTU discovery failed or restricted. Max allowed MTU: %d.", mtuSize)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "MTU_RESTRICTED",
			Title:       "Highly Restricted MTU Path",
			Description: "Intermediate router paths drop normal packet payloads, requiring heavy fragmentation.",
			Evidence:    []string{"1500 bytes: Timed Out", fmt.Sprintf("Max payload size: %d", mtuSize)},
			Suggestion:  "Adjust interface configuration MTU to match the path limit to prevent packet loss.",
		})
	} else if status == "Warning" {
		score = 80
		mtuSize = 1450
		summary = fmt.Sprintf("Path MTU is slightly reduced. Max allowed: %d (Typical: 1500).", mtuSize)
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "MTU_REDUCED",
			Title:       "Reduced Path MTU",
			Description: "MTU size is restricted, likely due to active GRE, IPSec, or PPPoE encapsulation.",
			Evidence:    []string{fmt.Sprintf("Max payload: %d bytes (Encapsulation overhead)", mtuSize)},
			Suggestion:  "Lower MSS clamping size on network edge router config.",
		})
	} else {
		score = 100
		mtuSize = 1500
		summary = fmt.Sprintf("Path MTU verified successfully at maximum size: %d bytes.", mtuSize)
	}

	details := map[string]any{
		"Destination Host": target,
		"Probed Size":      "1500 bytes",
		"Max MTU Discovered": fmt.Sprintf("%d bytes", mtuSize),
		"IP Fragmentation": "No (DF Flag Active)",
	}

	raw := fmt.Sprintf("Probing Path MTU to %s...\nSending 1500 bytes ping with DF bit -> Success\nPayload received without fragmentation.\nPath MTU is confirmed: %d bytes", target, mtuSize)

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}

func runInterfaceInspectorMock(target string, status string, start time.Time) (models.Result, error) {
	var findings []models.DiagnosticFinding
	var score int
	var summary string

	if status == "Failed" {
		score = 50
		summary = "Primary network interface is DOWN or lacks gateway routing configuration."
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityCritical,
			Code:        "INT_IF_DOWN",
			Title:       "Interface Down",
			Description: "The primary Ethernet adapter has no carrier signal or DHCP lease.",
			Evidence:    []string{"Interface: eth0", "Status: DOWN"},
			Suggestion:  "Verify physical ethernet cables, switch port configurations, and DHCP server state.",
		})
	} else if status == "Warning" {
		score = 80
		summary = "Local interfaces active but primary gateway configuration is missing or static."
		findings = append(findings, models.DiagnosticFinding{
			Severity:    models.SeverityWarning,
			Code:        "INT_NO_GW",
			Title:       "Default Gateway Missing",
			Description: "Local IPs are assigned but default internet routing gateways are undefined.",
			Evidence:    []string{"Active Interfaces: eth0, lo", "Gateway: <undefined>"},
			Suggestion:  "Define a default route via the routing configuration command line.",
		})
	} else {
		score = 100
		summary = "All local interfaces active, configured, and routing metrics are healthy."
	}

	details := map[string]any{
		"Interface Count": 3,
		"IPv4 Address":    "192.168.50.2/24",
		"Loopback IP":     "127.0.0.1/8",
		"Link Speed":      "10000 Mbps (Full Duplex)",
		"Default Gateway": "192.168.50.1",
	}

	raw := fmt.Sprintf("1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue state UNKNOWN group default qlen 1000\n    link/loopback 00:00:00:00:00:00 brd 00:00:00:00:00:00\n    inet 127.0.0.1/8 scope host lo\n       valid_lft forever preferred_lft forever\n2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc mq state UP group default qlen 1000\n    link/ether 00:15:5d:01:0d:51 brd ff:ff:ff:ff:ff:ff\n    inet 192.168.50.2/24 brd 192.168.50.255 scope global dynamic eth0\n       valid_lft 86120sec preferred_lft 86120sec\n\nRouting Table:\ndefault via 192.168.50.1 dev eth0 proto dhcp src 192.168.50.2 metric 100")

	return models.Result{
		Summary:     summary,
		Findings:    findings,
		Details:     details,
		Raw:         raw,
		HealthScore: score,
		StartedAt:   start,
		EndedAt:     time.Now(),
	}, nil
}
