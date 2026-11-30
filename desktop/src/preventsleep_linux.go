//go:build linux

package main

import (
	"os"

	"github.com/godbus/dbus/v5"
	"github.com/pkg/errors"
)

func startSleepInhibitor() (func(), error) {
	conn, err := dbus.SystemBus()
	if err != nil {
		return nil, errors.Wrapf(err, "connect to system D-Bus")
	}
	call := conn.Object("org.freedesktop.login1", "/org/freedesktop/login1").Call(
		"org.freedesktop.login1.Manager.Inhibit",
		0,
		"idle:sleep",
		"mosswork",
		"mosswork desktop is running",
		"block",
	)
	if call.Err != nil {
		_ = conn.Close()
		return nil, errors.Wrapf(call.Err, "inhibit sleep through logind")
	}
	if len(call.Body) != 1 {
		_ = conn.Close()
		return nil, errors.Errorf("inhibit sleep through logind: missing file descriptor")
	}
	fd, ok := call.Body[0].(dbus.UnixFD)
	if !ok {
		_ = conn.Close()
		return nil, errors.Errorf("inhibit sleep through logind: invalid file descriptor")
	}
	file := os.NewFile(uintptr(fd), "mosswork-sleep-inhibitor")
	if file == nil {
		_ = conn.Close()
		return nil, errors.Errorf("inhibit sleep through logind: open file descriptor")
	}
	return func() {
		_ = file.Close()
		_ = conn.Close()
	}, nil
}
