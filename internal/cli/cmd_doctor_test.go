package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive/archivetest"
	"github.com/MoonCaves/rawclaw/internal/store"
)

// Exercise the timer failure and recovery with a real, disposable archive.
func TestDoctorLostArchiveClone(t *testing.T) {
	f := archivetest.Setup(t, "")
	stamp := onlyPushCheckStamp(t)
	old := time.Now().Add(-timerPushWindow - time.Second)
	if err := os.Chtimes(stamp, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(f.Archive.ClonePath()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(f.Bare, f.Bare+".offline"); err != nil {
		t.Fatal(err)
	}
	check := func(wantErr bool, want string, args ...string) {
		t.Helper()
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
		if (err != nil) != wantErr || !strings.Contains(out, want) {
			t.Fatalf("%v: err=%v, output=%q; want error=%t and %q", args, err, out, wantErr, want)
		}
	}
	check(true, "overdue", "doctor")
	check(true, "overdue", "archive", "push")
	check(true, "overdue", "archive", "autosync")
	if err := os.Rename(f.Bare+".offline", f.Bare); err != nil {
		t.Fatal(err)
	}
	check(false, "overdue", "archive", "autosync")
	check(false, "Last completed local push check", "doctor")
}

func TestDoctorSelectedArchive(t *testing.T) {
	f := archivetest.Setup(t, "")
	status := func(healthy bool) string {
		t.Helper()
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "doctor")
		if (err == nil) != healthy {
			t.Fatalf("doctor = %q, %v; want healthy=%v", out, err, healthy)
		}
		return out
	}
	initArchive := func(remote string, options ...string) {
		t.Helper()
		if err := os.Remove(filepath.Join(store.CacheDir(), "archive-config.json")); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"archive", "init", remote, "--name", archivetest.LocalName}, options...)
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
		if err != nil {
			t.Fatalf("init: %v: %s", err, out)
		}
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(onlyPushCheckStamp(t), old, old); err != nil {
		t.Fatal(err)
	}
	// A pre-upgrade marker has no archive identity.
	if err := os.WriteFile(filepath.Join(store.CacheDir(), "archive", "last-push"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	before := status(true)
	if err := os.RemoveAll(f.Archive.ClonePath()); err != nil {
		t.Fatal(err)
	}
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "pull"); err != nil {
		t.Fatalf("rebuild clone: %v: %s", err, out)
	}
	if got := status(true); got != before {
		t.Fatalf("rebuilding A changed its status: %q -> %q", before, got)
	}
	bundle := filepath.Join(t.TempDir(), "a.bundle")
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "export-bundle", bundle); err != nil {
		t.Fatalf("export A: %v: %s", err, out)
	}
	initArchive(newBareRemote(t))
	if got := status(false); !strings.Contains(got, "No check recorded yet") {
		t.Fatalf("B before first check: %q", got)
	}
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "push"); err != nil || !strings.Contains(out, "No check recorded yet") {
		t.Fatalf("push B: %v: %s", err, out)
	}
	status(true)
	initArchive(f.Bare, "--from-bundle", bundle)
	if got := status(true); got != before {
		t.Fatalf("returning to A changed its status: %q -> %q", before, got)
	}
}

func onlyPushCheckStamp(t *testing.T) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(store.CacheDir(), "archive", "push-checks", "*"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("expected one sender check: %v, %v", matches, err)
	}
	return matches[0]
}

func TestDoctorAfterOfflineIdlePush(t *testing.T) {
	f := archivetest.Setup(t, "")
	if err := os.Rename(f.Bare, f.Bare+".offline"); err != nil {
		t.Fatal(err)
	}
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "push"); err != nil {
		t.Fatalf("idle push: %v: %s", err, out)
	}
	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "doctor")
	if err != nil || !strings.HasPrefix(out, "Last completed local push check: ") {
		t.Fatalf("doctor after offline check: %v: %s", err, out)
	}
}
