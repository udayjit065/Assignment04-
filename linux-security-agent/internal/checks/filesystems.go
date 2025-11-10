package checks

import (
	"context"
	"fmt"
	"os"
	"strings"
)

func CheckUnusedFilesystems(ctx context.Context) CISCheck {
	check := CISCheck{
		ID:       "1.3",
		Title:    "Ensure unused filesystems are disabled",
		Severity: "medium",
	}

	unusedFSs := []string{"cramfs", "freevxfs", "jffs2", "hfs", "hfsplus", "squashfs"}
	loadedFSs := []string{}

	// Check /proc/filesystems for loaded modules
	if data, err := os.ReadFile("/proc/filesystems"); err == nil {
		content := string(data)
		for _, fs := range unusedFSs {
			if strings.Contains(content, fs) {
				loadedFSs = append(loadedFSs, fs)
			}
		}
	}

	if len(loadedFSs) == 0 {
		check.Status = "pass"
		check.Evidence = "No unused filesystems are loaded"
	} else {
		check.Status = "fail"
		check.Evidence = fmt.Sprintf("Unused filesystems loaded: %s", strings.Join(loadedFSs, ", "))
		check.RemediationSteps = "Add install lines to /etc/modprobe.d/disable-filesystems.conf"
	}

	return check
}
