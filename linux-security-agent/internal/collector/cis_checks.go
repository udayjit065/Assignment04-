package collector

import (
	"context"

	"github.com/udayjit065/linux-security-agent/internal/checks"
)

func RunCISChecks(ctx context.Context) ([]checks.CISCheck, error) {
	distroID := getDistributionID()

	var checksList []checks.CISCheck

	// 1. Password Complexity
	checksList = append(checksList, checks.CheckPasswordComplexity(ctx))

	// 2. SSH Root Login Disabled
	checksList = append(checksList, checks.CheckSSHRootDisabled(ctx))

	// 3. SSH Password Authentication Disabled
	checksList = append(checksList, checks.CheckSSHPasswordAuth(ctx))

	// 4. Unused Filesystems Disabled
	checksList = append(checksList, checks.CheckUnusedFilesystems(ctx))

	// 5. Firewall Configuration
	checksList = append(checksList, checks.CheckFirewall(ctx, distroID))

	// 6. Time Synchronization
	checksList = append(checksList, checks.CheckTimeSync(ctx, distroID))

	// 7. Auditd Service Running
	checksList = append(checksList, checks.CheckAuditd(ctx))

	// 8. SELinux/AppArmor Enabled
	checksList = append(checksList, checks.CheckMandatoryAccessControl(ctx, distroID))

	// 9. World-Writable Files Check
	checksList = append(checksList, checks.CheckWorldWritableFiles(ctx))

	// 10. GDM Autologin Disabled (for desktop systems)
	checksList = append(checksList, checks.CheckGDMAutoLogin(ctx))

	// 11. UMASK Configuration
	checksList = append(checksList, checks.CheckUmask(ctx))

	return checksList, nil
}
