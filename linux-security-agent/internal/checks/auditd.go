package checks

import (
	"context"
)

func CheckAuditd(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "4.1",
		Title:    "Ensure auditd service is running",
		Severity: "high",
	}

	if checkServiceRunning(ctx, "auditd") {
		check.Status = "pass"
		check.Evidence = "Auditd daemon is running"
	} else {
		check.Status = "fail"
		check.Evidence = "Auditd daemon is not running"
		check.RemediationSteps = "Install and enable auditd: apt-get install auditd && systemctl enable auditd && systemctl start auditd"
	}

	return check
}
