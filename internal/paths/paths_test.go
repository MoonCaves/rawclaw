package paths

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeJSONL writes lines (already JSON-encoded strings) to a .jsonl file.
func writeJSONL(t *testing.T, path string, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	var content string
	for _, l := range lines {
		content += l + "\n"
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestProjectsRoot(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T) (env string, wantSuffix string)
		envEmpty  bool
		wantExact func(home string) string
	}{
		{
			name: "CLAUDE_CONFIG_DIR with projects subdir wins",
			setup: func(t *testing.T) (string, string) {
				dir := t.TempDir()
				if err := os.MkdirAll(filepath.Join(dir, "projects"), 0o755); err != nil {
					t.Fatal(err)
				}
				return dir, filepath.Join(dir, "projects")
			},
		},
		{
			name: "CLAUDE_CONFIG_DIR set but no projects subdir falls back to home",
			setup: func(t *testing.T) (string, string) {
				dir := t.TempDir() // no projects subdir
				return dir, ""     // sentinel: expect home fallback
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env, wantSuffix := tt.setup(t)
			t.Setenv("CLAUDE_CONFIG_DIR", env)

			got := ProjectsRoot()
			if wantSuffix != "" {
				if got != wantSuffix {
					t.Fatalf("ProjectsRoot() = %q, want %q", got, wantSuffix)
				}
				return
			}
			// Fallback path: must end in .claude/projects under the real home.
			home, _ := os.UserHomeDir()
			want := filepath.Join(home, ".claude", "projects")
			if got != want {
				t.Fatalf("ProjectsRoot() fallback = %q, want %q", got, want)
			}
		})
	}

	t.Run("unset CLAUDE_CONFIG_DIR falls back to home", func(t *testing.T) {
		t.Setenv("CLAUDE_CONFIG_DIR", "")
		_ = os.Unsetenv("CLAUDE_CONFIG_DIR")
		home, _ := os.UserHomeDir()
		want := filepath.Join(home, ".claude", "projects")
		if got := ProjectsRoot(); got != want {
			t.Fatalf("ProjectsRoot() = %q, want %q", got, want)
		}
	})
}

