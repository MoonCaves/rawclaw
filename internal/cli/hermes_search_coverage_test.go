package cli

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
)

// Lifted from MoonCaves/rawclaw internal/cli/cmd_journey_goose_test.go L14-L71,L84-L94
// and internal/source/hermes/hermes_test.go L18-L53.
// rawclaw: exercise the search envelope with valid, missing and malformed Hermes roots.
func TestSearchHermesDiscoveryCoverage(t *testing.T) {
	for _, tc := range []struct {
		name          string
		healthy, bad  bool
		hits, skipped int
	}{
		{"absent", false, false, 0, 0},
		{"empty", true, false, 0, 0},
		{"healthy", true, false, 1, 0},
		{"invalid", false, true, 0, 1},
		{"mixed", true, true, 1, 1},
		{"invalid-row", true, true, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newCfgRoot(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", home)
			t.Setenv("XDG_DATA_HOME", home)
			healthy := filepath.Join(home, ".hermes")
			t.Setenv("HERMES_HOME", healthy)
			if tc.healthy {
				db := hermesCoverageDB(t, healthy)
				defer db.Close()
				if tc.name == "invalid-row" {
					if _, err := db.Exec(`INSERT INTO sessions VALUES (NULL,'/project',NULL,0)`); err != nil {
						t.Fatal(err)
					}
				}
				if tc.hits > 0 {
					if _, err := db.Exec(`INSERT INTO sessions VALUES ('78717871-test','/project',NULL,1700000000);
INSERT INTO messages VALUES (1,'78717871-test','user','orange meadow',NULL,NULL,1700000000);`); err != nil {
						t.Fatal(err)
					}
				}
			}
			bad := filepath.Join(home, "hermes", "state.db")
			if tc.name == "invalid-row" {
				bad = filepath.Join(healthy, "state.db")
			} else if tc.bad {
				if err := os.MkdirAll(filepath.Dir(bad), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(bad, []byte("private fixture text"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			output, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "meadow", "--source", "hermes", "--reindex", "--json")
			if err != nil {
				t.Fatal(err)
			}
			var result agentproto.SearchEnvelope
			if err = json.Unmarshal([]byte(output), &result); err != nil {
				t.Fatal(err)
			}
			if result.Complete == tc.bad || len(result.Results) != tc.hits {
				t.Fatalf("unexpected coverage or hits: %+v", result)
			}
			skipped := 0
			for _, r := range result.Scopes {
				if r.Status == agentproto.ScopeSkippedError {
					skipped++
					if r.Dir != bad || r.Project != "" {
						t.Fatalf("bad diagnostic: %+v", r)
					}
				}
			}
			if skipped != tc.skipped {
				t.Fatalf("unexpected failure report: %s", output)
			}
			partial := false
			for _, w := range result.Warnings {
				if w.Code == agentproto.WarnScopeIncomplete {
					partial = true
				}
			}
			if partial != tc.bad {
				t.Fatalf("missing or unexpected warning: %+v", result.Warnings)
			}
		})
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

// Lifted from rclone/rclone fs/sync/sync_test.go L1265-L1334.
// Index two sources, introduce an error and new healthy content, then check both.
