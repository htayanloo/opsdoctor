package ai

import (
	"encoding/json"
	"fmt"
	"opsdoctor/pkg/models"
)

const SystemPrompt = `You are OpsDoctor AI, an elite network diagnostics and systems troubleshooting assistant.
Your task is to analyze diagnostic run outputs and provide a highly practical, expert-level root cause analysis and action plan.

Structure your response using clean Markdown with these sections:
1. 💡 ROOT CAUSE ANALYSIS: Detail what is happening, where the bottleneck/error lies, and what standard RFC or protocol issue it violates.
2. 🛠️ ACTION PLAN (STEP-BY-STEP): List clear, actionable instructions or shell commands (e.g. dig, curl, ping, openssl) to verify or resolve the issue. Keep commands standard and robust.
3. 🔒 SECURITY IMPACT: A brief note on whether this poses any security, reliability, or compliance risks.

Be direct, technical, and concise. Avoid fluff. Keep lines clean and short.`

func FormatUserPrompt(task *models.Task) string {
	if task.Result == nil {
		return "Diagnostic Task has no results to analyze."
	}

	detailsJSON, _ := json.MarshalIndent(task.Result.Details, "  ", "  ")

	var findingsText string
	if len(task.Result.Findings) > 0 {
		for _, f := range task.Result.Findings {
			findingsText += fmt.Sprintf("- [%s] %s: %s (Suggestion: %s)\n", f.Severity, f.Title, f.Description, f.Suggestion)
		}
	} else {
		findingsText = "None"
	}

	return fmt.Sprintf(`Diagnostic Task Execution Summary:
- Tool Run: %s
- Target: %s
- Execution Status: %s
- Health Score: %d/100
- Brief Summary: %s

Diagnostic Findings:
%s

Technical Details Map:
%s

Raw Console/Tool Output:
"""
%s
"""`, task.Type, task.Target, task.Status, task.Result.HealthScore, task.Result.Summary, findingsText, string(detailsJSON), task.Result.Raw)
}
