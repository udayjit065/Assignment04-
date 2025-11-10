package checks

import (
	"context"
	"os/exec"
	"strings"
)

func CheckMandatoryAccessControl(ctx context.Context, distroID string) CISCheck {
	check := CISCheck{
		ID:       "1.6",
		Title:    "Ensure SELinux or AppArmor is enabled",
		Severity: "high",
	}

	// Check SELinux first (primarily RHEL)
	if checkSELinuxEnabled(ctx) {
		check.Status = "pass"
		check.Evidence = "SELinux is enabled"
		return check
	}

	// Check AppArmor (primarily Ubuntu/Debian)
	if checkAppArmorEnabled(ctx) {
		check.Status = "pass"
		check.Evidence = "AppArmor is enabled"
		return check
	}

	check.Status = "fail"
	check.Evidence = "Neither SELinux nor AppArmor is enabled"
	check.RemediationSteps = "For Ubuntu: Install AppArmor (apt-get install apparmor). For RHEL: Install SELinux (dnf install selinux-policy)"

	return check
}

func checkSELinuxEnabled(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, "getenforce")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	status := strings.TrimSpace(string(output))
	return status == "Enforcing" || status == "Permissive"
}

func checkAppArmorEnabled(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, "aa-status", "--enabled")
	return cmd.Run() == nil
}
