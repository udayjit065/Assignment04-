package checks

import (
	"context"
	"fmt"
	"os"
	"strings"
)

func CheckPasswordComplexity(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "1.1",
		Title:    "Ensure password complexity requirements are configured",
		Severity: "high",
	}

	// Check /etc/security/pwquality.conf
	data, err := os.ReadFile("/etc/security/pwquality.conf")
	if err != nil {
		check.Status = "fail"
		check.Evidence = "pwquality.conf not found or not readable"
		return check
	}

	content := string(data)
	hasMinlen := strings.Contains(content, "minlen")
	hasUpper := strings.Contains(content, "ucredit")
	hasLower := strings.Contains(content, "lcredit")
	hasDigit := strings.Contains(content, "dcredit")
	hasSpecial := strings.Contains(content, "ocredit")

	if hasMinlen && hasUpper && hasLower && hasDigit && hasSpecial {
		check.Status = "pass"
		check.Evidence = "Password complexity requirements are properly configured"
	} else {
		check.Status = "fail"
		check.Evidence = fmt.Sprintf(
			"Missing requirements - minlen: %v, upper: %v, lower: %v, digit: %v, special: %v",
			hasMinlen, hasUpper, hasLower, hasDigit, hasSpecial)
	}

	return check
}
