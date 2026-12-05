package archive

import (
	"os"
	"path/filepath"
	"time"

	"github.com/MoonCaves/rawclaw/internal/store"
)

// autosyncWindow is the minimum gap between background sync spawns: within it
// an ordinary invocation costs one stat, no child process. Matches the pull
// throttle — the child's throttled pull then usually runs, keeping the two
// cadences aligned.
const autosyncWindow = 5 * time.Minute

// autosyncTokenPath is <state-dir>/archive/last-autosync — the spawn-throttle
// token. Its MTIME is the record (the body stays empty), shared across
// processes; sibling stamp to the pull throttle's last-pull.
func autosyncTokenPath() string {
	return filepath.Join(store.CacheDir(), "archive", "last-autosync")
}

// AutosyncDue checks the timestamp without claiming the spawn slot. A fresh
// token keeps ordinary invocations on the single-stat path.
func AutosyncDue(now time.Time) bool {
	st, err := os.Stat(autosyncTokenPath())
	if err == nil {
		return !autosyncTokenFresh(now, st)
	} else if !os.IsNotExist(err) {
		return false
	}
	return true
}

func autosyncTokenFresh(now time.Time, st os.FileInfo) bool {
	// A far-future timestamp counts as due after a backwards clock step.
	age := now.Sub(st.ModTime())
	return age > -autosyncWindow && age < autosyncWindow
}

// AcquireAutosyncToken rechecks the timestamp and claims the spawn slot.
// The background launcher holds its process lock across this call and Start.
func AcquireAutosyncToken(now time.Time) bool {
	p := autosyncTokenPath()
	st, err := os.Stat(p)
	if err == nil {
		if autosyncTokenFresh(now, st) {
			return false
		}
		_ = os.Remove(p)
	} else if !os.IsNotExist(err) {
		return false // unreadable state dir: stay quiet rather than spawn-storm
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return false // lost the race (or unwritable): another process owns the slot
	}
	_ = f.Close()
	return true
}

// AutosyncLockPath is the worker lifetime lock beside the archive transfer lock.
// The per-store filename follows muthuishere/ctx-optimize internal/app/autosync.go.
func AutosyncLockPath() string {
	return filepath.Join(store.CacheDir(), "archive", ".autosync.lock")
}

// AutosyncLogPath is <state-dir>/archive/autosync.log — where the detached
// sync child's output lands (its receipt trail). The spawner redirects the
// child's stdout+stderr here; nothing is ever written to the invoking
// terminal.
func AutosyncLogPath() string {
	return filepath.Join(store.CacheDir(), "archive", "autosync.log")
}
