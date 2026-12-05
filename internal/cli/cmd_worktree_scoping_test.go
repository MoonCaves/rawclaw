package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/agentproto"
	"github.com/MoonCaves/rawclaw/internal/store"
)

// TestThisProject_GitWorktreeScoping verifies that when rawclaw is executed with
// --this-project from within a Git worktree, it resolves the canonical Git root
// repository and finds transcripts from both the main checkout and sibling worktrees.
func TestThisProject_GitWorktreeScoping(t *testing.T) {
	root := newCfgRoot(t)

	// 1. Setup primary git repo
	mainRepo := t.TempDir()
	gitDir := filepath.Join(mainRepo, ".git")
	wtMeta1 := filepath.Join(gitDir, "worktrees", "wt-1")
	wtMeta2 := filepath.Join(gitDir, "worktrees", "wt-2")
	if err := os.MkdirAll(wtMeta1, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wtMeta2, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtMeta1, "commondir"), []byte("../..\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtMeta2, "commondir"), []byte("../..\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Setup worktree directories
	wtDir1 := t.TempDir()
	if err := os.WriteFile(filepath.Join(wtDir1, ".git"), []byte("gitdir: "+wtMeta1+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wtDir2 := t.TempDir()
	if err := os.WriteFile(filepath.Join(wtDir2, ".git"), []byte("gitdir: "+wtMeta2+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. Write session in main repo
	mainProjectDir := "-" + strings.ReplaceAll(strings.TrimPrefix(mainRepo, "/"), "/", "-")
	dirMain := filepath.Join(root, mainProjectDir)
	if err := os.MkdirAll(dirMain, 0o755); err != nil {
		t.Fatal(err)
	}
	rawJSON1, _ := json.Marshal("main repo needle keyword")
	line1 := `{"type":"user","uuid":"uuid-main-000000000001","timestamp":"2026-06-01T10:00:00Z","cwd":"` + mainRepo + `",` +
		`"message":{"role":"user","content":` + string(rawJSON1) + `}}`
	p1 := filepath.Join(dirMain, "sess-main-000000000001.jsonl")
	if err := os.WriteFile(p1, []byte(line1+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. Write session in worktree 1
	wt1ProjectDir := "-" + strings.ReplaceAll(strings.TrimPrefix(wtDir1, "/"), "/", "-")
	dirWT1 := filepath.Join(root, wt1ProjectDir)
	if err := os.MkdirAll(dirWT1, 0o755); err != nil {
		t.Fatal(err)
	}
	rawJSON2, _ := json.Marshal("worktree one needle keyword")
	line2 := `{"type":"user","uuid":"uuid-wt1-000000000001","timestamp":"2026-06-01T11:00:00Z","cwd":"` + wtDir1 + `",` +
		`"message":{"role":"user","content":` + string(rawJSON2) + `}}`
	p2 := filepath.Join(dirWT1, "sess-wt1-000000000001.jsonl")
	if err := os.WriteFile(p2, []byte(line2+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 5. Search from worktree 2 for the session recorded in main repo
	outMain, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "--this-project", "--dir", wtDir2, "main repo needle")
	if err != nil {
		t.Fatalf("search from wt2 for main failed: %v\nout: %s", err, outMain)
	}
	if !strings.Contains(outMain, "sess-mai") {
		t.Fatalf("search from wt2 did not find main repo session:\n%s", outMain)
	}

	// 6. Search from worktree 2 for the session recorded in worktree 1 (sibling worktree)
	outWT1, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "--this-project", "--dir", wtDir2, "worktree one needle")
	if err != nil {
		t.Fatalf("search from wt2 for wt1 failed: %v\nout: %s", err, outWT1)
	}
	if !strings.Contains(outWT1, "sess-wt1") {
		t.Fatalf("search from wt2 did not find sibling worktree 1 session:\n%s", outWT1)
	}
}

// Adapted from RawClaw internal/scopes/scopes_test.go L63-L76 and
// internal/cli/cmd_root_ux_test.go L398-L416 at 293bdeeb (MIT).
func TestThisProjectNonGitReindex(t *testing.T) {
	root := newCfgRoot(t)
	// Recorded directories may be on another machine. Keep these paths outside
	// the temporary Go build tree, which can itself be inside a Git worktree.
	cwd := "/work/project.v1"
	// A co-located Claude transcript tree may be present even when searching Codex.
	writeIndexedSession(t, root, "-work-project-v1", "claude-session", "2026-09-04T10:00:00Z", "Claude control")
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)
	day := filepath.Join(codexHome, "sessions", "2026", "09", "04")
	if err := os.MkdirAll(day, 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(filepath.Dir(cwd), "projectXv1")
	for id, dir := range map[string]string{"chosen-session": cwd, "unrelated-session": other} {
		lines := fmt.Sprintf(`{"type":"session_meta","timestamp":"2026-09-04T10:00:00Z","payload":{"id":%q,"cwd":%q,"thread_source":"user"}}`, id, dir) + "\n" +
			`{"type":"response_item","timestamp":"2026-09-04T10:00:01Z","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"beacon token"}]}}` + "\n"
		if err := os.WriteFile(filepath.Join(day, "rollout-"+id+".jsonl"), []byte(lines), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "beacon", "--source", "codex", "--this-project", "--reindex", "--json", "--dir", cwd)
	if err != nil {
		t.Fatal(err)
	}
	var env agentproto.SearchEnvelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid search JSON: %v: %s", err, out)
	}
	if len(env.Results) != 1 || env.Results[0].SessionID != "chosen-session" {
		t.Errorf("selected directory: wrong hits: %+v", env.Results)
	}
	dbs, err := filepath.Glob(filepath.Join(store.CacheDir(), "codex-*.db"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dbs) != 1 {
		t.Errorf("selected directory created %d Codex databases, want 1: %v", len(dbs), dbs)
	}
}

func TestRelativeExplicitTranscriptDirectory(t *testing.T) {
	newCfgRoot(t)
	dir := t.TempDir()
	writeIndexedSession(t, dir, "loose", "claude-session", "2026-09-04T10:00:00Z", "meadow")
	project := filepath.Join(dir, "loose")
	t.Chdir(project)
	hermesHome := t.TempDir()
	t.Setenv("HERMES_HOME", hermesHome)
	db := hermesCoverageDB(t, hermesHome)
	defer db.Close()
	if _, err := db.Exec("INSERT INTO sessions VALUES ('hermes-session', ?, NULL, 1)", project); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO messages VALUES (1, 'hermes-session', 'user', 'meadow', NULL, NULL, 1)"); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".", project} {
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "meadow", "--this-project", "--reindex", "--json", "--dir", dir)
		if err != nil {
			t.Fatal(err)
		}
		var env agentproto.SearchEnvelope
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatal(err)
		}
		if len(env.Results) != 1 || env.Results[0].SessionID != "claude-session" {
			t.Errorf("explicit transcript directory %q: %+v", dir, env.Results)
		}
	}
}
