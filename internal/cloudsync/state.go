package cloudsync

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// FetchState is how the last download of a backup from the drive went; the panel shows it.
type FetchState struct {
	Stamp   string `json:"stamp"`
	At      int64  `json:"at"`
	Running bool   `json:"running"`
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

func FetchKey(siteName string) string { return "gdrive_fetch_" + siteName }

// startGrace is how long a download may be marked running before its process has taken the lock.
const startGrace = 30 * time.Second

// LockHeld reports whether a sync or a download is running now.
func LockHeld(path string, _ func(pid int) bool) bool {
	f, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		return false
	}
	defer f.Close()
	err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	return err != nil
}

// Effective is the state to show. A download marked as running whose process is gone (the server was restarted, the process was killed)
// would otherwise show "running" for ever, so it is shown as interrupted.
func (s FetchState) Effective(now time.Time, lockHeld bool) FetchState {
	if s.Running && !lockHeld && now.Sub(time.Unix(s.At, 0)) > startGrace {
		s.Running, s.OK, s.Message = false, false, "cloud-interrupted: the download stopped before it finished"
	}
	return s
}
