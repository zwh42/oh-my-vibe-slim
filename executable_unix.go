//go:build linux || darwin

package main

import (
	"fmt"
	"syscall"
)

// X_OK also checks a noexec mount. Do not start the helper just to test it.
func checkExecutable(path string) error {
	const execute = 1
	if err := syscall.Access(path, execute); err != nil {
		return fmt.Errorf("OMV context helper cannot execute (%w). Rerun install to restore permissions. On a noexec mount use an executable VIBE_HOME with --user or install --mode static", err)
	}
	return nil
}
