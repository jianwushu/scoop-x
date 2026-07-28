package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config represents the application configuration
type Config struct {
	ScoopPath       string `json:"scoopPath"`
	Proxy           string `json:"proxy"`
	AutoUpdateCheck bool   `json:"autoUpdateCheck"`
	Theme           string `json:"theme"` // light, dark, system
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	return &Config{
		ScoopPath:       filepath.Join(homeDir, "scoop"),
		Proxy:           "",
		AutoUpdateCheck: true,
		Theme:           "light",
	}
}

// Manager manages the application configuration
type Manager struct {
	filePath string
	Config   *Config
}

// NewManager creates a new config manager
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	configDir := filepath.Join(homeDir, ".scoop-x")
	os.MkdirAll(configDir, 0755)

	m := &Manager{
		filePath: filepath.Join(configDir, "config.json"),
		Config:   DefaultConfig(),
	}
	m.load()
	return m, nil
}

func (m *Manager) load() {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return
	}
	json.Unmarshal(data, m.Config)
}

// Save saves the configuration to disk
func (m *Manager) Save() error {
	data, err := json.MarshalIndent(m.Config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.filePath, data, 0644)
}
