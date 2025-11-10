package checks

import (
	"context"
	"os/exec"
)

// checkServiceRunning checks if a systemd service is running
func checkServiceRunning(ctx context.Context, service string) bool {
	cmd := exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", service)
	return cmd.Run() == nil
}

