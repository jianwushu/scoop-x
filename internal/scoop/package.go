package scoop

import (
	"bufio"
	"strings"
)

// PackageDetail represents detailed information about a package
type PackageDetail struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Homepage    string `json:"homepage"`
	License     string `json:"license"`
	Installed   bool   `json:"installed"`
	Updatable   bool   `json:"updatable"`
	Bucket      string `json:"bucket"`
}

// GetPackageInfo gets detailed info about a specific package
func (c *Client) GetPackageInfo(name string) (*PackageDetail, error) {
	output, err := c.runCommand("info", name)
	if err != nil {
		return nil, err
	}

	installedPkgs, _ := c.GetInstalledPackages()
	isInstalled := false
	for _, pkg := range installedPkgs {
		if pkg.Name == name {
			isInstalled = true
			break
		}
	}

	return parsePackageInfo(output, name, isInstalled)
}

func parsePackageInfo(output string, name string, isInstalled bool) (*PackageDetail, error) {
	detail := &PackageDetail{
		Name:      name,
		Installed: isInstalled,
	}

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := stripANSI(strings.TrimSpace(scanner.Text()))
		if strings.HasPrefix(line, "Version:") {
			detail.Version = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		} else if strings.HasPrefix(line, "Description:") || strings.HasPrefix(line, "Desc:") {
			detail.Description = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "Description:"), "Desc:"))
		} else if strings.HasPrefix(line, "Homepage:") || strings.HasPrefix(line, "Website:") {
			detail.Homepage = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "Homepage:"), "Website:"))
		} else if strings.HasPrefix(line, "License:") {
			detail.License = strings.TrimSpace(strings.TrimPrefix(line, "License:"))
		}
	}

	return detail, nil
}

// InstallPackage installs a package
func (c *Client) InstallPackage(name string, callback func(line string)) error {
	return c.runCommandStreaming(callback, "install", name)
}

// UninstallPackage uninstalls a package
func (c *Client) UninstallPackage(name string, callback func(line string)) error {
	return c.runCommandStreaming(callback, "uninstall", name)
}

// UpdatePackage updates a specific package
func (c *Client) UpdatePackage(name string, callback func(line string)) error {
	return c.runCommandStreaming(callback, "update", name)
}

// UpdateAll updates all installed packages
func (c *Client) UpdateAll(callback func(line string)) error {
	return c.runCommandStreaming(callback, "update", "*")
}

// GetUpdatablePackages returns packages that have updates available
func (c *Client) GetUpdatablePackages() ([]InstalledPackage, error) {
	output, err := c.runCommand("status")
	if err != nil {
		return []InstalledPackage{}, nil
	}

	var updatable []InstalledPackage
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
			updatable = append(updatable, pkg)
		}
	}

	return updatable, nil
}
