package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Entry represents a history entry
type Entry struct {
	ID        string `json:"id"`
	Action    string `json:"action"` // install, uninstall, update, bucket_add, bucket_remove
	Target    string `json:"target"` // package name or bucket name
	Version   string `json:"version,omitempty"`
	Timestamp string `json:"timestamp"`
	Success   bool   `json:"success"`
}

// Page represents a paginated history result
type Page struct {
	Entries    []Entry `json:"entries"`
	Total      int     `json:"total"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	TotalPages int     `json:"totalPages"`
}

// Store manages history entries
type Store struct {
	filePath string
	entries  []Entry
}

// NewStore creates a new history store
func NewStore() (*Store, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	configDir := filepath.Join(homeDir, ".scoop-x")
	os.MkdirAll(configDir, 0755)

	store := &Store{
		filePath: filepath.Join(configDir, "history.json"),
	}
	store.load()
	return store, nil
}

func (s *Store) load() {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		s.entries = []Entry{}
		return
	}
	json.Unmarshal(data, &s.entries)
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0644)
}

// AddEntry adds a new history entry
func (s *Store) AddEntry(action, target, version string, success bool) error {
	entry := Entry{
		ID:        generateID(),
		Action:    action,
		Target:    target,
		Version:   version,
		Timestamp: time.Now().Format(time.RFC3339),
		Success:   success,
	}
	s.entries = append([]Entry{entry}, s.entries...)
	return s.save()
}

// GetHistory returns paginated history entries
func (s *Store) GetHistory(page, pageSize int) *Page {
	total := len(s.entries)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	return &Page{
		Entries:    s.entries[start:end],
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}

// GetRecentEntries returns the most recent entries
func (s *Store) GetRecentEntries(count int) []Entry {
	if count > len(s.entries) {
		count = len(s.entries)
	}
	return s.entries[:count]
}

func generateID() string {
	return time.Now().Format("20060102150405") + randomSuffix()
}

func randomSuffix() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = chars[time.Now().UnixNano()%int64(len(chars))]
	}
	return string(b)
}
