package collector

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type SystemInfo struct {
	Hostname       string `json:"hostname"`
	OSRelease      string `json:"os_release"`
	KernelVersion  string `json:"kernel_version"`
	DistributionID string `json:"distribution_id"`
	CPUCount       int    `json:"cpu_count"`
	MemoryMB       int    `json:"memory_mb"`
	Uptime         string `json:"uptime"`
}

func GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	info := &SystemInfo{}

	// Get hostname
	hostname, _ := os.Hostname()
	info.Hostname = hostname

	// Get kernel version
	cmd := exec.CommandContext(ctx, "uname", "-r")
	if output, err := cmd.Output(); err == nil {
		info.KernelVersion = strings.TrimSpace(string(output))
	}

	// Get OS release information
	info.OSRelease = getOSRelease()

	// Get distribution ID
	info.DistributionID = getDistributionID()

	// Get CPU count
	if cpuCmd := exec.CommandContext(ctx, "nproc"); cpuCmd != nil {
		if output, err := cpuCmd.Output(); err == nil {
			count := 0
			fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &count)
			info.CPUCount = count
		}
	}

	return info, nil
}

func getOSRelease() string {
	// Try /etc/os-release (standard)
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
			}
		}
	}

	// Fallback
	return "Unknown"
}

func getDistributionID() string {
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "ID=") {
				id := strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
				if id == "rhel" || id == "centos" {
					return "rhel"
				}
				if id == "ubuntu" || id == "debian" {
					return "ubuntu"
				}
				return id
			}
		}
	}
	return "unknown"
}
