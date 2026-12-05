package cli

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
	"github.com/MoonCaves/rawclaw/internal/store"
)

// Based on the two-root Hermes regression in kenn-io/agentsview.
// Index two sources, introduce an error and new healthy content, then check both.
func TestSearchHermesPartialDiscoveryPreservesIndexedSession(t *testing.T) {
	newCfgRoot(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	healthy := filepath.Join(home, ".hermes")
	t.Setenv("HERMES_HOME", healthy)
	broken := filepath.Join(home, "hermes")
	for root, id := range map[string]string{healthy: "78717871-a1", broken: "88888888-b2"} {
		db := hermesCoverageDB(t, root)
		_, err := db.Exec("INSERT INTO sessions VALUES (?, ?, NULL, 1)", id, project)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec("INSERT INTO messages VALUES (1, ?, 'user', 'orange meadow', NULL, NULL, 1)", id)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	search := func(term string, flags ...string) agentproto.SearchEnvelope {
		t.Helper()
		args := append([]string{"search", term, "--source", "hermes", "--json"}, flags...)
		output, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
		if err != nil {
			t.Fatal(err)
		}
		var result agentproto.SearchEnvelope
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	initial := search("meadow", "--reindex")
	if len(initial.Results) != 2 {
		t.Fatalf("expected two initial hits: %+v", initial)
	}
	if err := os.WriteFile(filepath.Join(broken, "state.db"), []byte("fictional invalid database"), 0600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(healthy, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO messages VALUES (2,'78717871-a1','user','new tulip',NULL,NULL,2)")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	explicit := search("tulip", "--dir", project)
	if len(explicit.Results) != 1 || explicit.Results[0].SessionID != "78717871-a1" {
		t.Fatalf("explicit project refresh lost the healthy update: %+v", explicit)
	}
	fresh := search("tulip", "--reindex")
	if len(fresh.Results) != 1 || fresh.Results[0].SessionID != "78717871-a1" {
		t.Fatalf("healthy update missing: %+v", fresh)
	}
	caches, err := filepath.Glob(filepath.Join(store.CacheDir(), "hermes-*.db"))
	if err != nil || len(caches) != 1 {
		t.Fatalf("expected one project cache, got %v (%v)", caches, err)
	}
	con, err := store.ConnectRO(caches[0])
	if err != nil {
		t.Fatal(err)
	}
	defer con.Close()
	for _, hit := range initial.Results {
		var onlyCopy sql.NullFloat64
		if err := con.QueryRow("SELECT only_copy_since FROM sessions WHERE id=?", hit.SessionID).Scan(&onlyCopy); err != nil || onlyCopy.Valid {
			t.Fatalf("unexpected retention state for %s: %v (%v)", hit.SessionID, onlyCopy, err)
		}
		output, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "read", hit.ReadRef, "--json")
		if err != nil || !strings.Contains(output, "orange meadow") {
			t.Fatalf("retained read failed for %s: %v", hit.SessionID, err)
		}
	}
	if hits := search("meadow").Results; len(hits) != 2 {
		t.Fatalf("ordinary search lost a previously indexed session: %+v", hits)
	}
}