func TestFirstCWD(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name  string
		lines []string
		want  string
	}{
		{
			name:  "top-level cwd",
			lines: []string{`{"cwd":"/home/user/proj"}`},
			want:  "/home/user/proj",
		},
		{
			name:  "escaped field name",
			lines: []string{`{"c\u0077d":"/escaped"}`},
			want:  "/escaped",
		},
		{
			name:  "nested message.cwd",
			lines: []string{`{"message":{"cwd":"/home/user/nested"}}`},
			want:  "/home/user/nested",
		},
		{
			name:  "skips bad lines then finds cwd",
			lines: []string{`not json`, `{"type":"summary"}`, `{"cwd":"/found"}`},
			want:  "/found",
		},
		{
			name:  "empty cwd string skipped",
			lines: []string{`{"cwd":""}`, `{"cwd":"/real"}`},
			want:  "/real",
		},
		{
			name:  "no cwd anywhere",
			lines: []string{`{"type":"user"}`, `{"role":"assistant"}`},
			want:  "",
		},
		{
			name:  "top-level preferred over message",
			lines: []string{`{"cwd":"/top","message":{"cwd":"/inner"}}`},
			want:  "/top",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(dir, tt.name+".jsonl")
			writeJSONL(t, p, tt.lines...)
			if got := firstCWD(p); got != tt.want {
				t.Fatalf("firstCWD() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("missing file returns empty", func(t *testing.T) {
		if got := firstCWD(filepath.Join(dir, "nope.jsonl")); got != "" {
			t.Fatalf("firstCWD(missing) = %q, want empty", got)
		}
	})
}

// A Claude attachment can exceed the old 16 MiB Scanner token limit. Both
// that record and a valid final record without a newline can carry cwd.
func TestFirstCWDLongRecord(t *testing.T) {
	// policy: 2026-12-05 measured 17 MiB reproduces the 16 MiB cutoff, see docs/design/decision-references.md#working-directory-lookup-in-long-jsonl-records
	padding := strings.Repeat("x", 17<<20)
	for _, tc := range []struct{ name, data, want string }{
		{"later", `{"attachment":"` + padding + `"}` + "\n" + `{"cwd":"/later"}`, "/later"},
		{"within", `{"attachment":"` + padding + `","cwd":"/within"}`, "/within"},
		{"truncated", `{"cwd":"/partial`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "session.jsonl")
			if err := os.WriteFile(file, []byte(tc.data), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := FileCWD(file); got != tc.want {
				t.Fatalf("FileCWD = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindTranscriptDir(t *testing.T) {
	t.Run("matches by recorded cwd", func(t *testing.T) {
		base := t.TempDir()
		projects := filepath.Join(base, "projects")
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		encoded := filepath.Join(projects, "-home-user-myproj")
		realCwd := t.TempDir() // an existing dir to be the recorded cwd
		// Record the realpath so the match (Realpath(rec) == Realpath(target)) holds
		// regardless of macOS /tmp→/private/tmp symlinking.
		writeJSONL(t, filepath.Join(encoded, "sess1.jsonl"), `{"cwd":"`+jsonEscape(Realpath(realCwd))+`"}`)

		got := FindTranscriptDir(realCwd)
		if got != encoded {
			t.Fatalf("FindTranscriptDir(%q) = %q, want %q", realCwd, got, encoded)
		}
	})

	t.Run("folder guard: a dir merely holding loose jsonl is NOT a transcripts dir", func(t *testing.T) {
		base := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		// projects root exists but is empty; the target itself holds a jsonl.
		// The old loose-jsonl fallback fired here — how /tmp got indexed into
		// the real cache on a bare run. Implicit discovery must resolve nothing.
		if err := os.MkdirAll(filepath.Join(base, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
		target := t.TempDir()
		writeJSONL(t, filepath.Join(target, "x.jsonl"), `{"cwd":"/whatever"}`)

		if got := FindTranscriptDir(target); got != "" {
			t.Fatalf("FindTranscriptDir(loose-jsonl dir) = %q, want empty (implicit discovery)", got)
		}
	})

	t.Run("already-encoded projects child is still returned verbatim", func(t *testing.T) {
		base := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		projects := filepath.Join(base, "projects")
		child := filepath.Join(projects, "-home-user-thing")
		if err := os.MkdirAll(child, 0o755); err != nil {
			t.Fatal(err)
		}
		got := FindTranscriptDir(child)
		if got != child && got != Realpath(child) {
			t.Fatalf("FindTranscriptDir(projects child) = %q, want %q", got, child)
		}
	})

	t.Run("no match falls back to encoded path when that dir exists", func(t *testing.T) {
		base := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		projects := filepath.Join(base, "projects")
		if err := os.MkdirAll(projects, 0o755); err != nil {
			t.Fatal(err)
		}
		// cwd that does not exist on disk → encoded fallback. Encoding is applied
		// to the REALPATH'd target (on macOS /home resolves via a firmlink), so
		// derive the encoded name the same way the code does.
		cwd := "/home/user/ghost.dir"
		enc := encodePath(Realpath(cwd))
		encDir := filepath.Join(projects, enc)
		if err := os.MkdirAll(encDir, 0o755); err != nil {
			t.Fatal(err)
		}
		got := FindTranscriptDir(cwd)
		if got != encDir {
			t.Fatalf("FindTranscriptDir(%q) = %q, want %q", cwd, got, encDir)
		}
	})

	t.Run("no match and no encoded dir returns empty", func(t *testing.T) {
		base := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		if err := os.MkdirAll(filepath.Join(base, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got := FindTranscriptDir("/home/user/nothing-here"); got != "" {
			t.Fatalf("FindTranscriptDir(none) = %q, want empty", got)
		}
	})
}

// TestFindTranscriptDirExplicit: the explicit --dir opt-in accepts an arbitrary
// jsonl-bearing folder — the escape hatch implicit discovery no longer has —
// while still preferring the ordinary resolution when it answers.
func TestFindTranscriptDirExplicit(t *testing.T) {
	t.Run("loose-jsonl dir accepted verbatim", func(t *testing.T) {
		base := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		if err := os.MkdirAll(filepath.Join(base, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
		target := t.TempDir()
		writeJSONL(t, filepath.Join(target, "x.jsonl"), `{"cwd":"/whatever"}`)

		got := FindTranscriptDirExplicit(target)
		if got != Realpath(target) && got != target {
			t.Fatalf("FindTranscriptDirExplicit(loose) = %q, want %q", got, target)
		}
	})

	t.Run("recorded-cwd match wins over the loose fallback", func(t *testing.T) {
		base := t.TempDir()
		projects := filepath.Join(base, "projects")
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		encoded := filepath.Join(projects, "-home-user-myproj")
		workdir := t.TempDir()
		// The working dir ALSO holds a stray .jsonl (a repo carrying jsonl data
		// files): the transcript whose recorded cwd matches must win, not the
		// stray-file fallback.
		writeJSONL(t, filepath.Join(workdir, "data.jsonl"), `{"k":"v"}`)
		writeJSONL(t, filepath.Join(encoded, "sess1.jsonl"), `{"cwd":"`+jsonEscape(Realpath(workdir))+`"}`)

		got := FindTranscriptDirExplicit(workdir)
		if got != encoded {
			t.Fatalf("FindTranscriptDirExplicit(workdir) = %q, want %q", got, encoded)
		}
	})

	t.Run("no jsonl and no match resolves empty", func(t *testing.T) {
		base := t.TempDir()
		t.Setenv("CLAUDE_CONFIG_DIR", base)
		if err := os.MkdirAll(filepath.Join(base, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got := FindTranscriptDirExplicit(t.TempDir()); got != "" {
			t.Fatalf("FindTranscriptDirExplicit(empty dir) = %q, want empty", got)
		}
	})
}

func TestContainedJSONL(t *testing.T) {
	t.Run("recursive, excludes symlink-out", func(t *testing.T) {
		root := t.TempDir()
		// Inside files at multiple depths.
		writeJSONL(t, filepath.Join(root, "a.jsonl"), `{}`)
		writeJSONL(t, filepath.Join(root, "sub", "b.jsonl"), `{}`)
		writeJSONL(t, filepath.Join(root, "sub", "deep", "c.jsonl"), `{}`)

		// An outside file, symlinked into the root — must be EXCLUDED.
		outside := t.TempDir()
		writeJSONL(t, filepath.Join(outside, "escape.jsonl"), `{}`)
		link := filepath.Join(root, "escape.jsonl")
		if err := os.Symlink(filepath.Join(outside, "escape.jsonl"), link); err != nil {
			t.Skipf("symlink unsupported: %v", err)
		}

		got := ContainedJSONL(root)
		// All three inside files present; the symlinked escape absent.
		for _, want := range []string{
			filepath.Join(root, "a.jsonl"),
			filepath.Join(root, "sub", "b.jsonl"),
			filepath.Join(root, "sub", "deep", "c.jsonl"),
		} {
			if !containsResolved(got, want) {
				t.Errorf("ContainedJSONL missing %q; got %v", want, got)
			}
		}
		if containsResolved(got, link) {
			t.Errorf("ContainedJSONL leaked symlink-out %q; got %v", link, got)
		}
	})

	t.Run("empty dir returns empty slice not nil", func(t *testing.T) {
		root := t.TempDir()
		got := ContainedJSONL(root)
		if got == nil {
			t.Fatal("ContainedJSONL returned nil, want non-nil empty slice")
		}
		if len(got) != 0 {
			t.Fatalf("ContainedJSONL(empty) = %v, want []", got)
		}
	})
}

func TestProjectLabel(t *testing.T) {
	tests := []struct {
		name    string
		dirName string
		lines   []string
		want    string
	}{
		{
			name:    "basename of recorded cwd",
			dirName: "-home-user-myproj",
			lines:   []string{`{"cwd":"/home/user/myproj"}`},
			want:    "myproj",
		},
		{
			name:    "trailing slash stripped",
			dirName: "-home-user-x",
			lines:   []string{`{"cwd":"/home/user/coolproj/"}`},
			want:    "coolproj",
		},
		{
			name:    "no cwd falls back to encoded dir basename",
			dirName: "-home-user-encoded",
			lines:   []string{`{"type":"user"}`},
			want:    "-home-user-encoded",
		},
		{
			name:    "root cwd falls back to enc",
			dirName: "-enc",
			lines:   []string{`{"cwd":"/"}`},
			want:    "-enc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			tdir := filepath.Join(base, tt.dirName)
			writeJSONL(t, filepath.Join(tdir, "s.jsonl"), tt.lines...)
			if got := ProjectLabel(tdir); got != tt.want {
				t.Fatalf("ProjectLabel() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("no jsonl uses encoded basename", func(t *testing.T) {
		base := t.TempDir()
		tdir := filepath.Join(base, "-bare-dir")
		if err := os.MkdirAll(tdir, 0o755); err != nil {
			t.Fatal(err)
		}
		if got := ProjectLabel(tdir); got != "-bare-dir" {
			t.Fatalf("ProjectLabel(no jsonl) = %q, want %q", got, "-bare-dir")
		}
	})
}

func TestAllProjectDirs(t *testing.T) {
	base := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", base)
	projects := filepath.Join(base, "projects")

	withJSONL := filepath.Join(projects, "-a")
	writeJSONL(t, filepath.Join(withJSONL, "s.jsonl"), `{}`)
	another := filepath.Join(projects, "-b")
	writeJSONL(t, filepath.Join(another, "t.jsonl"), `{}`)

	// A dir with NO top-level jsonl (only nested) must be excluded.
	noTop := filepath.Join(projects, "-c")
	writeJSONL(t, filepath.Join(noTop, "sub", "nested.jsonl"), `{}`)

	// A plain file (not a dir) must be excluded.
	if err := os.WriteFile(filepath.Join(projects, "loosefile"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := AllProjectDirs()
	want := []string{withJSONL, another}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("AllProjectDirs() = %v, want %v", got, want)
	}
}

func TestProjectCWD(t *testing.T) {
	t.Run("returns recorded cwd verbatim (not basename)", func(t *testing.T) {
		base := t.TempDir()
		tdir := filepath.Join(base, "-home-user-proj")
		writeJSONL(t, filepath.Join(tdir, "s.jsonl"), `{"cwd":"/home/user/proj"}`)
		if got := ProjectCWD(tdir); got != "/home/user/proj" {
			t.Fatalf("ProjectCWD() = %q, want %q", got, "/home/user/proj")
		}
	})

	t.Run("falls back to encoded dir basename", func(t *testing.T) {
		base := t.TempDir()
		tdir := filepath.Join(base, "-encoded-name")
		writeJSONL(t, filepath.Join(tdir, "s.jsonl"), `{"type":"user"}`)
		if got := ProjectCWD(tdir); got != "-encoded-name" {
			t.Fatalf("ProjectCWD() = %q, want %q", got, "-encoded-name")
		}
	})
}

func TestResolveSession(t *testing.T) {
	base := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", base)
	projects := filepath.Join(base, "projects")

	tdir := filepath.Join(projects, "-home-user-proj")
	writeJSONL(t, filepath.Join(tdir, "a1b2c3d4-full-session.jsonl"), `{"cwd":"/home/user/proj"}`)
	writeJSONL(t, filepath.Join(tdir, "deadbeef-other.jsonl"), `{"cwd":"/home/user/proj"}`)
	// A subagent thread under subagents/ MUST be skipped (top-level glob only).
	writeJSONL(t, filepath.Join(tdir, "subagents", "a1b2c3d4-sub.jsonl"), `{"cwd":"/home/user/proj"}`)

	t.Run("prefix match, top-level only", func(t *testing.T) {
		hits := ResolveSession("a1b2c3d4")
		if len(hits) != 1 {
			t.Fatalf("ResolveSession got %d hits, want 1: %+v", len(hits), hits)
		}
		h := hits[0]
		if h.SessionID != "a1b2c3d4-full-session" {
			t.Errorf("SessionID = %q", h.SessionID)
		}
		if h.Path != filepath.Join(tdir, "a1b2c3d4-full-session.jsonl") {
			t.Errorf("Path = %q, want %q", h.Path, filepath.Join(tdir, "a1b2c3d4-full-session.jsonl"))
		}
		if h.CWD != "/home/user/proj" {
			t.Errorf("CWD = %q", h.CWD)
		}
		if h.Project != "proj" {
			t.Errorf("Project = %q, want proj", h.Project)
		}
	})

	t.Run("no match returns empty non-nil", func(t *testing.T) {
		hits := ResolveSession("zzzzzzzz")
		if hits == nil {
			t.Fatal("ResolveSession returned nil, want empty slice")
		}
		if len(hits) != 0 {
			t.Fatalf("ResolveSession(none) = %+v, want empty", hits)
		}
	})
}

func TestExpandUser(t *testing.T) {
	home, _ := os.UserHomeDir()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"tilde alone", "~", home},
		{"tilde slash", "~/.claude", filepath.Join(home, ".claude")},
		{"no tilde unchanged", "/abs/path", "/abs/path"},
		{"tilde-user unchanged", "~bob/x", "~bob/x"},
		{"relative unchanged", "rel/path", "rel/path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExpandHome(tt.in); got != tt.want {
				t.Fatalf("ExpandHome(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestPyBasename(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"/home/user/proj", "proj"},
		{"proj", "proj"},
		{"", ""},
		{"/home/user/", ""},
		{"/", ""},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := baseName(tt.in); got != tt.want {
				t.Fatalf("baseName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// jsonEscape escapes a string for embedding inside a JSON string literal in
// test fixtures (handles the backslashes/quotes a tmp path might contain).
func jsonEscape(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch r {
		case '\\':
			out = append(out, '\\', '\\')
		case '"':
			out = append(out, '\\', '"')
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

// containsResolved reports whether want (or its Realpath) is present in got
// (comparing realpaths to survive macOS /tmp→/private/tmp symlinking).
func containsResolved(got []string, want string) bool {
	wantRP := Realpath(want)
	for _, g := range got {
		if g == want || Realpath(g) == wantRP {
			return true
		}
	}
	return false
}

func TestCatalogDir(t *testing.T) {
	t.Run("RAWCLAW_CATALOG_DIR override wins", func(t *testing.T) {
		custom := filepath.Join(t.TempDir(), "custom-catalog")
		t.Setenv("RAWCLAW_CATALOG_DIR", custom)
		if got := CatalogDir(); got != custom {
			t.Fatalf("CatalogDir() = %q, want %q", got, custom)
		}
	})

	t.Run("XDG_DATA_HOME sets catalog dir under rawclaw/catalog", func(t *testing.T) {
		t.Setenv("RAWCLAW_CATALOG_DIR", "")
		dataDir := t.TempDir()
		t.Setenv("XDG_DATA_HOME", dataDir)
		want := filepath.Join(dataDir, "rawclaw", "catalog")
		if got := CatalogDir(); got != want {
			t.Fatalf("CatalogDir() = %q, want %q", got, want)
		}
	})

	t.Run("unset env falls back to ~/.local/share/rawclaw/catalog", func(t *testing.T) {
		t.Setenv("RAWCLAW_CATALOG_DIR", "")
		t.Setenv("XDG_DATA_HOME", "")
		home, _ := os.UserHomeDir()
		want := filepath.Join(home, ".local", "share", "rawclaw", "catalog")
		if got := CatalogDir(); got != want {
			t.Fatalf("CatalogDir() = %q, want %q", got, want)
		}
	})
}

func TestCatalogEntry_ReadWrite(t *testing.T) {
	dir := t.TempDir()
	entry := CatalogEntry{
		SessionID:      "test-sess-123",
		TranscriptPath: "/path/to/transcript.jsonl",
		CWD:            "/path/to/cwd",
		Source:         "claude",
	}

	if err := WriteCatalogEntry(dir, entry); err != nil {
		t.Fatalf("WriteCatalogEntry: %v", err)
	}

	p := filepath.Join(dir, entry.SessionID)
	readBack, err := ReadCatalogEntry(p)
	if err != nil {
		t.Fatalf("ReadCatalogEntry: %v", err)
	}
	if readBack != entry {
		t.Fatalf("readBack = %+v, want %+v", readBack, entry)
	}
}

func TestWriteCatalogEntry_InvalidSessionID(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name string
		id   string
	}{
		{"empty session id", ""},
		{"dot", "."},
		{"parent", ".."},
		{"parent traversal", ".." + string(filepath.Separator) + "escape"},
		{"traversal after cleaning", "nested" + string(filepath.Separator) + ".." + string(filepath.Separator) + "escape"},
		{"absolute path", filepath.Join(string(filepath.Separator), "escape")},
		{"empty component", "nested" + string(filepath.Separator) + string(filepath.Separator) + "escape"},
		{"dot component", "nested" + string(filepath.Separator) + "." + string(filepath.Separator) + "escape"},
		{"symlink parent component", "link" + string(filepath.Separator) + "escape"},
		{"session id with path separator", "subagent" + string(filepath.Separator) + "123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WriteCatalogEntry(dir, CatalogEntry{SessionID: tt.id})
			if err == nil {
				t.Fatalf("WriteCatalogEntry with ID %q succeeded, want error", tt.id)
			}
		})
	}
}

func TestResolveSession_CatalogDirectHit(t *testing.T) {
	catDir := t.TempDir()
	t.Setenv("RAWCLAW_CATALOG_DIR", catDir)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir()) // empty projects

	transcriptDir := t.TempDir()
	transcriptPath := filepath.Join(transcriptDir, "exact-session-uuid-0001.jsonl")
	writeJSONL(t, transcriptPath, `{"cwd":"/home/user/myproject"}`)

	entry := CatalogEntry{
		SessionID:      "exact-session-uuid-0001",
		TranscriptPath: transcriptPath,
		CWD:            "/home/user/myproject",
		Source:         "claude",
	}
	if err := WriteCatalogEntry(catDir, entry); err != nil {
		t.Fatalf("WriteCatalogEntry: %v", err)
	}

	hits := ResolveSession("exact-session-uuid-0001")
	if len(hits) != 1 {
		t.Fatalf("ResolveSession(exact) got %d hits, want 1: %+v", len(hits), hits)
	}
	h := hits[0]
	if h.SessionID != "exact-session-uuid-0001" {
		t.Errorf("SessionID = %q, want exact-session-uuid-0001", h.SessionID)
	}
	if h.Path != transcriptPath {
		t.Errorf("Path = %q, want %q", h.Path, transcriptPath)
	}
	if h.CWD != "/home/user/myproject" {
		t.Errorf("CWD = %q, want /home/user/myproject", h.CWD)
	}
	if h.Project != "myproject" {
		t.Errorf("Project = %q, want myproject", h.Project)
	}
}

func TestResolveSession_CatalogPrefixHit(t *testing.T) {
	catDir := t.TempDir()
	t.Setenv("RAWCLAW_CATALOG_DIR", catDir)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir()) // empty projects

	transcriptDir := t.TempDir()
	transcriptPath := filepath.Join(transcriptDir, "prefix01-long-session-uuid.jsonl")
	writeJSONL(t, transcriptPath, `{"cwd":"/home/user/coolproj"}`)

	entry := CatalogEntry{
		SessionID:      "prefix01-long-session-uuid",
		TranscriptPath: transcriptPath,
		CWD:            "/home/user/coolproj",
		Source:         "claude",
	}
	if err := WriteCatalogEntry(catDir, entry); err != nil {
		t.Fatalf("WriteCatalogEntry: %v", err)
	}

	hits := ResolveSession("prefix01")
	if len(hits) != 1 {
		t.Fatalf("ResolveSession(prefix01) got %d hits, want 1: %+v", len(hits), hits)
	}
	h := hits[0]
	if h.SessionID != "prefix01-long-session-uuid" {
		t.Errorf("SessionID = %q", h.SessionID)
	}
	if h.Path != transcriptPath {
		t.Errorf("Path = %q, want %q", h.Path, transcriptPath)
	}
	if h.CWD != "/home/user/coolproj" {
		t.Errorf("CWD = %q", h.CWD)
	}
	if h.Project != "coolproj" {
		t.Errorf("Project = %q, want coolproj", h.Project)
	}
}

func TestResolveSession_CatalogAmbiguousPrefix(t *testing.T) {
	catDir := t.TempDir()
	t.Setenv("RAWCLAW_CATALOG_DIR", catDir)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())

	transcriptDir := t.TempDir()
	tPath1 := filepath.Join(transcriptDir, "ambig001-session-a.jsonl")
	tPath2 := filepath.Join(transcriptDir, "ambig001-session-b.jsonl")
	writeJSONL(t, tPath1, `{"cwd":"/home/user/proj-a"}`)
	writeJSONL(t, tPath2, `{"cwd":"/home/user/proj-b"}`)

	_ = WriteCatalogEntry(catDir, CatalogEntry{
		SessionID:      "ambig001-session-a",
		TranscriptPath: tPath1,
		CWD:            "/home/user/proj-a",
		Source:         "claude",
	})
	_ = WriteCatalogEntry(catDir, CatalogEntry{
		SessionID:      "ambig001-session-b",
		TranscriptPath: tPath2,
		CWD:            "/home/user/proj-b",
		Source:         "claude",
	})

	hits := ResolveSession("ambig001")
	if len(hits) != 2 {
		t.Fatalf("ResolveSession(ambig001) got %d hits, want 2: %+v", len(hits), hits)
	}
	ids := []string{hits[0].SessionID, hits[1].SessionID}
	slices.Sort(ids)
	if ids[0] != "ambig001-session-a" || ids[1] != "ambig001-session-b" {
		t.Fatalf("unexpected session IDs: %v", ids)
	}
}

func TestResolveSession_CatalogFallbacks(t *testing.T) {
	claudeDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
	projects := filepath.Join(claudeDir, "projects")
	projDir := filepath.Join(projects, "-home-user-fallback")
	fallbackPath := filepath.Join(projDir, "fall0001-stem-session.jsonl")
	writeJSONL(t, fallbackPath, `{"cwd":"/home/user/fallback"}`)

	t.Run("empty catalog falls back to stem resolution", func(t *testing.T) {
		catDir := t.TempDir()
		t.Setenv("RAWCLAW_CATALOG_DIR", catDir)

		hits := ResolveSession("fall0001")
		if len(hits) != 1 {
			t.Fatalf("got %d hits, want 1: %+v", len(hits), hits)
		}
		if hits[0].SessionID != "fall0001-stem-session" {
			t.Fatalf("SessionID = %q, want fall0001-stem-session", hits[0].SessionID)
		}
	})

	t.Run("nonexistent catalog dir falls back to stem resolution", func(t *testing.T) {
		t.Setenv("RAWCLAW_CATALOG_DIR", filepath.Join(t.TempDir(), "nonexistent"))

		hits := ResolveSession("fall0001")
		if len(hits) != 1 {
			t.Fatalf("got %d hits, want 1: %+v", len(hits), hits)
		}
		if hits[0].SessionID != "fall0001-stem-session" {
			t.Fatalf("SessionID = %q, want fall0001-stem-session", hits[0].SessionID)
		}
	})

	t.Run("unparseable catalog entry falls back to stem resolution", func(t *testing.T) {
		catDir := t.TempDir()
		t.Setenv("RAWCLAW_CATALOG_DIR", catDir)

		// Corrupted/0-byte entry for the matching prefix
		if err := os.WriteFile(filepath.Join(catDir, "fall0001-stem-session"), []byte("not json"), 0o644); err != nil {
			t.Fatal(err)
		}

		hits := ResolveSession("fall0001")
		if len(hits) != 1 {
			t.Fatalf("got %d hits, want 1: %+v", len(hits), hits)
		}
		if hits[0].SessionID != "fall0001-stem-session" {
			t.Fatalf("SessionID = %q, want fall0001-stem-session", hits[0].SessionID)
		}
	})

	t.Run("field-incomplete catalog entry falls back to stem resolution", func(t *testing.T) {
		catDir := t.TempDir()
		t.Setenv("RAWCLAW_CATALOG_DIR", catDir)

		// Minimal entry containing only session_id, missing transcript_path
		if err := os.WriteFile(filepath.Join(catDir, "fall0001-stem-session"), []byte(`{"session_id":"fall0001-stem-session"}`), 0o644); err != nil {
			t.Fatal(err)
		}

		hits := ResolveSession("fall0001")
		if len(hits) != 1 {
			t.Fatalf("got %d hits, want 1: %+v", len(hits), hits)
		}
		if hits[0].SessionID != "fall0001-stem-session" {
			t.Fatalf("SessionID = %q, want fall0001-stem-session", hits[0].SessionID)
		}
	})

	t.Run("missing transcript on disk falls back to stem resolution", func(t *testing.T) {
		catDir := t.TempDir()
		t.Setenv("RAWCLAW_CATALOG_DIR", catDir)

		// Catalog entry points to a non-existent file
		_ = WriteCatalogEntry(catDir, CatalogEntry{
			SessionID:      "fall0001-stem-session",
			TranscriptPath: filepath.Join(t.TempDir(), "deleted-transcript.jsonl"),
			CWD:            "/home/user/fallback",
			Source:         "claude",
		})

		hits := ResolveSession("fall0001")
		if len(hits) != 1 {
			t.Fatalf("got %d hits, want 1: %+v", len(hits), hits)
		}
		if hits[0].SessionID != "fall0001-stem-session" {
			t.Fatalf("SessionID = %q, want fall0001-stem-session", hits[0].SessionID)
		}
	})
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	if out, err := exec.Command("git", "init", "--quiet", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
}

func addGitWorktree(t *testing.T, repo, worktree string) {
	t.Helper()
	for _, args := range [][]string{
		{"-c", "user.name=test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "fixture"},
		{"worktree", "add", "--detach", worktree},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
}

func TestGitCommonRootRejectsMalformedGitfile(t *testing.T) {
	repo := t.TempDir()
	initGitRepo(t, repo)
	worktree := filepath.Join(repo, "nested")
	if err := os.Mkdir(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{"not a gitfile", "gitdir: \n", "gitdir:missing-space", "gitdir: missing-directory"} {
		if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := GitCommonRoot(worktree); got != "" {
			t.Fatalf("gitfile %q returned %q", content, got)
		}
	}
}
func TestGitCommonRootIgnoresEmptyMarker(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "sub")
	if err := os.MkdirAll(filepath.Join(child, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A test's temporary tree can itself be below a real checkout.
	if got, want := GitCommonRoot(child), GitCommonRoot(root); got != want {
		t.Fatalf("empty marker changed root from %q to %q", want, got)
	}
	initGitRepo(t, root)
	if got := GitCommonRoot(child); got != Realpath(root) {
		t.Fatalf("root below empty marker = %q, want %q", got, Realpath(root))
	}
}

func TestGitCommonRootSeparateGitDir(t *testing.T) {
	tmp := t.TempDir()
	work := filepath.Join(tmp, "checkout")
	admin := filepath.Join(tmp, "metadata with space")
	if out, err := exec.Command("git", "init", "-q", "--separate-git-dir", admin, work).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	// A relative gitfile is resolved from the checkout, including its spaces.
	if err := os.WriteFile(filepath.Join(work, ".git"), []byte("gitdir: ../metadata with space\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := GitCommonRoot(work); got != Realpath(work) {
		t.Fatalf("separate git dir rooted at %q, want %q", got, Realpath(work))
	}
}

func TestGitCommonRootRejectsIncompleteRepository(t *testing.T) {
	top := t.TempDir()
	initGitRepo(t, top)
	root := filepath.Join(top, "nested")
	initGitRepo(t, root)
	gitDir := filepath.Join(root, ".git")
	head := filepath.Join(gitDir, "HEAD")
	for _, tt := range []struct {
		head  string
		valid bool
	}{
		{"ordinary file", false}, {"ref: HEAD", false}, {"ref: refs/heads/unborn", true},
		{strings.Repeat("a", 40), true}, {strings.Repeat("b", 64), true}, {strings.Repeat("g", 40), false},
	} {
		if err := os.WriteFile(head, []byte(tt.head+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		want := top
		if tt.valid {
			want = root
		}
		if got := GitCommonRoot(root); got != Realpath(want) {
			t.Fatalf("HEAD %q: root %q, want %q", tt.head, got, want)
		}
	}
	if err := os.WriteFile(head, []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"objects", "refs"} {
		dir := filepath.Join(gitDir, name)
		if err := os.Rename(dir, dir+".gone"); err != nil {
			t.Fatal(err)
		}
		if got := GitCommonRoot(root); got != Realpath(top) {
			t.Errorf("without %s, root = %q", name, got)
		}
		if err := os.Rename(dir+".gone", dir); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGitCommonRootDirectoryWithSharedStorage(t *testing.T) {
	top := t.TempDir()
	checkout := filepath.Join(top, "checkout")
	initGitRepo(t, checkout)
	metadata := filepath.Join(checkout, ".git")
	common := filepath.Join(top, "shared")
	if err := os.Mkdir(common, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"objects", "refs"} {
		if err := os.Rename(filepath.Join(metadata, name), filepath.Join(common, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(metadata, "commondir"), []byte("../../shared\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", checkout, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture", "--allow-empty").CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v: %s", err, out)
	}
	if got := GitCommonRoot(checkout); got != Realpath(checkout) {
		t.Fatalf("root %q, want checkout %q", got, checkout)
	}
	linked := filepath.Join(top, "linked")
	addGitWorktree(t, checkout, linked)
	for _, dir := range []string{checkout, linked} {
		if got := GitCommonDir(dir); got != Realpath(common) {
			t.Errorf("GitCommonDir(%q) = %q, want %q", dir, got, Realpath(common))
		}
	}
}

func TestGitCommonRootRejectsGitfileWithInvalidHEAD(t *testing.T) {
	tmp := t.TempDir()
	work := filepath.Join(tmp, "checkout")
	admin := filepath.Join(tmp, "metadata")
	if out, err := exec.Command("git", "init", "-q", "--separate-git-dir", admin, work).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(admin, "HEAD"), []byte("ordinary file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := GitCommonRoot(work); got != "" {
		t.Fatalf("gitfile pointing to invalid HEAD returned %q", got)
	}
}

func TestGitCommonRoot(t *testing.T) {
	tmp := t.TempDir()
	mainRepo := filepath.Join(tmp, "main-repo")
	initGitRepo(t, mainRepo)

	// Standard git repository
	if got := GitCommonRoot(mainRepo); got != Realpath(mainRepo) {
		t.Errorf("GitCommonRoot(mainRepo) = %q, want %q", got, Realpath(mainRepo))
	}

	// Worktree directory with .git file pointer
	wtDir := filepath.Join(tmp, "worktree-1")
	addGitWorktree(t, mainRepo, wtDir)

	if got := GitCommonRoot(wtDir); got != Realpath(mainRepo) {
		t.Errorf("GitCommonRoot(wtDir) = %q, want %q", got, Realpath(mainRepo))
	}

	// Subdirectory inside worktree
	subDir := filepath.Join(wtDir, "sub", "pkg")
	_ = os.MkdirAll(subDir, 0o755)
	if got := GitCommonRoot(subDir); got != Realpath(mainRepo) {
		t.Errorf("GitCommonRoot(subDir) = %q, want %q", got, Realpath(mainRepo))
	}

	// Non-git directory
	nonGit := filepath.Join(tmp, "non-git")
	_ = os.MkdirAll(nonGit, 0o755)
	if got := GitCommonRoot(nonGit); got != "" {
		t.Errorf("GitCommonRoot(nonGit) = %q, want empty string", got)
	}
}

func TestFindTranscriptDir_WorktreeFallback(t *testing.T) {
	tmp := t.TempDir()
	claudeProjects := filepath.Join(tmp, "projects")
	_ = os.MkdirAll(claudeProjects, 0o755)
	t.Setenv("CLAUDE_CONFIG_DIR", tmp)

	mainRepo := filepath.Join(tmp, "my-repo")
	initGitRepo(t, mainRepo)

	// Create main repo transcript
	mainTDir := filepath.Join(claudeProjects, "-my-repo")
	writeJSONL(t, filepath.Join(mainTDir, "session-1.jsonl"),
		`{"type":"summary","cwd":"`+mainRepo+`"}`,
		`{"type":"user","message":{"text":"hello"}}`,
	)

	// Create worktree
	wtDir := filepath.Join(tmp, "my-repo-feature-a")
	addGitWorktree(t, mainRepo, wtDir)

	// Calling FindTranscriptDir on wtDir should find mainTDir!
	got := FindTranscriptDir(wtDir)
	if got != mainTDir {
		t.Errorf("FindTranscriptDir(wtDir) = %q, want %q", got, mainTDir)
	}
}

func TestGitRoot(t *testing.T) {
	t.Run("regular git repository", func(t *testing.T) {
		tmp := t.TempDir()
		initGitRepo(t, tmp)
		sub := filepath.Join(tmp, "src", "pkg")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}

		got := GitRoot(sub)
		if Realpath(got) != Realpath(tmp) {
			t.Errorf("GitRoot(%q) = %q, want %q", sub, got, tmp)
		}
	})

	t.Run("git worktree with commondir", func(t *testing.T) {
		tmp := t.TempDir()
		mainRepo := filepath.Join(tmp, "repo")
		initGitRepo(t, mainRepo)
		wtDir := filepath.Join(tmp, "repo-wt1")
		addGitWorktree(t, mainRepo, wtDir)

		got := GitRoot(wtDir)
		if Realpath(got) != Realpath(mainRepo) {
			t.Errorf("GitRoot(%q) = %q, want %q", wtDir, got, mainRepo)
		}
	})

	t.Run("non-git directory returns empty", func(t *testing.T) {
		tmp := t.TempDir()
		got := GitRoot(tmp)
		if got != "" {
			t.Errorf("GitRoot(%q) = %q, want empty", tmp, got)
		}
		if gotEmpty := GitRoot(""); gotEmpty != "" {
			t.Errorf("GitRoot('') = %q, want empty", gotEmpty)
		}
	})
}

func TestDurableTombstonePath(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	got := DurableTombstonePath()
	want := filepath.Join(tmp, "rawclaw", ".deleted")
	if got != want {
		t.Errorf("DurableTombstonePath() = %q, want %q", got, want)
	}
}
