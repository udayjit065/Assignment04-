package checks

import (
	"bufio"
	"context"
	"os"
	"strings"
)

func CheckSSHRootDisabled(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "5.2.7",
		Title:    "Ensure SSH root login is disabled",
		Severity: "high",
	}

	if !checkSSHConfig("PermitRootLogin", "no") {
		check.Status = "fail"
		check.Evidence = "PermitRootLogin is not set to 'no'"
		check.RemediationSteps = "Edit /etc/ssh/sshd_config and set: PermitRootLogin no"
	} else {
		check.Status = "pass"
		check.Evidence = "SSH root login is disabled"
	}

	return check
}

func CheckSSHPasswordAuth(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "5.2.9",
		Title:    "Ensure SSH access via empty passwords is disabled",
		Severity: "high",
	}

	if !checkSSHConfig("PasswordAuthentication", "no") {
		check.Status = "fail"
		check.Evidence = "PasswordAuthentication is not disabled"
		check.RemediationSteps = "Edit /etc/ssh/sshd_config and set: PasswordAuthentication no"
	} else {
		check.Status = "pass"
		check.Evidence = "SSH password authentication is disabled"
	}

	return check
}

func checkSSHConfig(key, expectedValue string) bool {
	// Check /etc/ssh/sshd_config and /etc/ssh/sshd_config.d/
	files := []string{"/etc/ssh/sshd_config"}

	// Also check drop-in configs
	if dir, err := os.ReadDir("/etc/ssh/sshd_config.d"); err == nil {
		for _, entry := range dir {
			if strings.HasSuffix(entry.Name(), ".conf") {
				files = append(files, "/etc/ssh/sshd_config.d/"+entry.Name())
			}
		}
	}

	for _, file := range files {
		if data, err := os.ReadFile(file); err == nil {
			scanner := bufio.NewScanner(strings.NewReader(string(data)))
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if strings.HasPrefix(line, "#") || line == "" {
					continue
				}
				parts := strings.Fields(line)
				if len(parts) >= 2 && parts[0] == key {
					if strings.EqualFold(parts[1], expectedValue) {
						return true
					}
				}
			}
		}
	}

	return false
}
