package checks

import (
	"context"
	"os"
	"strings"
)

func CheckUmask(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "1.8",
		Title:    "Ensure default user umask is restrictive",
		Severity: "medium",
	}

	// Check /etc/login.defs for UMASK setting
	if data, err := os.ReadFile("/etc/login.defs"); err == nil {
		content := string(data)
		for _, line := range strings.Split(content, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "UMASK") {
				if strings.Contains(line, "0077") || strings.Contains(line, "077") {
					check.Status = "pass"
					check.Evidence = "UMASK is set to restrictive value (0077)"
					return check
				}
			}
		}
	}

	check.Status = "fail"
	check.Evidence = "UMASK is not set to a restrictive value"
	check.RemediationSteps = "Set UMASK 0077 in /etc/login.defs"

	return check
}
