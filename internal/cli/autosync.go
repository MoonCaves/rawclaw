package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive"
)

// autosyncChildTimeoutArg is the --timeout value the detached sync child (and
// the hourly timer's push) runs under. `0` disables the wall-clock watchdog
// explicitly — no cap fits both a hung transfer and a legitimate slow
// multi-GB first push; a hang dies on STALL instead, via the git children's
// stall detection (http.lowSpeedLimit/Time + ssh keepalives in the archive
// git runner). Carried in argv so the posture is visible in the receipt log
// and to ps(1).
const autosyncChildTimeoutArg = "0"

// autosyncLogMax caps the receipt log's growth: above it the log is rotated
// (one .old generation kept) before the next child is spawned, so years of
// background syncs can't grow an unbounded file in the state dir.
const autosyncLogMax = 512 * 1024

// selfExe resolves the running rawclaw binary for self-referential wiring
// (the autosync spawn, the timer's ProgramArguments) — a seam so tests can
// point at a fake instead of the test binary.
var selfExe = os.Executable

// autosyncLogPath resolves the receipt log path (<state-dir>/archive/autosync.log) —
// a seam so tests can isolate the receipt log to a per-test temp dir.
var autosyncLogPath = archive.AutosyncLogPath

// spawnAutosync launches the detached sync child — a seam so unit tests can
// count spawn decisions without forking processes.
var spawnAutosync = spawnAutosyncChild

// maybeAutosync quietly keeps the archive current after an ordinary
// search/read/outline: results are already printed, then a DETACHED
// self-invocation (`archive autosync`: push + throttled pull) is fired so the
// caller's tool call never waits on the network. Gates, cheapest first:
// RAWCLAW_ARCHIVE_AUTOSYNC=off kills the feature; an unconfigured archive
// means zero child spawns; the spawn-throttle token limits a burst of
// invocations to one child per window. Every failure path is silent — a
// background nicety must never break or noise up a search.
func maybeAutosync() *archive.Archive {
	if strings.EqualFold(os.Getenv("RAWCLAW_ARCHIVE_AUTOSYNC"), "off") {
		return nil
	}
	a, err := archive.Load()
	if a == nil || err != nil {
		return nil
	}
	spawnAutosyncIfDue()
	return a
}

func spawnAutosyncIfDue() {
	// Use the archive pull fast path: check freshness before the lock and
	// recheck while holding it. See internal/archive/pull.go, Pull.
	if !archive.AutosyncDue(time.Now()) {
		return
	}
	lockPath := archive.AutosyncLockPath()
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o700); err != nil {
		return
	}
	guard, err := acquireAutosyncProcessLock(lockPath)
	if err != nil {
		return
	}
	// Close only this process's copy. The child retains its open file after Start.
	defer guard.Close()
	if !archive.AcquireAutosyncToken(time.Now()) {
		return
	}
	spawnAutosync(guard)
}

// spawnAutosyncChild fires the detached self-invocation: own session (setsid /
// detached console), no terminal input, stdout+stderr appended to the receipt log
// in the state dir — the child may outlive the parent, so it must never hold
// open a pipe the parent's caller is draining. Started with a bare
// exec.Command (never CommandContext: the parent exiting is the design, not a
// reason to kill the child); the child's transfers are stall-bounded by the
// archive git runner, not wall-clock-capped. Start-and-release — the parent
// never waits.
// isTestExe reports whether exe is a Go test runner binary (e.g. cli.test)
// rather than an actual deployed rawclaw executable. Detached background spawns
// must refuse to execute a test binary as a background child to prevent orphaned
// test runners from spinning in /tmp under PPID 1.
func isTestExe(exe string) bool {
	base := filepath.Base(exe)
	return strings.HasSuffix(base, ".test") || strings.HasSuffix(base, ".test.exe")
}

func spawnAutosyncChild(guard *os.File) {
	exe, err := selfExe()
	if err != nil || isTestExe(exe) {
		return
	}
	logf, err := openAutosyncLog()
	if err != nil {
		return
	}
	defer logf.Close() // parent's handle only; the child holds its own

	cmd := exec.Command(exe, "archive", "autosync", "--timeout", autosyncChildTimeoutArg)
	detach(cmd)
	if err := passAutosyncLock(cmd, guard); err != nil {
		return
	}
	cmd.Stdin = nil
	cmd.Stdout = logf
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		return
	}
	_ = cmd.Process.Release() // one-shot parent: never Wait on a detached child
}

// openAutosyncLog opens the receipt log for append, rotating an oversized log
// to a single .old generation first.
func openAutosyncLog() (*os.File, error) {
	p := autosyncLogPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, fmt.Errorf("create %s: %w", filepath.Dir(p), err)
	}
	if st, err := os.Stat(p); err == nil && st.Size() > autosyncLogMax {
		_ = os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", p, err)
	}
	return f, nil
}
