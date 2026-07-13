package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"opsdoctor/internal/tools/mocktool"
	"opsdoctor/pkg/models"

	"github.com/spf13/cobra"
)

var outputFormat string

func init() {
	// Add persistent --output flag to subcommands
	sslCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, yaml, plain")
	dnsCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, yaml, plain")
	dnsCmd.Flags().String("type", "A", "DNS Query record type (e.g. A, AAAA, CNAME, MX, TXT)")
	pingCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, yaml, plain")
	pingCmd.Flags().Int("count", 4, "Number of ping packets to send")
	traceCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, yaml, plain")
	httpCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, yaml, plain")
	tcpCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, yaml, plain")
	tcpCmd.Flags().String("ports", "80,443", "Comma-separated list of ports to scan")

	rootCmd.AddCommand(sslCmd)
	rootCmd.AddCommand(dnsCmd)
	rootCmd.AddCommand(pingCmd)
	rootCmd.AddCommand(traceCmd)
	rootCmd.AddCommand(httpCmd)
	rootCmd.AddCommand(tcpCmd)
}

var sslCmd = &cobra.Command{
	Use:   "ssl [target]",
	Short: "Check SSL/TLS certificate of a target domain",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		input := models.Input{
			"target":       target,
			"duration":     2,
			"final_status": "Success",
		}
		return runSyncTool("SSL Checker", target, input, outputFormat)
	},
}

var dnsCmd = &cobra.Command{
	Use:   "dns [target]",
	Short: "Query DNS records for a target domain",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		recordType, _ := cmd.Flags().GetString("type")
		input := models.Input{
			"target":       target,
			"record_type":  recordType,
			"duration":     2,
			"final_status": "Success",
		}
		return runSyncTool("DNS Checker", target, input, outputFormat)
	},
}

var pingCmd = &cobra.Command{
	Use:   "ping [target]",
	Short: "Ping doctor connectivity diagnostics",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		count, _ := cmd.Flags().GetInt("count")
		input := models.Input{
			"target":       target,
			"count":        count,
			"duration":     3,
			"final_status": "Success",
		}
		return runSyncTool("Ping Doctor", target, input, outputFormat)
	},
}

var traceCmd = &cobra.Command{
	Use:   "trace [target]",
	Short: "Trace route path hop diagnostics",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		input := models.Input{
			"target":       target,
			"duration":     4,
			"final_status": "Success",
		}
		return runSyncTool("Traceroute", target, input, outputFormat)
	},
}

var httpCmd = &cobra.Command{
	Use:   "http [target]",
	Short: "HTTP inspector tool diagnostics",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		input := models.Input{
			"target":       target,
			"duration":     3,
			"final_status": "Success",
		}
		return runSyncTool("HTTP Inspector", target, input, outputFormat)
	},
}

var tcpCmd = &cobra.Command{
	Use:   "tcp [target]",
	Short: "TCP Port Checker scanning helper",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		ports, _ := cmd.Flags().GetString("ports")
		input := models.Input{
			"target":       target,
			"ports":        ports,
			"duration":     3,
			"final_status": "Success",
		}
		return runSyncTool("TCP Port Checker", target, input, outputFormat)
	},
}

func runSyncTool(toolName string, target string, input models.Input, outputFormat string) error {
	tool := mocktool.NewMockTool(toolName)
	ctx := context.Background()
	events := make(chan models.Event, 100)

	// Consume events in background
	go func() {
		for ev := range events {
			if outputFormat == "plain" && ev.Type == models.EventLog {
				fmt.Printf("[%s] %s\n", ev.Timestamp.Format("15:04:05"), ev.Message)
			}
		}
	}()

	res, err := tool.Run(ctx, input, events)
	close(events)
	if err != nil {
		return err
	}

	switch outputFormat {
	case "json":
		data, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))

	case "yaml":
		fmt.Printf("summary: %q\n", res.Summary)
		fmt.Printf("health_score: %d\n", res.HealthScore)
		fmt.Println("findings:")
		for _, f := range res.Findings {
			fmt.Printf("  - severity: %s\n", f.Severity)
			fmt.Printf("    code: %s\n", f.Code)
			fmt.Printf("    title: %q\n", f.Title)
			fmt.Printf("    description: %q\n", f.Description)
			fmt.Printf("    suggestion: %q\n", f.Suggestion)
		}
		fmt.Printf("raw: |\n%s\n", indentString(res.Raw, "  "))

	case "plain":
		fmt.Println("\n--- RESULT SUMMARY ---")
		fmt.Printf("Health Score: %d/100\n", res.HealthScore)
		fmt.Println(res.Summary)
		if len(res.Findings) > 0 {
			fmt.Println("\nFindings:")
			for _, f := range res.Findings {
				fmt.Printf("[%s] %s: %s (Suggestion: %s)\n", f.Severity, f.Title, f.Description, f.Suggestion)
			}
		}

	default: // table
		fmt.Printf("\n%-15s │ %-45s\n", "Metric/Field", "Value")
		fmt.Println(strings.Repeat("─", 65))
		fmt.Printf("%-15s │ %d/100\n", "Health Score", res.HealthScore)
		fmt.Printf("%-15s │ %s\n", "Summary", res.Summary)
		fmt.Printf("%-15s │ %s\n", "Completed At", res.EndedAt.Format(time.RFC3339))
		if len(res.Findings) > 0 {
			fmt.Println("\nFindings:")
			for _, f := range res.Findings {
				fmt.Printf("[%s] %s - %s\n", f.Severity, f.Title, f.Description)
			}
		}
	}

	return nil
}

func indentString(s string, indent string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = indent + line
	}
	return strings.Join(lines, "\n")
}
