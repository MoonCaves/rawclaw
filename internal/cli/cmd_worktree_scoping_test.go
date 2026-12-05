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

func TestExplicitTranscriptDirectoryIncludesSessionsWithoutRecordedDirectory(t *testing.T) {
	newCfgRoot(t)
	home := t.TempDir()
	t.Chdir(home)
	const older = "11111111-0000-0000-0000-000000000001"
	const newer = "22222222-0000-0000-0000-000000000002"
	writeIndexedSession(t, home, "transcripts", older, "2026-06-01T10:00:00Z", "saffron compass")
	dir := filepath.Join(home, "transcripts")
	row := fmt.Sprintf(`{"type":"user","uuid":%q,"cwd":%q,"timestamp":"2026-06-02T10:00:00Z","message":{"role":"user","content":"saffron compass"}}`, newer+"-u0", dir)
	if err := os.WriteFile(filepath.Join(dir, newer+".jsonl"), []byte(row+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "saffron", "--source", "claude", "--this-project", "--dir", "transcripts", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got agentproto.SearchEnvelope
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 || !strings.Contains(out, older) || !strings.Contains(out, newer) {
		t.Fatalf("expected both transcripts in the selected directory, got %+v", got.Results)
	}
}

func TestExplicitTranscriptDirectoryKeepsEquallyNamedFoldersSeparate(t *testing.T) {
	newCfgRoot(t)
	home := t.TempDir()
	t.Chdir(home)
	const first = "11111111-0000-0000-0000-000000000001"
	const second = "22222222-0000-0000-0000-000000000002"
	left, right := filepath.Join("left", "same%_folder"), filepath.Join("right", "same%_folder")
	writeIndexedSession(t, home, left, first, "2026-06-01T10:00:00Z", "saffron compass")
	writeIndexedSession(t, home, right, second, "2026-06-02T10:00:00Z", "saffron compass")

	runGit(t, right, "init", "-q")
	for _, force := range []bool{false, true} {
		for _, tc := range []struct{ dir, session string }{{left, first}, {right, second}, {left, first}} {
			args := []string{"search", "saffron", "--source", "claude", "--this-project", "--dir", tc.dir, "--json", "--limit", "1"}
			if force {
				args = append(args, "--reindex")
			}
			out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", args...)
			if err != nil {
				t.Fatal(err)
			}
			var got agentproto.SearchEnvelope
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Results) != 1 || got.Results[0].SessionID != tc.session {
				t.Fatalf("dir=%s reindex=%v: expected session %s, got %+v", tc.dir, force, tc.session, got.Results)
			}
		}
	}
}

func TestExplicitTranscriptDirectoryFiltersEachRecordedWorkspace(t *testing.T) {
	newCfgRoot(t)
	root := t.TempDir()
	folder := filepath.Join(root, "transcripts")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"left", "right"} {
		id := fmt.Sprintf("%08d-1111-2222-3333-111111111111", i+1)
		row := fmt.Sprintf(`{"type":"user","uuid":%q,"cwd":%q,"timestamp":"2026-06-02T10:00:00Z","message":{"role":"user","content":"saffron compass"}}`, id+"-u0", filepath.Join(root, name))
		if err := os.WriteFile(filepath.Join(folder, id+".jsonl"), []byte(row+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for i, name := range []string{"left", "right"} {
		out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "saffron", "--source", "claude",
			"--this-project", "--dir", folder, "--include-path", name, "--reindex", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var env agentproto.SearchEnvelope
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf("%08d-1111-2222-3333-111111111111", i+1)
		if len(env.Results) != 1 || env.Results[0].SessionID != want {
			t.Fatalf("workspace %s: got %+v, want %s", name, env.Results, want)
		}
	}
}

// In Agent Sessions' rename regression, two sessions remain in the old
// physical directory and one is in the new directory. All three record
// the same current workspace (test/adapter_base_test.rb, lines 214–222).
func TestWorkingProjectSearchRefreshesOldAndCurrentFolders(t *testing.T) {
	root := newCfgRoot(t)
	cwd := t.TempDir()
	current := strings.NewReplacer("/", "-", ".", "-").Replace(cwd)
	const oldSession = "11111111-0000-0000-0000-000000000001"
	const resumedSession = "22222222-0000-0000-0000-000000000002"
	const currentSession = "33333333-0000-0000-0000-000000000003"
	writeLiveSession(t, root, "before-rename", oldSession, cwd, "saffron compass")
	writeLiveSession(t, root, "before-rename", resumedSession, cwd, "saffron compass")
	writeLiveSession(t, root, current, currentSession, cwd, "saffron compass")

	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "search", "saffron",
		"--source", "claude", "--this-project", "--dir", cwd, "--json")
	if err != nil {
		t.Fatal(err)
	}
	var env agentproto.SearchEnvelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Results) != 3 || !strings.Contains(out, oldSession) || !strings.Contains(out, resumedSession) || !strings.Contains(out, currentSession) {
		t.Fatalf("expected sessions from both native folders, got %+v", env.Results)
	}
}
