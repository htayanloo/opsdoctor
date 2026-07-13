package history

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type ChatMessage struct {
	ID        int64     `json:"id"`
	TaskID    string    `json:"task_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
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

	dbPath := filepath.Join(configDir, "chat_history.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS chat_messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_id TEXT NOT NULL,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_chat_task_id ON chat_messages(task_id)`); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) SaveMessage(taskID, role, content string) error {
	_, err := s.db.Exec(
		`INSERT INTO chat_messages (task_id, role, content) VALUES (?, ?, ?)`,
		taskID, role, content,
	)
	return err
}

func (s *Store) GetMessages(taskID string) ([]ChatMessage, error) {
	rows, err := s.db.Query(
		`SELECT id, task_id, role, content, created_at FROM chat_messages WHERE task_id = ? ORDER BY id ASC`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []ChatMessage
	for rows.Next() {
		var msg ChatMessage
		if err := rows.Scan(&msg.ID, &msg.TaskID, &msg.Role, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

func (s *Store) DeleteMessages(taskID string) error {
	_, err := s.db.Exec(`DELETE FROM chat_messages WHERE task_id = ?`, taskID)
	return err
}

func (s *Store) HasMessages(taskID string) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE task_id = ?`, taskID).Scan(&count)
	return count > 0, err
}

func (s *Store) GetRecentTasks(limit int) ([]string, error) {
	rows, err := s.db.Query(
		`SELECT DISTINCT task_id FROM chat_messages ORDER BY MAX(id) DESC GROUP BY task_id LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query recent tasks: %w", err)
	}
	defer rows.Close()

	var taskIDs []string
	for rows.Next() {
		var taskID string
		if err := rows.Scan(&taskID); err != nil {
			return nil, err
		}
		taskIDs = append(taskIDs, taskID)
	}
	return taskIDs, rows.Err()
}

func (s *Store) Close() error {
	return s.db.Close()
}
