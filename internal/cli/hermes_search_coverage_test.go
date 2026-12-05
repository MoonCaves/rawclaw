package cli

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
)

// Lifted from blevesearch/bleve index_alias_impl_test.go L608-L646.
// Exercise one successful and one failed search source through the CLI.
func TestSearchHermesDiscoveryCoverage(t *testing.T) {
	newCfgRoot(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	healthy := filepath.Join(home, ".hermes")
	t.Setenv("HERMES_HOME", healthy)
	db := hermesCoverageDB(t, healthy)
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO sessions VALUES ('78717871-test','/project',NULL,1700000000);
INSERT INTO messages VALUES (1,'78717871-test','user','orange meadow',NULL,NULL,1700000000);`); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(home, "hermes", "state.db")
	if err := os.MkdirAll(filepath.Dir(bad), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("not a sqlite database"), 0600); err != nil {
		t.Fatal(err)
	}
	output, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "meadow", "--source", "hermes", "--reindex", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var result agentproto.SearchEnvelope
	if err = json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatal(err)
	}
	if result.Complete {
		t.Errorf("incomplete search reported complete: %s", output)
	}
	if len(result.Results) != 1 || result.Results[0].SessionID != "78717871-test" {
		t.Errorf("healthy search results: %+v", result.Results)
	}
	var skipped []string
	for _, report := range result.Scopes {
		if report.Status == agentproto.ScopeSkippedError {
			skipped = append(skipped, report.Dir)
		}
	}
	if len(skipped) != 1 || skipped[0] != bad {
		t.Errorf("skipped catalogs = %v, want [%s]", skipped, bad)
	}
}

func hermesCoverageDB(t *testing.T, root string) *sql.DB {
	t.Helper()
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, cwd TEXT, parent_session_id TEXT, started_at REAL);
CREATE TABLE messages (id INTEGER PRIMARY KEY, session_id TEXT, role TEXT, content TEXT, tool_name TEXT, tool_calls TEXT, timestamp REAL);`); err != nil {
		t.Fatal(err)
	}
	return db
}
