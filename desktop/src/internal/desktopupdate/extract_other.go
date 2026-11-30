//go:build !windows

package desktopupdate

import (
	"context"

	"github.com/pkg/errors"
)

func extractWindowsUpdate(context.Context, string, string) error {
	return errors.New("Windows installer requires Windows")
}
