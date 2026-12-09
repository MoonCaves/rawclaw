package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive"
	"github.com/MoonCaves/rawclaw/internal/archive/archivetest"
)

// countSpawns swaps the spawn seam for a counter so gate tests observe spawn
// DECISIONS without forking processes.
func countSpawns(t *testing.T) *int {
	t.Helper()
	calls := 0
	old := spawnAutosync
	spawnAutosync = func(*os.File) { calls++ }
	t.Cleanup(func() { spawnAutosync = old })
	return &calls
}

func TestIsTestExe(t *testing.T) {
	t.Parallel()

	for path, want := range map[string]bool{
		"/usr/local/bin/rawclaw":         false,
		"/tmp/go-build123/b001/cli.test": true,
		"/var/folders/xx/T/cli.test":     true,
		"cli.test.exe":                   true,
		"rawclaw":                        false,
		"/opt/homebrew/bin/rawclaw":      false,
	} {
		if got := isTestExe(path); got != want {
			t.Errorf("isTestExe(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestMaybeAutosync_KillSwitchMeansZeroSpawns: RAWCLAW_ARCHIVE_AUTOSYNC=off
// spawns nothing, even with a configured archive and a free throttle slot.
func TestMaybeAutosync_KillSwitchMeansZeroSpawns(t *testing.T) {
	archivetest.Setup(t, "") // fixture leaves the kill switch ON ("off")
	calls := countSpawns(t)

	maybeAutosync()
	if *calls != 0 {
		t.Errorf("spawns under kill switch = %d, want 0", *calls)
	}
}

// TestMaybeAutosync_UnconfiguredMeansZeroSpawns: no archive configured → the
// trigger is a no-op, no child, no token.
func TestMaybeAutosync_UnconfiguredMeansZeroSpawns(t *testing.T) {
	newArchiveHome(t)
	t.Setenv("RAWCLAW_ARCHIVE_AUTOSYNC", "")
	calls := countSpawns(t)

	maybeAutosync()
	if *calls != 0 {
		t.Errorf("spawns with no archive = %d, want 0", *calls)
	}
}

// TestMaybeAutosync_ThrottleOneSpawnPerWindow: two triggers in a minute → one
// spawn; the token claimed at spawn time holds until the window elapses.
func TestMaybeAutosync_ThrottleOneSpawnPerWindow(t *testing.T) {
	archivetest.Setup(t, "")
	t.Setenv("RAWCLAW_ARCHIVE_AUTOSYNC", "")
	calls := countSpawns(t)

	maybeAutosync()
	maybeAutosync()
	if *calls != 1 {
		t.Errorf("spawns for two triggers in one window = %d, want 1", *calls)
	}
}

// TestSearch_TriggersAutosyncOnce: the real trigger point — two plain searches
// through the actual command tree spawn exactly one background sync ("two
// searches in a minute → one sync"), and the results are already printed when
// it fires.
func TestSearch_TriggersAutosyncOnce(t *testing.T) {
	archivetest.Setup(t, "")
	t.Setenv("RAWCLAW_ARCHIVE_AUTOSYNC", "")
	calls := countSpawns(t)

	for i := 0; i < 2; i++ {
		root := NewRootCmd(BuildInfo{})
		out, err := runCmd(t, root, "", archivetest.LocalBeacon)
		if err != nil {
			t.Fatalf("search %d: %v\n%s", i, err, out)
		}
	}
	if *calls != 1 {
		t.Errorf("spawns after two searches = %d, want 1", *calls)
	}
}

// TestFailedVerb_NeverSpawns: an erroring verb (bad read ref) syncs nothing —
// the trigger fires only after a successful, fully-printed result.
func TestFailedVerb_NeverSpawns(t *testing.T) {
	archivetest.Setup(t, "")
	t.Setenv("RAWCLAW_ARCHIVE_AUTOSYNC", "")
	calls := countSpawns(t)

	root := NewRootCmd(BuildInfo{})
	if _, err := runCmd(t, root, "", "read", "not-a-ref"); err == nil {
		t.Fatal("bogus read ref succeeded; test premise broken")
	}
	if *calls != 0 {
		t.Errorf("spawns after failed verb = %d, want 0", *calls)
	}
}

// TestSpawnAutosyncChild_DetachedChildRunsWithLog: the REAL spawn path, with a
// fake self-binary: the detached child runs `archive autosync --timeout 0`
// (wall-clock watchdog off; transfers are stall-bounded by the git runner)
// and its output lands in the state-dir receipt log — while the spawner
// returns immediately.
func TestSpawnAutosyncChild_DetachedChildRunsWithLog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh-script fake child")
	}
	dir := t.TempDir()
	logPath := filepath.Join(dir, "autosync.log")
	oldLog := autosyncLogPath
	autosyncLogPath = func() string { return logPath }
	t.Cleanup(func() { autosyncLogPath = oldLog })

	script := filepath.Join(dir, "fake-rawclaw")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"child-argv $*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldExe := selfExe
	selfExe = func() (string, error) { return script, nil }
	t.Cleanup(func() { selfExe = oldExe })

	guard, err := acquireAutosyncProcessLock(filepath.Join(dir, "autosync.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Close()
	spawnAutosyncChild(guard)

	deadline := time.Now().Add(5 * time.Second)
	want := "child-argv archive autosync --timeout " + autosyncChildTimeoutArg
	for {
		b, _ := os.ReadFile(logPath)
		if strings.Contains(string(b), want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("receipt log never showed %q; log:\n%s", want, b)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestOpenAutosyncLog_RotatesOversized: an oversized receipt log is rotated to
// one .old generation before the next spawn appends.
func TestOpenAutosyncLog_RotatesOversized(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "autosync.log")
	oldLog := autosyncLogPath
	autosyncLogPath = func() string { return p }
	t.Cleanup(func() { autosyncLogPath = oldLog })

	big := strings.Repeat("x", autosyncLogMax+1)
	if err := os.WriteFile(p, []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}

	f, err := openAutosyncLog()
	if err != nil {
		t.Fatalf("openAutosyncLog: %v", err)
	}
	defer f.Close()

	st, err := os.Stat(p)
	if err != nil {
		t.Fatalf("fresh log missing after rotation: %v", err)
	}
	if st.Size() != 0 {
		t.Errorf("fresh log size = %d, want empty", st.Size())
	}
	old, err := os.Stat(p + ".old")
	if err != nil {
		t.Fatalf("rotated .old generation missing: %v", err)
	}
	if old.Size() <= int64(autosyncLogMax) {
		t.Errorf(".old size = %d, want the oversized original", old.Size())
	}
}

// TestAutosyncInheritedHandleOwnsLockUntilChildExit exercises the same detach
// and lock transfer used by the real background worker on both OSes.
// A grandchild reading a separate pipe stays alive across the worker's exit.
func TestAutosyncInheritedHandleOwnsLockUntilChildExit(t *testing.T) {
	const role = "RAWCLAW_TEST_AUTOSYNC_LOCK_ROLE"
	helper := func(kind string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAutosyncInheritedHandleOwnsLockUntilChildExit$")
		cmd.Env = append(os.Environ(), role+"="+kind)
		return cmd
	}
	switch os.Getenv(role) {
	case "worker":
		limitAutosyncLockToChild()
		grandchild := helper("grandchild")
		grandchild.Stdin = os.Stdin
		grandchild.Stdout = os.Stdout
		if err := grandchild.Run(); err != nil {
			t.Fatal(err)
		}
		return
	case "grandchild":
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin) // EOF when the test ends
		return
	}

	path := filepath.Join(t.TempDir(), "autosync.lock")
	guard, err := acquireAutosyncProcessLock(path)
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Close()
	child := helper("worker")
	detach(child)
	if err := passAutosyncLock(child, guard); err != nil {
		t.Fatal(err)
	}
	// Keep the writer independent of child.Wait, which closes Cmd.StdinPipe.
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	child.Stdin = reader
	report, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	child.Stderr = os.Stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = child.Process.Kill()
		_ = child.Wait()
	})
	if err := guard.Close(); err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	var ready string
	if _, err := fmt.Fscan(report, &ready); err != nil || ready != "ready" {
		t.Fatalf("grandchild readiness = %q, err = %v", ready, err)
	}
	if second, err := acquireAutosyncProcessLock(path); err == nil {
		_ = second.Close()
		t.Fatal("competing process could open the lock during autosync")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	next, err := acquireAutosyncProcessLock(path)
	if err != nil {
		t.Fatalf("autosync worker exited, but the lock remains held: %v", err)
	}
	_ = next.Close()
	// Go's TestContextCancel checks a live pipe reader by writing to its stdin.
	// Only the grandchild still has a reader after killing and waiting for the worker.
	if _, err := io.WriteString(writer, "echo"); err != nil {
		t.Fatal(err)
	}
}

func TestSearchOverdueSenderAdvice(t *testing.T) {
	f := archivetest.Setup(t, "")
	countSpawns(t)
	stamp := archive.PushCheckPath(f.Bare, archivetest.LocalName)
	now := time.Now()
	for _, tc := range []struct {
		name, archive, autosync string
		age                     time.Duration
		want                    bool
	}{
		{"overdue", "", "", 48 * time.Hour, true},
		{"fresh", "", "", 0, false},
		{"archive off", "off", "", 48 * time.Hour, false},
		{"autosync off", "", "off", 48 * time.Hour, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RAWCLAW_ARCHIVE", tc.archive)
			t.Setenv("RAWCLAW_ARCHIVE_AUTOSYNC", tc.autosync)
			if err := os.Chtimes(stamp, now.Add(-tc.age), now.Add(-tc.age)); err != nil {
				t.Fatal(err)
			}
			root := NewRootCmd(BuildInfo{})
			var stdout, stderr bytes.Buffer
			root.SetOut(&stdout)
			root.SetErr(&stderr)
			root.SetArgs([]string{"search", archivetest.LocalBeacon, "--json"})
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if !json.Valid(stdout.Bytes()) || !strings.Contains(stdout.String(), archivetest.LocalBeacon) {
				t.Fatalf("search result: %s", &stdout)
			}
			if got := strings.Contains(stderr.String(), "rawclaw archive status"); got != tc.want {
				t.Errorf("advice = %q, want warning %t", &stderr, tc.want)
			}
		})
	}
}
