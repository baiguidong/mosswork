//go:build !darwin && !linux && !windows

package main

import "github.com/pkg/errors"

func startSleepInhibitor() (func(), error) {
	return nil, errors.Errorf("preventing system sleep is not supported on this platform")
}
