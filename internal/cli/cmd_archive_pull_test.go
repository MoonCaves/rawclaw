package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
	"github.com/MoonCaves/rawclaw/internal/archive/archivetest"
)

// TestArchivePullCmd_Refreshes: explicit `archive pull` refreshes the clone
// and says so — even right after a pull (explicit always bypasses the
// throttle).
func TestArchivePullCmd_Refreshes(t *testing.T) {
	archivetest.Setup(t, "") // leaves a fresh throttle stamp behind

	root := NewRootCmd(BuildInfo{})
	out, err := runCmd(t, root, "", "archive", "pull")
	if err != nil {
		t.Fatalf("archive pull: %v\n%s", err, out)
	}
	if !strings.Contains(out, "refreshed") {
		t.Errorf("explicit pull output = %q, want a refresh report (throttle bypassed)", out)
	}
}

// A pull must make a new message searchable even when ordinary search already
// has a consolidated store and would therefore skip per-project discovery.
func TestArchivePullCmd_SearchAfterForeignAppend(t *testing.T) {
	t.Run("cold", func(t *testing.T) {
		fx := archivetest.Setup(t, "")
		assertSearchAfterForeignAppend(t, fx)
	})
	t.Run("warm", func(t *testing.T) {
		fx := archivetest.Setup(t, "")
		if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", "localsess"); err != nil {
			t.Fatalf("warm local ingest: %v\n%s", err, out)
		}
		assertSearchAfterForeignAppend(t, fx)
	})
}

func assertSearchAfterForeignAppend(t *testing.T, fx *archivetest.Fixture) {
	t.Helper()
	t.Setenv("RAWCLAW_BACKGROUND_INGEST", "off")
	// Lifted from MoonCaves/rawclaw internal/archive/archivetest/archivetest.go L82-L96
	// and internal/cli/cmd_freshness_test.go L334-L345.
	clone := filepath.Join(t.TempDir(), "clone-b")
	runGit(t, "", "clone", fx.Bare, clone)
	transcript := filepath.Join(clone, archivetest.ForeignName, "claude", "-remote-proj", archivetest.ForeignSession+".jsonl")
	f, err := os.OpenFile(transcript, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	const newTurn = `{"type":"user","uuid":"9f3e1c25-1111-2222-3333-444455556666","timestamp":"2026-08-20T12:00:00Z","message":{"role":"user","content":"newarchivebeacon"}}` + "\n"
	if _, err := f.WriteString(newTurn); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	runGit(t, clone, "add", "-A")
	runGit(t, clone, "commit", "-m", "Append foreign turn")
	runGit(t, clone, "push", "origin", "HEAD")

	// Lifted from MoonCaves/rawclaw internal/cli/cmd_journey_delete_test.go L185-L202.
	// Plain search and the original read ref follow internal/agentproto/archive_test.go L15-L34.
	if out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "archive", "pull"); err != nil {
		t.Fatalf("archive pull: %v\n%s", err, out)
	}
	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "newarchivebeacon", "--json")
	if err != nil {
		t.Fatalf("search: %v\n%s", err, out)
	}
	var result agentproto.SearchEnvelope
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Results) != 1 || result.Results[0].ReadRef != archivetest.ForeignSession[:8]+":9f3e1c25" {
		t.Fatalf("search after pull: %+v", result.Results)
	}
	oldRef := archivetest.ForeignSession[:8] + ":" + archivetest.ForeignUUID[:8]
	out, err = runCmd(t, NewRootCmd(BuildInfo{}), "", "read", oldRef)
	if err != nil || !strings.Contains(out, archivetest.ForeignBeacon) {
		t.Fatalf("read %s: %v\n%s", oldRef, err, out)
	}
}

