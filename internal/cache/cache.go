package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// CacheEntry represents a cached item with metadata
type CacheEntry struct {
	Data      json.RawMessage `json:"data"`
	Timestamp time.Time       `json:"timestamp"`
}

// DiskCache manages persistent cache files in ~/.scoop-x/cache/
type DiskCache struct {
	dir string
}

// NewDiskCache creates a new disk cache manager
func NewDiskCache() (*DiskCache, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(homeDir, ".scoop-x", "cache")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &DiskCache{dir: dir}, nil
}

// Save writes data to a cache file
func (d *DiskCache) Save(key string, data interface{}) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	entry := CacheEntry{
		Data:      raw,
		Timestamp: time.Now(),
	}
	content, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(d.dir, key+".json")
	return os.WriteFile(path, content, 0644)
}

// Load reads data from a cache file. Returns false if file doesn't exist or is corrupted.
func (d *DiskCache) Load(key string, dest interface{}) (time.Time, bool) {
	path := filepath.Join(d.dir, key+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, false
	}
	var entry CacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return time.Time{}, false
	}
	if err := json.Unmarshal(entry.Data, dest); err != nil {
		return time.Time{}, false
	}
	return entry.Timestamp, true
}
