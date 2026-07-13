package tui

import (
	"reflect"
	"testing"
)

func TestDetectClipboardType(t *testing.T) {
	tests := []struct {
		input        string
		expectedType string
		expectedVal  string
	}{
		{"1.1.1.1", "ip", "1.1.1.1"},
		{"2001:db8::1", "ip", "2001:db8::1"},
		{"192.168.1.0/24", "cidr", "192.168.1.0/24"},
		{"google.com", "domain", "google.com"},
		{"sub.example.co.uk:443", "domain", "sub.example.co.uk"}, // Splitting host/port
		{"https://google.com/search?q=test", "domain", "google.com"}, // Parsing URL
		{"http://10.10.10.10:8080/index.html", "ip", "10.10.10.10"}, // Parsing URL + port
		{"ping 192.168.50.2 now", "ip", "192.168.50.2"}, // Regex fallback search
		{"check 172.16.0.0/12 subnet", "cidr", "172.16.0.0/12"}, // Regex fallback CIDR
		{"not-a-valid-domain", "", ""},
		{"   ", "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			typ, val := detectClipboardType(tc.input)
			if typ != tc.expectedType || val != tc.expectedVal {
				t.Errorf("For input %q: expected (%q, %q), got (%q, %q)", tc.input, tc.expectedType, tc.expectedVal, typ, val)
			}
		})
	}
}

func TestGetChoicesForType(t *testing.T) {
	ipChoices := getChoicesForType("ip")
	expectedIP := []string{
		"Ping Doctor",
		"Traceroute",
		"MTR-like Trace",
		"TCP Port Checker",
		"WHOIS Lookup",
		"IP Information",
		"Reverse DNS",
	}
	if !reflect.DeepEqual(ipChoices, expectedIP) {
		t.Errorf("Expected IP choices %v, got %v", expectedIP, ipChoices)
	}

	cidrChoices := getChoicesForType("cidr")
	expectedCIDR := []string{
		"Ping Doctor",
		"TCP Port Checker",
	}
	if !reflect.DeepEqual(cidrChoices, expectedCIDR) {
		t.Errorf("Expected CIDR choices %v, got %v", expectedCIDR, cidrChoices)
	}

	invalidChoices := getChoicesForType("invalid")
	if invalidChoices != nil {
		t.Errorf("Expected nil choices for invalid type, got %v", invalidChoices)
	}
}
