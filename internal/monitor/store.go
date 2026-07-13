package monitor

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type MonitorItem struct {
	ID        int64    `json:"id"`
	Host      string   `json:"host"`
	Tools     []string `json:"tools"`
	Interval  int      `json:"interval_sec"`
	Enabled   bool     `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

type MonitorResult struct {
	ID        int64     `json:"id"`
	MonitorID int64     `json:"monitor_id"`
	TaskType  string    `json:"task_type"`
	TaskID    string    `json:"task_id"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	Summary   string    `json:"summary"`
	RunAt     time.Time `json:"run_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	configDir := filepath.Join(home, ".config", "opsdoctor")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	dbPath := filepath.Join(configDir, "monitors.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS monitors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		host TEXT NOT NULL,
		tools TEXT NOT NULL,
		interval_sec INTEGER NOT NULL DEFAULT 300,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS monitor_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		monitor_id INTEGER NOT NULL,
		task_type TEXT NOT NULL,
		task_id TEXT NOT NULL,
		status TEXT NOT NULL,
		score INTEGER DEFAULT 0,
		summary TEXT DEFAULT '',
		run_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (monitor_id) REFERENCES monitors(id) ON DELETE CASCADE
	);`

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) AddItem(host string, tools []string, intervalSec int) (int64, error) {
	toolsJSON, _ := json.Marshal(tools)
	result, err := s.db.Exec(
		`INSERT INTO monitors (host, tools, interval_sec) VALUES (?, ?, ?)`,
		host, string(toolsJSON), intervalSec,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) GetItems() ([]MonitorItem, error) {
	rows, err := s.db.Query(`SELECT id, host, tools, interval_sec, enabled, created_at FROM monitors ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MonitorItem
	for rows.Next() {
		var item MonitorItem
		var toolsJSON string
		var enabled int
		if err := rows.Scan(&item.ID, &item.Host, &toolsJSON, &item.Interval, &enabled, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.Enabled = enabled == 1
		json.Unmarshal([]byte(toolsJSON), &item.Tools)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetEnabledItems() ([]MonitorItem, error) {
	rows, err := s.db.Query(`SELECT id, host, tools, interval_sec, enabled, created_at FROM monitors WHERE enabled = 1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MonitorItem
	for rows.Next() {
		var item MonitorItem
		var toolsJSON string
		var enabled int
		if err := rows.Scan(&item.ID, &item.Host, &toolsJSON, &item.Interval, &enabled, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.Enabled = enabled == 1
		json.Unmarshal([]byte(toolsJSON), &item.Tools)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) DeleteItem(id int64) error {
	_, err := s.db.Exec(`DELETE FROM monitors WHERE id = ?`, id)
	return err
}

func (s *Store) ToggleItem(id int64, enabled bool) error {
	val := 0
	if enabled {
		val = 1
	}
	_, err := s.db.Exec(`UPDATE monitors SET enabled = ? WHERE id = ?`, val, id)
	return err
}

func (s *Store) SaveResult(monitorID int64, taskType, taskID, status string, score int, summary string) error {
	_, err := s.db.Exec(
		`INSERT INTO monitor_results (monitor_id, task_type, task_id, status, score, summary) VALUES (?, ?, ?, ?, ?, ?)`,
		monitorID, taskType, taskID, status, score, summary,
	)
	return err
}

func (s *Store) GetLastResults(monitorID int64, limit int) ([]MonitorResult, error) {
	rows, err := s.db.Query(
		`SELECT id, monitor_id, task_type, task_id, status, score, summary, run_at 
		 FROM monitor_results WHERE monitor_id = ? ORDER BY id DESC LIMIT ?`,
		monitorID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MonitorResult
	for rows.Next() {
		var r MonitorResult
		if err := rows.Scan(&r.ID, &r.MonitorID, &r.TaskType, &r.TaskID, &r.Status, &r.Score, &r.Summary, &r.RunAt); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *Store) GetLastResultPerTool(monitorID int64) (map[string]MonitorResult, error) {
	rows, err := s.db.Query(
		`SELECT task_type, status, score, summary 
		 FROM monitor_results WHERE monitor_id = ? 
		 AND id IN (SELECT MAX(id) FROM monitor_results WHERE monitor_id = ? GROUP BY task_type)`,
		monitorID, monitorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make(map[string]MonitorResult)
	for rows.Next() {
		var r MonitorResult
		r.MonitorID = monitorID
		if err := rows.Scan(&r.TaskType, &r.Status, &r.Score, &r.Summary); err != nil {
			return nil, err
		}
		results[r.TaskType] = r
	}
	return results, rows.Err()
}

func (s *Store) Close() error {
	return s.db.Close()
}
