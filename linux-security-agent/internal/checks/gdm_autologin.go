package checks

import (
	"context"
	"fmt"
	"os"
	"strings"
)

func CheckGDMAutoLogin(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "1.7",
		Title:    "Ensure GDM automatic login is disabled",
		Severity: "medium",
	}

	// Check GDM3 configuration
	gdmConfigPath := "/etc/gdm3/custom.conf"
	if _, err := os.Stat(gdmConfigPath); os.IsNotExist(err) {
		// Not a desktop system with GDM
		check.Status = "not_applicable"
		check.Evidence = "GDM not found (headless system)"
		return check
	}

	if data, err := os.ReadFile(gdmConfigPath); err == nil {
		content := string(data)
		if strings.Contains(content, "AutomaticLoginEnable") &&
			strings.Contains(content, "AutomaticLoginEnable=true") {
			check.Status = "fail"
			check.Evidence = "GDM automatic login is enabled"
			check.RemediationSteps = "Disable AutomaticLogin in /etc/gdm3/custom.conf"
		} else {
			check.Status = "pass"
			check.Evidence = "GDM automatic login is disabled"
		}
	} else {
		check.Status = "fail"
		check.Evidence = fmt.Sprintf("Unable to read GDM config: %v", err)
	}

	return check
}
