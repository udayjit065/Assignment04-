package checks

import (
	"context"
)

func CheckTimeSync(ctx context.Context, distroID string) CISCheck {
	check := CISCheck{
		ID:       "2.3",
		Title:    "Ensure time synchronization is running",
		Severity: "medium",
	}

	// Check for chrony (preferred) or ntpd
	if checkServiceRunning(ctx, "chronyd") {
		check.Status = "pass"
		check.Evidence = "Chrony time synchronization is running"
		return check
	}

	if checkServiceRunning(ctx, "ntpd") {
		check.Status = "pass"
		check.Evidence = "NTP time synchronization is running"
		return check
	}

	check.Status = "fail"
	check.Evidence = "No time synchronization service is running"
	check.RemediationSteps = "Install and enable chrony: apt-get install chrony && systemctl enable chronyd && systemctl start chronyd"

	return check
}
