package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
	"github.com/MoonCaves/rawclaw/internal/retrieve"
)

func TestVectorOnlySearchReturnsReadableScopedMessage(t *testing.T) {
	root := newCfgRoot(t)
	countVectorTopupSpawns(t)
	t.Setenv("RAWCLAW_BACKGROUND_INGEST", "off")
	t.Setenv("RAWCLAW_ACTIVE_INGEST", "off")
	const target = "A brass compass guided the vessel home."
	const other = "Violet pastries cooled beside a copper kettle."
	const query = "nautical navigation"
	const sid = "12345678-1000-2000-3000-000000000001"
	for _, f := range []struct{ project, sid, uuid, content string }{
		{"harbor", sid, "aaaaaaaa-1000-2000-3000-000000000001", target},
		{"bakery", "87654321-1000-2000-3000-000000000002", "bbbbbbbb-1000-2000-3000-000000000002", other},
	} {
		dir := filepath.Join(root, f.project)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		line := fmt.Sprintf(`{"type":"user","uuid":%q,"cwd":%q,"timestamp":"2026-09-10T12:44:00Z","message":{"role":"user","content":%q}}`, f.uuid, filepath.Join(t.TempDir(), f.project), f.content)
		if err := os.WriteFile(filepath.Join(dir, f.sid+".jsonl"), []byte(line+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Prompt string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		switch req.Prompt {
		case target, query, "copper kettle compass", "vessel kettle compass":
			fmt.Fprint(w, `{"embedding":[1,0]}`)
		case other:
			fmt.Fprint(w, `{"embedding":[0,1]}`)
		default:
			t.Errorf("unexpected embedding input %q", req.Prompt)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("RAWCLAW_EMBED_ENDPOINT", server.URL)
	t.Setenv("RAWCLAW_EMBED_MODEL", "test")
	t.Setenv("RAWCLAW_EMBED_WIRE", "ollama")
	run := func(args ...string) string {
		t.Helper()
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
		if err != nil {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
		return out
	}
	run("--reindex-vectors")
	search := func(flags ...string) []agentproto.SearchRef {
		t.Helper()
		var result agentproto.SearchEnvelope
		out := run(append([]string{query, "--json", "--limit", "1"}, flags...)...)
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatalf("%v: %v: %s", flags, err, out)
		}
		return result.Results
	}
	for _, flags := range [][]string{{"--vector"}, {"--vector", "--source", "claude", "--include-path", "harbor$", "--role", "user"}} {
		hits := search(flags...)
		if len(hits) != 1 || hits[0].SessionID != sid || hits[0].Snippet != target || hits[0].Project == "" {
			t.Fatalf("flags %v returned %+v", flags, hits)
		}
		if out := run("read", hits[0].ReadRef, "--json"); !strings.Contains(out, target) {
			t.Fatalf("read returned %s", out)
		}
	}
	for _, flags := range [][]string{nil, {"--no-vector"}, {"--vector", "--source", "codex"}, {"--vector", "--role", "assistant"}, {"--vector", "--since", "2026-10-01"}, {"--vector", "--before", "2026-08-01"}, {"--vector", "--min-messages", "2"}, {"--vector", "--exact"}} {
		if hits := search(flags...); len(hits) != 0 {
			t.Errorf("flags %v returned %+v", flags, hits)
		}
	}
	var debug []struct {
		SessionID string                `json:"session_id"`
		Score     retrieve.ScoreExplain `json:"score"`
	}
	if err := json.Unmarshal([]byte(run(query, "--vector", "--debug-search", "--json", "--limit", "1")), &debug); err != nil {
		t.Fatal(err)
	}
	if len(debug) != 1 || debug[0].SessionID != sid || debug[0].Score.Method != retrieve.MethodRRF || debug[0].Score.Value != 1.0/61 || debug[0].Score.BM25Rank != -1 || debug[0].Score.Tier != "normal" {
		t.Fatalf("semantic score breakdown = %+v", debug)
	}
	var mixed agentproto.SearchEnvelope
	if err := json.Unmarshal([]byte(run(`"copper kettle" compass`, "--vector", "--json")), &mixed); err != nil {
		t.Fatal(err)
	}
	if len(mixed.Results) != 1 || mixed.Results[0].SessionID == sid {
		t.Fatalf("quoted phrase admitted a message without the phrase: %+v", mixed.Results)
	}
	for _, term := range []string{"compass NOT compass", `"nautical navigation"`, `"vessel kettle" compass`} {
		var prohibited agentproto.SearchEnvelope
		if err := json.Unmarshal([]byte(run(term, "--vector", "--limit", "1", "--json")), &prohibited); err != nil {
			t.Fatal(err)
		}
		if len(prohibited.Results) != 0 {
			t.Fatalf("constrained query %q returned an excluded message: %+v", term, prohibited.Results)
		}
	}
	if hits := search("--vector", "--exclude-path", "harbor$"); len(hits) != 1 || hits[0].Snippet != other {
		t.Errorf("excluded project results: %+v", hits)
	}
}
