package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive/archivetest"
)

// Exercise the timer failure and recovery with a real, disposable archive.
func TestDoctorLostArchiveClone(t *testing.T) {
	f := archivetest.Setup(t, "")
	stamp := filepath.Join(filepath.Dir(f.Archive.ClonePath()), "last-push")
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
	check(false, "last successful archive push", "doctor")
}
