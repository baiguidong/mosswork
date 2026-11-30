//go:build darwin

package main

import (
	"os/exec"

	"github.com/pkg/errors"
)

func startSleepInhibitor() (func(), error) {
	cmd := exec.Command("caffeinate", "-dimsu")
	if err := cmd.Start(); err != nil {
		return nil, errors.Wrapf(err, "start macOS sleep inhibitor")
	}
	return func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}, nil
}
