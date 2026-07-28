package scoop

import (
	"bufio"
	"strings"
)

// InstalledPackage represents an installed package
type InstalledPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Source  string `json:"source"`
}

// GetInstalledPackages returns a list of installed packages
func (c *Client) GetInstalledPackages() ([]InstalledPackage, error) {
	output, err := c.runCommand("list")
	if err != nil {
		return []InstalledPackage{}, nil
	}

	return parseInstalledList(output)
}

func parseInstalledList(output string) ([]InstalledPackage, error) {
	var packages []InstalledPackage
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := stripANSI(strings.TrimSpace(scanner.Text()))
		if line == "" || strings.HasPrefix(line, "Name") || strings.HasPrefix(line, "---") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 2 {
			pkg := InstalledPackage{
				Name:    fields[0],
				Version: fields[1],
			}
			if len(fields) >= 3 {
				pkg.Source = fields[2]
			}
			packages = append(packages, pkg)
		}
	}

	return packages, nil
}
