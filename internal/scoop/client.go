package scoop

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// Client wraps Scoop CLI operations
type Client struct {
	scoopPath string // path to scoop executable
	homeDir   string // user home directory
	proxy     string // HTTP proxy
}

// NewClient creates a new Scoop client
func NewClient() (*Client, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot get home directory: %w", err)
	}

	client := &Client{
		homeDir: homeDir,
	}

	// Try to find scoop executable
	client.scoopPath = client.findScoopPath()

	return client, nil
}

// SetProxy sets the HTTP proxy for scoop commands
func (c *Client) SetProxy(proxy string) {
	c.proxy = proxy
}

// getEnv returns the environment variables with proxy settings
func (c *Client) getEnv() []string {
	env := os.Environ()
	if c.proxy != "" {
		// Add or override proxy env vars
		env = append(env,
			"HTTP_PROXY="+c.proxy,
			"HTTPS_PROXY="+c.proxy,
			"http_proxy="+c.proxy,
			"https_proxy="+c.proxy,
		)
	}
	return env
}

// hiddenCmd creates an exec.Cmd with hidden window (no console popup)
func (c *Client) hiddenCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	cmd.Env = c.getEnv()
	return cmd
}

// findScoopPath tries multiple methods to locate the scoop executable
func (c *Client) findScoopPath() string {
	// Method 1: Try SCOOP environment variable first
	if scoopEnv := os.Getenv("SCOOP"); scoopEnv != "" {
		path := findInShims(scoopEnv)
		if path != "" {
			return path
		}
	}

	// Method 2: Try default scoop installation path
	defaultPath := filepath.Join(c.homeDir, "scoop")
	path := findInShims(defaultPath)
	if path != "" {
		return path
	}

	// Method 3: Try common alternative paths
	altRoots := []string{
		filepath.Join("D:", "Scoop"),
		filepath.Join("D:", "scoop"),
		filepath.Join("C:", "Scoop"),
		filepath.Join("C:", "scoop"),
		filepath.Join("C:", "ProgramData", "scoop"),
		filepath.Join("E:", "Scoop"),
		filepath.Join("E:", "scoop"),
	}
	for _, root := range altRoots {
		path := findInShims(root)
		if path != "" {
			return path
		}
	}

	// Method 4: Try where.exe to find in PATH
	whereCmd := c.hiddenCmd("cmd", "/C", "where", "scoop")
	whereOutput, err := whereCmd.Output()
	if err == nil {
		lines := strings.Split(strings.TrimSpace(string(whereOutput)), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if _, err := os.Stat(line); err == nil {
				return line
			}
		}
	}

	// Method 5: Try exec.LookPath
	lp, err := exec.LookPath("scoop")
	if err == nil {
		return lp
	}

	// Fallback: return default path
	return filepath.Join(c.homeDir, "scoop", "shims", "scoop.cmd")
}

// findInShims looks for scoop executable in the shims directory of a scoop root
func findInShims(scoopRoot string) string {
	shimsDir := filepath.Join(scoopRoot, "shims")
	names := []string{"scoop.cmd", "scoop.exe", "scoop.bat", "scoop"}
	for _, name := range names {
		fullPath := filepath.Join(shimsDir, name)
		if _, err := os.Stat(fullPath); err == nil {
			return fullPath
		}
	}
	return ""
}

// CheckInstalled checks if Scoop is installed and returns its version
func (c *Client) CheckInstalled() (bool, string, error) {
	if _, err := os.Stat(c.scoopPath); os.IsNotExist(err) {
		return false, "", nil
	}

	cmd := c.hiddenCmd("cmd", "/C", c.scoopPath, "--version")
	output, err := cmd.Output()
	if err != nil {
		cmd2 := c.hiddenCmd("cmd", "/C", c.scoopPath, "help")
		_, err2 := cmd2.Output()
		if err2 != nil {
			return false, "", nil
		}
		return true, "", nil
	}

	version := strings.TrimSpace(string(output))
	return true, version, nil
}

// GetScoopPath returns the detected scoop path
func (c *Client) GetScoopPath() string {
	return c.scoopPath
}

// runCommand executes a scoop command and returns the output (with ANSI codes stripped)
func (c *Client) runCommand(args ...string) (string, error) {
	cmdArgs := append([]string{"/C", c.scoopPath}, args...)
	cmd := c.hiddenCmd("cmd", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("scoop command failed: %s: %w", stripANSI(strings.TrimSpace(string(output))), err)
	}
	return stripANSI(strings.TrimSpace(string(output))), nil
}

// runCommandStreaming executes a scoop command and streams output line by line (with ANSI stripped)
func (c *Client) runCommandStreaming(callback func(line string), args ...string) error {
	cmdArgs := append([]string{"/C", c.scoopPath}, args...)
	cmd := c.hiddenCmd("cmd", cmdArgs...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start command: %w", err)
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := stripANSI(scanner.Text())
		if callback != nil {
			callback(line)
		}
	}

	return cmd.Wait()
}
