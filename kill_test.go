package main

import (
	"syscall"
	"testing"
	"time"
)

func withStubs(t *testing.T, signal func(int, syscall.Signal) error) {
	t.Helper()
	origSig, origSleep := signalFn, sleepFn
	signalFn = signal
	sleepFn = func(time.Duration) {}
	t.Cleanup(func() {
		signalFn = origSig
		sleepFn = origSleep
	})
}

func TestKillPID_SIGTERMSucceeds(t *testing.T) {
	calls := []syscall.Signal{}
	withStubs(t, func(pid int, sig syscall.Signal) error {
		calls = append(calls, sig)
		if sig == syscall.Signal(0) {
			return syscall.ESRCH // process is gone after SIGTERM
		}
		return nil
	})
	if err := KillPID(1234, 2*time.Second); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(calls) < 2 || calls[0] != syscall.SIGTERM {
		t.Fatalf("expected SIGTERM first, got %v", calls)
	}
	for _, s := range calls {
		if s == syscall.SIGKILL {
			t.Fatalf("should not have sent SIGKILL, got %v", calls)
		}
	}
}

func TestKillPID_FallbackToSIGKILL(t *testing.T) {
	sawKill := false
	withStubs(t, func(pid int, sig syscall.Signal) error {
		if sig == syscall.SIGKILL {
			sawKill = true
		}
		return nil // process never dies
	})
	if err := KillPID(1234, 500*time.Millisecond); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !sawKill {
		t.Fatalf("expected SIGKILL fallback")
	}
}

func TestKillPID_RefusesPID1(t *testing.T) {
	withStubs(t, func(int, syscall.Signal) error { return nil })
	if err := KillPID(1, time.Second); err == nil {
		t.Fatal("expected error for pid 1")
	}
}

func TestKillPID_ProcessGoneOnSIGTERM(t *testing.T) {
	withStubs(t, func(pid int, sig syscall.Signal) error {
		return syscall.ESRCH
	})
	if err := KillPID(1234, time.Second); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}