// TestArchivePullCmd_ThrottleSkips: `archive pull --throttle` right after a
// pull honors the stamp and reports the skip.
func TestArchivePullCmd_ThrottleSkips(t *testing.T) {
	archivetest.Setup(t, "") // fixture's Pull wrote a fresh stamp

	root := NewRootCmd(BuildInfo{})
	out, err := runCmd(t, root, "", "archive", "pull", "--throttle")
	if err != nil {
		t.Fatalf("archive pull --throttle: %v\n%s", err, out)
	}
	if !strings.Contains(out, "skipped") {
		t.Errorf("throttled pull output = %q, want a skip report", out)
	}
}

// TestArchivePullCmd_UnconfiguredNoOp: pull without init is a clean no-op with
// a pointer at init — the same feature-off contract as push.
func TestArchivePullCmd_UnconfiguredNoOp(t *testing.T) {
	newArchiveHome(t)

	root := NewRootCmd(BuildInfo{})
	out, err := runCmd(t, root, "", "archive", "pull")
	if err != nil {
		t.Fatalf("unconfigured pull errored: %v", err)
	}
	if !strings.Contains(out, "archive init") {
		t.Errorf("no-op output should point at init, got %q", out)
	}
}

// TestResume_ForeignSessionDegrades: --resume on a session that lives on
// another machine can't hand back a runnable local command — it degrades with
// a clear message naming the machine and the command to run THERE. The
// foreign lookup reads only the replica dbs a prior search built (a resume
// follows a search in practice), so the test runs one search first.
func TestResume_ForeignSessionDegrades(t *testing.T) {
	t.Setenv("CLAUDE_CLI_NAME", "claude")
	archivetest.Setup(t, "")

	root := NewRootCmd(BuildInfo{})
	if _, err := runCmd(t, root, "", archivetest.ForeignBeacon); err != nil {
		t.Fatalf("priming search: %v", err)
	}
	root = NewRootCmd(BuildInfo{})
	out, err := runCmd(t, root, "", "--resume", archivetest.ForeignSession[:8])
	if err != nil {
		t.Fatalf("--resume foreign: %v\n%s", err, out)
	}
	if !strings.Contains(out, archivetest.ForeignName) {
		t.Errorf("degrade message does not name the machine:\n%s", out)
	}
	if !strings.Contains(out, "'claude' '--resume' '"+archivetest.ForeignSession+"'") {
		t.Errorf("degrade message missing the remote-side resume command:\n%s", out)
	}
	if !strings.Contains(out, "another machine") {
		t.Errorf("degrade message should say the session lives on another machine:\n%s", out)
	}
}

// TestResume_ForeignUnsearchedMissesCheaply: --resume on a foreign session
// whose replica db no search has built yet falls through to the ordinary
// not-found hint — the lookup opens existing dbs read-only and must NOT
// trigger the full foreign ingest just to answer a prefix miss.
func TestResume_ForeignUnsearchedMissesCheaply(t *testing.T) {
	archivetest.Setup(t, "")

	root := NewRootCmd(BuildInfo{})
	out, err := runCmd(t, root, "", "--resume", archivetest.ForeignSession[:8])
	if err != nil {
		t.Fatalf("--resume foreign (unsearched): %v\n%s", err, out)
	}
	if !strings.Contains(out, "No session id starts with") {
		t.Errorf("want the ordinary not-found hint before any search, got:\n%s", out)
	}
}

// TestResume_LocalStillWins: a local session resolves exactly as before — the
// foreign fallback only fires when nothing local matches.
func TestResume_LocalStillWins(t *testing.T) {
	t.Setenv("CLAUDE_CLI_NAME", "claude")
	archivetest.Setup(t, "")

	root := NewRootCmd(BuildInfo{})
	out, err := runCmd(t, root, "", "--resume", "localses")
	if err != nil {
		t.Fatalf("--resume local: %v\n%s", err, out)
	}
	if !strings.Contains(out, "'claude' '--resume' 'localsess'") {
		t.Errorf("local resume broken:\n%s", out)
	}
	if strings.Contains(out, "another machine") {
		t.Errorf("local resume wrongly degraded:\n%s", out)
	}
}
