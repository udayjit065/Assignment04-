package checks

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func CheckWorldWritableFiles(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "1.2",
		Title:    "Ensure world-writable files are removed or modified",
		Severity: "medium",
	}

	cmd := exec.CommandContext(ctx,
		"find", "/", "-type", "f", "-perm", "-002",
		"!", "-type", "l", "2>/dev/null")

	output, err := cmd.CombinedOutput()
	if err != nil {
		// find might have permission errors, which is okay
	}

	files := strings.Split(strings.TrimSpace(string(output)), "\n")
	var worldWritableCount int
	for _, f := range files {
		if f != "" && !strings.Contains(f, "/proc") && !strings.Contains(f, "/sys") {
			worldWritableCount++
		}
	}

	if worldWritableCount == 0 {
		check.Status = "pass"
		check.Evidence = "No world-writable files found"
	} else {
		check.Status = "fail"
		check.Evidence = fmt.Sprintf("Found %d world-writable files", worldWritableCount)
		check.RemediationSteps = "Review and modify permissions on world-writable files"
	}

	return check
}
