package main

import (
	"errors"
	"fmt"
	"syscall"
	"time"
)

// signalFn sends a signal to a PID. Overridden in tests.
var signalFn = func(pid int, sig syscall.Signal) error {
	return syscall.Kill(pid, sig)
}

// sleepFn waits. Overridden in tests.
var sleepFn = time.Sleep

// KillPID sends SIGTERM, waits up to grace, and then sends SIGKILL if the
// process is still alive. Returns nil on success.
func KillPID(pid int, grace time.Duration) error {
	if pid <= 1 {
		return fmt.Errorf("refusing to kill pid %d", pid)
	}
	if err := signalFn(pid, syscall.SIGTERM); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return nil // already gone
		}
		return fmt.Errorf("SIGTERM pid %d: %w", pid, err)
	}

	// poll for up to grace
	step := 100 * time.Millisecond
	elapsed := time.Duration(0)
	for elapsed < grace {
		sleepFn(step)
		elapsed += step
		if err := signalFn(pid, syscall.Signal(0)); err != nil {
			if errors.Is(err, syscall.ESRCH) {
				return nil
			}
		}
	}

	// still alive — SIGKILL
	if err := signalFn(pid, syscall.SIGKILL); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		return fmt.Errorf("SIGKILL pid %d: %w", pid, err)
	}
	return nil
}
