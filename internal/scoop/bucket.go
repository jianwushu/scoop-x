package scoop

import (
	"bufio"
	"strings"
)

// Bucket represents a Scoop bucket
type Bucket struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

// ListBuckets returns all installed buckets
func (c *Client) ListBuckets() ([]Bucket, error) {
	output, err := c.runCommand("bucket", "list")
	if err != nil {
		return []Bucket{}, nil
	}

	return parseBucketList(output)
}

func parseBucketList(output string) ([]Bucket, error) {
	var buckets []Bucket
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := stripANSI(strings.TrimSpace(scanner.Text()))
		if line == "" || strings.HasPrefix(line, "Name") || strings.HasPrefix(line, "---") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 1 {
			bucket := Bucket{
				Name: fields[0],
			}
			if len(fields) >= 2 {
				bucket.Source = fields[1]
			}
			buckets = append(buckets, bucket)
		}
	}

	return buckets, nil
}

// AddBucket adds a new bucket
func (c *Client) AddBucket(name, repo string, callback func(line string)) error {
	args := []string{"bucket", "add", name}
	if repo != "" {
		args = append(args, repo)
	}
	return c.runCommandStreaming(callback, args...)
}

// RemoveBucket removes a bucket
func (c *Client) RemoveBucket(name string, callback func(line string)) error {
	return c.runCommandStreaming(callback, "bucket", "rm", name)
}
