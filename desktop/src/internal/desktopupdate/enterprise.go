// Enterprise ZIPs contain the same native installer used for first installation.
// The updater verifies the ZIP before this step, then swaps just the application.
package desktopupdate

import (
	"context"
	stderrors "errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/pkg/errors"
)

func prepareEnterpriseUpdate(ctx context.Context, staged string) error {
	work, err := os.MkdirTemp(filepath.Dir(staged), ".enterprise-*")
	if err != nil {
		return errors.WithStack(err)
	}
	defer os.RemoveAll(work)
	var app string
	switch runtime.GOOS {
	case "windows":
		installer := filepath.Join(staged, "payload", "mosswork.exe")
		// NSIS requires /D= to be last and unquoted, even for paths containing spaces.
		if err = extractWindowsUpdate(ctx, installer, work); err != nil {
			return errors.WithStack(err)
		}
		app = filepath.Join(work, "mosswork.exe")
	case "darwin":
		mount := filepath.Join(work, "volume")
		if err = runUpdateCommand(ctx, "/usr/bin/hdiutil", "attach", "-readonly", "-nobrowse", "-mountpoint", mount, filepath.Join(staged, "payload", "mosswork.dmg")); err != nil {
			return errors.WithStack(err)
		}
		app = filepath.Join(work, "mosswork.app")
		copyErr := runUpdateCommand(ctx, "/usr/bin/ditto", filepath.Join(mount, "mosswork.app"), app)
		if err = runUpdateCommand(context.Background(), "/usr/bin/hdiutil", "detach", mount); err != nil {
			return errors.WithStack(err)
		}
		if copyErr != nil {
			return errors.WithStack(copyErr)
		}
	default:
		return errors.New("unsupported enterprise update platform")
	}
	if _, err = os.Stat(app); err != nil {
		return errors.WithStack(err)
	}
	// Keep the verified package available for another attempt until the swap is staged.
	backup := filepath.Join(work, "package")
	if err = os.Rename(staged, backup); err != nil {
		return errors.WithStack(err)
	}
	if err = os.Rename(app, staged); err != nil {
		if restore := os.Rename(backup, staged); restore != nil {
			return errors.WithStack(stderrors.Join(err, restore))
		}
		return errors.WithStack(err)
	}
	return nil
}

func runUpdateCommand(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return errors.WithStack(fmt.Errorf("%s: %w: %s", filepath.Base(name), err, out))
	}
	return nil
}
