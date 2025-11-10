package checks

import (
	"context"
	"os/exec"
	"strings"
)

func CheckFirewall(ctx context.Context, distroID string) CISCheck {
	check := CISCheck{
		ID:       "3.1",
		Title:    "Ensure firewall is enabled and configured",
		Severity: "high",
	}

	if distroID == "ubuntu" {
		// Check UFW on Ubuntu
		cmd := exec.CommandContext(ctx, "ufw", "status", "numbered")
		output, err := cmd.Output()
		if err != nil {
			check.Status = "fail"
			check.Evidence = "UFW is not installed or not responding"
			check.RemediationSteps = "Install and enable UFW: apt-get install ufw && systemctl enable ufw"
			return check
		}

		if strings.Contains(string(output), "Status: active") {
			check.Status = "pass"
			check.Evidence = "UFW firewall is active"
		} else {
			check.Status = "fail"
			check.Evidence = "UFW firewall is not active"
			check.RemediationSteps = "Enable UFW: ufw enable"
		}
	} else if distroID == "rhel" {
		// Check firewalld on RHEL
		cmd := exec.CommandContext(ctx, "firewall-cmd", "--state")
		output, err := cmd.Output()
		if err != nil {
			check.Status = "fail"
			check.Evidence = "firewalld is not running"
			check.RemediationSteps = "Install and enable firewalld: dnf install firewalld && systemctl enable firewalld"
			return check
		}

		if strings.Contains(string(output), "running") {
			check.Status = "pass"
			check.Evidence = "firewalld is active and running"
		} else {
			check.Status = "fail"
			check.Evidence = "firewalld is not running"
			check.RemediationSteps = "Start firewalld: systemctl start firewalld && systemctl enable firewalld"
		}
	} else {
		check.Status = "not_applicable"
		check.Evidence = "Distribution not supported for firewall check"
	}

	return check
}
