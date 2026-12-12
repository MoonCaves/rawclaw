package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive"
	"github.com/MoonCaves/rawclaw/internal/archive/archivetest"
	"github.com/MoonCaves/rawclaw/internal/store"
)

// Exercise the timer failure and recovery with a real, disposable archive.
func TestDoctorLostArchiveClone(t *testing.T) {
	f := archivetest.Setup(t, "")
	stamp := archive.PushCheckPath(f.Bare)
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
	initArchive := func(remote, name string, options ...string) {
		t.Helper()
		if err := os.Remove(filepath.Join(store.CacheDir(), "archive-config.json")); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"archive", "init", remote, "--name", name}, options...)
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
		if err != nil {
			t.Fatalf("init: %v: %s", err, out)
		}
	}
	beforeTime := f.Archive.LastPush()
	// A pre-upgrade marker has no archive identity.
	if err := os.WriteFile(filepath.Join(store.CacheDir(), "archive", "last-push"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	before := status(true)
	if err := os.RemoveAll(f.Archive.ClonePath()); err != nil {
		t.Fatal(err)
	}
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "pull"); err != nil {
		t.Fatalf("rebuild clone: %v: %s", err, out)
	}
	if got := status(true); got != before || !f.Archive.LastPush().Equal(beforeTime) {
		t.Fatalf("rebuilding A changed its status: %q -> %q", before, got)
	}
	bundle := filepath.Join(t.TempDir(), "a.bundle")
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "export-bundle", bundle); err != nil {
		t.Fatalf("export A: %v: %s", err, out)
	}
	initArchive(newBareRemote(t), archivetest.LocalName)
	if got := status(false); !strings.Contains(got, "No check recorded yet") {
		t.Fatalf("B before first check: %q", got)
	}
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "push"); err != nil {
		t.Fatalf("push B: %v: %s", err, out)
	}
	status(true)
	initArchive(f.Bare, archivetest.LocalName, "--from-bundle", bundle)
	if got := status(true); got != before || !f.Archive.LastPush().Equal(beforeTime) {
		t.Fatalf("returning to A changed its status: %q -> %q", before, got)
	}
	// Renaming this machine's archive directory keeps its sender identity.
	initArchive(f.Bare, "renamed")
	if got := status(true); got != before || !f.Archive.LastPush().Equal(beforeTime) {
		t.Fatalf("renaming this machine changed its status: %q -> %q", before, got)
	}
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
