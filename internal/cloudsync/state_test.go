package cloudsync

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestADownloadWhoseProcessIsGoneIsShownAsInterrupted(t *testing.T) {
	now := time.Now()
	running := FetchState{Stamp: "20261104-031500", At: now.Add(-10 * time.Minute).Unix(), Running: true}
	if e := running.Effective(now, true); !e.Running {
		t.Error("a download whose process holds the lock is running")
	}
	e := running.Effective(now, false)
	if e.Running || e.OK || e.Message == "" {
		t.Errorf("a download with no process must show as interrupted: %+v", e)
	}
	// a download that has only just been started has not taken the lock yet
	fresh := FetchState{At: now.Add(-2 * time.Second).Unix(), Running: true}
	if e := fresh.Effective(now, false); !e.Running {
		t.Error("a download that has just been asked for is still starting")
	}
	done := FetchState{At: now.Add(-time.Hour).Unix(), OK: true}
	if e := done.Effective(now, false); !e.OK {
		t.Error("a finished download stays as it was")
	}
}

func TestLockHeldTracksKernelLock(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.lock")
	if LockHeld(p, nil) {
		t.Fatal("no file, no lock")
	}
	l, err := TakeLock(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !LockHeld(p, nil) {
		t.Fatal("held lock not visible")
	}
	l.Release()
	if LockHeld(p, nil) {
		t.Fatal("released lock still held")
	}
	if err := os.WriteFile(p, []byte("4242\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if LockHeld(p, nil) {
		t.Fatal("stale PID file is not a kernel lock")
	}
}
