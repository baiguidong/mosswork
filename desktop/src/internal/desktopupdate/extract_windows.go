package desktopupdate

import (
	"context"
	"os/exec"
	"syscall"

	"github.com/pkg/errors"
)

func extractWindowsUpdate(ctx context.Context, installer, dir string) error {
	cmd := exec.CommandContext(ctx, installer)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: syscall.EscapeArg(installer) + " /S /MOSSWORKSTAGE /D=" + dir}
	return errors.WithStack(cmd.Run())
}
