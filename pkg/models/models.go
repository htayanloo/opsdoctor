package models

import (
	"context"
	"time"
)

type Severity string

const (
	SeverityInfo     Severity = "Info"
	SeverityHealthy  Severity = "Healthy"
	SeverityWarning  Severity = "Warning"
	SeverityCritical Severity = "Critical"
	SeverityUnknown  Severity = "Unknown"
)

type TaskStatus string

const (
	StatusQueued    TaskStatus = "Queued"
	StatusRunning   TaskStatus = "Running"
	StatusSuccess   TaskStatus = "Success"
	StatusWarning   TaskStatus = "Warning"
	StatusFailed    TaskStatus = "Failed"
	StatusCancelled TaskStatus = "Cancelled"
	StatusTimeout   TaskStatus = "Timeout"
)

type Input map[string]any

type DiagnosticFinding struct {
	Severity    Severity `json:"severity"`
	Code        string   `json:"code"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Evidence    []string `json:"evidence"`
	Suggestion  string   `json:"suggestion"`
}

type Result struct {
	Summary     string              `json:"summary"`
	Findings    []DiagnosticFinding `json:"findings"`
	Details     any                 `json:"details"`
	Raw         string              `json:"raw"`
	Metrics     map[string]float64  `json:"metrics"`
	HealthScore int                 `json:"health_score"`
	StartedAt   time.Time           `json:"started_at"`
	EndedAt     time.Time           `json:"ended_at"`
}

type EventType string

const (
	EventProgress EventType = "Progress"
	EventPartial  EventType = "Partial"
	EventLog      EventType = "Log"
)

type Event struct {
	TaskID    string    `json:"task_id"`
	Type      EventType `json:"type"`
	Progress  float64   `json:"progress"` // 0.0 to 1.0
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Data      any       `json:"data"`
}

// Task represents a run of a tool checker
type Task struct {
	ID            string             `json:"id"`
	Type          string             `json:"type"`
	Target        string             `json:"target"`
	Status        TaskStatus         `json:"status"`
	StartTime     time.Time          `json:"start_time"`
	EndTime       time.Time          `json:"end_time"`
	ElapsedTime   time.Duration      `json:"elapsed_time"`
	Progress      float64            `json:"progress"`
	ResultSummary string             `json:"result_summary"`
	Error         string             `json:"error"`
	Input         Input              `json:"input"`
	Result        *Result            `json:"result"`
	CancelFunc    context.CancelFunc `json:"-"`
}
