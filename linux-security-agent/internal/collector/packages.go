package collector

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Package struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Status  string `json:"status"`
}

func GetInstalledPackages(ctx context.Context) ([]Package, error) {
	distroID := getDistributionID()

	if distroID == "ubuntu" || strings.Contains(distroID, "debian") {
		return getDebianPackages(ctx)
	}

	if distroID == "rhel" {
		return getRPMPackages(ctx)
	}

	// Alpine Linux
	return getApkPackages(ctx)
}

func getDebianPackages(ctx context.Context) ([]Package, error) {
	// Use dpkg-query for minimal dependencies
	cmd := exec.CommandContext(ctx,
		"dpkg-query",
		"-W",
		"-f=${Package}\t${Version}\t${Status}\n")

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("dpkg-query failed: %w", err)
	}

	var packages []Package
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "\t")
		if len(parts) >= 3 && strings.Contains(parts[2], "installed") {
			packages = append(packages, Package{
				Name:    parts[0],
				Version: parts[1],
				Status:  "installed",
			})
		}
	}

	return packages, nil
}

func getRPMPackages(ctx context.Context) ([]Package, error) {
	// Use rpm for RHEL/CentOS
	cmd := exec.CommandContext(ctx,
		"rpm",
		"-qa",
		"--queryformat=[%{NAME}\t%{VERSION}-%{RELEASE}\n]")

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("rpm query failed: %w", err)
	}

	var packages []Package
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "\t")
		if len(parts) >= 2 {
			packages = append(packages, Package{
				Name:    parts[0],
				Version: parts[1],
				Status:  "installed",
			})
		}
	}

	return packages, nil
}

func getApkPackages(ctx context.Context) ([]Package, error) {
	// Use apk for Alpine Linux
	cmd := exec.CommandContext(ctx, "apk", "info")

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("apk failed: %w", err)
	}

	var packages []Package
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			packages = append(packages, Package{
				Name:    line,
				Version: "",
				Status:  "installed",
			})
		}
	}

	return packages, nil
}
