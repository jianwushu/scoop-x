package scoop

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// SearchResult represents a search result
type SearchResult struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Source      string `json:"source"`
	Description string `json:"description"`
	Installed   bool   `json:"installed"`
}

// SearchPackages searches for packages across all buckets
func (c *Client) SearchPackages(keyword string) ([]SearchResult, error) {
	output, err := c.runCommand("search", keyword)
	if err != nil {
		return []SearchResult{}, nil
	}

	return parseSearchResults(output)
}

// SearchPackagesInBucket searches for packages in a specific bucket
func (c *Client) SearchPackagesInBucket(keyword string, bucket string) ([]SearchResult, error) {
	args := []string{"search"}
	if keyword != "" {
		args = append(args, keyword)
	}
	if bucket != "" {
		args = append(args, "-b", bucket)
	}
	output, err := c.runCommand(args...)
	if err != nil {
		return []SearchResult{}, nil
	}
	return parseSearchResults(output)
}

// ListBucketPackages lists all packages from bucket directories
func (c *Client) ListBucketPackages(bucket string) ([]SearchResult, error) {
	scoopRoot := c.getScoopRoot()
	bucketsDir := filepath.Join(scoopRoot, "buckets")

	var results []SearchResult

	if bucket != "" {
		// List packages from a specific bucket
		pkgs, err := c.listPackagesFromBucketDir(filepath.Join(bucketsDir, bucket), bucket)
		if err != nil {
			// Fallback: try search command
			return c.SearchPackagesInBucket("", bucket)
		}
		results = append(results, pkgs...)
	} else {
		// List packages from all buckets
		entries, err := os.ReadDir(bucketsDir)
		if err != nil {
			return c.SearchPackages("")
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			bucketName := entry.Name()
			pkgs, _ := c.listPackagesFromBucketDir(filepath.Join(bucketsDir, bucketName), bucketName)
			results = append(results, pkgs...)
		}
	}

	return results, nil
}

// getScoopRoot returns the scoop root directory
func (c *Client) getScoopRoot() string {
	// Try SCOOP env var first
	if scoopEnv := os.Getenv("SCOOP"); scoopEnv != "" {
		return scoopEnv
	}
	// Default to ~/scoop
	return filepath.Join(c.homeDir, "scoop")
}

// listPackagesFromBucketDir reads JSON manifest files from a bucket directory
func (c *Client) listPackagesFromBucketDir(bucketPath string, bucketName string) ([]SearchResult, error) {
	entries, err := os.ReadDir(bucketPath)
	if err != nil {
		return nil, err
	}

	// Get installed packages for marking
	installedPkgs, _ := c.GetInstalledPackages()
	installedMap := make(map[string]bool)
	for _, pkg := range installedPkgs {
		installedMap[pkg.Name] = true
	}

	var results []SearchResult
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		// Try to read version from the JSON file
		version := c.readVersionFromManifest(filepath.Join(bucketPath, entry.Name()))
		results = append(results, SearchResult{
			Name:      name,
			Version:   version,
			Source:    bucketName,
			Installed: installedMap[name],
		})
	}

	return results, nil
}

// readVersionFromManifest reads the version field from a scoop manifest JSON file
func (c *Client) readVersionFromManifest(filePath string) string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	// Simple extraction: look for "version": "..."
	// Use a lightweight approach to avoid importing encoding/json for each file
	content := string(data)
	idx := strings.Index(content, `"version"`)
	if idx == -1 {
		return ""
	}
	// Find the value after "version":
	rest := content[idx+9:]
	colonIdx := strings.Index(rest, ":")
	if colonIdx == -1 {
		return ""
	}
	rest = rest[colonIdx+1:]
	// Find the opening quote
	startQuote := strings.Index(rest, `"`)
	if startQuote == -1 {
		return ""
	}
	rest = rest[startQuote+1:]
	// Find the closing quote
	endQuote := strings.Index(rest, `"`)
	if endQuote == -1 {
		return ""
	}
	return rest[:endQuote]
}

func parseSearchResults(output string) ([]SearchResult, error) {
	var results []SearchResult
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := stripANSI(strings.TrimSpace(scanner.Text()))
		if line == "" || strings.HasPrefix(line, "Name") || strings.HasPrefix(line, "---") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 2 {
			result := SearchResult{
				Name:    fields[0],
				Version: fields[1],
			}
			if len(fields) >= 3 {
				result.Source = fields[2]
			}
			results = append(results, result)
		}
	}

	return results, nil
}
