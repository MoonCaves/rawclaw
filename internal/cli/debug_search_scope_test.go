package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
)

func TestDebugSearchMatchesOrdinarySelectionAcrossHermesMessages(t *testing.T) {
	newCfgRoot(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	hermesRoot := filepath.Join(home, ".hermes")
	t.Setenv("HERMES_HOME", hermesRoot)
	project, outside := t.TempDir(), t.TempDir()
	for _, root := range []string{project, outside} {
		if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	db := hermesCoverageDB(t, hermesRoot)
	defer db.Close()
	_, err := db.Exec(`INSERT INTO sessions VALUES
	('hermes-project-session',?,NULL,1700000000),
	('hermes-outside-session',?,NULL,1700000001);
	INSERT INTO messages VALUES
	(1,'hermes-project-session','user','amberstone first message',NULL,NULL,1700000000),
	(2,'hermes-project-session','assistant','amberstone second message',NULL,NULL,1700000002),
	(3,'hermes-outside-session','user','amberstone outside control',NULL,NULL,1700000003);`, project, outside)
	if err != nil {
		t.Fatal(err)
	}

	args := []string{"amberstone", "--source", "hermes", "--this-project", "--dir", project, "--reindex", "--json"}
	ordinary, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
	if err != nil {
		t.Fatalf("ordinary Hermes search: %v\n%s", err, ordinary)
	}
	var envelope agentproto.SearchEnvelope
	if err := json.Unmarshal([]byte(ordinary), &envelope); err != nil {
		t.Fatalf("decode ordinary search: %v\n%s", err, ordinary)
	}
	debugArgs := append([]string{"--debug-search"}, args...)
	debug, err := runCmd(t, NewRootCmd(BuildInfo{}), "", debugArgs...)
	if err != nil {
		t.Fatalf("debug Hermes search: %v\n%s", err, debug)
	}
	var explained []struct {
		SessionID string `json:"session_id"`
		ISO       string `json:"iso"`
		Snippet   string `json:"snippet"`
		Score     struct {
			Method string  `json:"method"`
			Value  float64 `json:"value"`
		} `json:"score"`
	}
	if err := json.Unmarshal([]byte(debug), &explained); err != nil {
		t.Fatalf("decode debug search: %v\n%s", err, debug)
	}
	if len(envelope.Results) != 1 || len(explained) != 1 {
		t.Fatalf("ordinary selected %d results; debug selected %d: ordinary=%s debug=%s", len(envelope.Results), len(explained), ordinary, debug)
	}
	want, got := envelope.Results[0], explained[0]
	if want.SessionID != "hermes-project-session" || got.SessionID != want.SessionID || got.ISO != want.ISO || got.Snippet != want.Snippet {
		t.Errorf("debug selection = %+v, ordinary selection = %+v", got, want)
	}
	if got.Score.Method != "rrf" {
		t.Errorf("expected a reciprocal rank fusion explanation: %s", debug)
	}
	// The message ranks first in both the exact and stemmed lists.
	const wantScore = 1.0/(60+1) + 1.0/(60+1)
	if got.Score.Value != wantScore {
		t.Errorf("fusion score = %v, want %v", got.Score.Value, wantScore)
	}
}
