// Package paths holds transcript-directory discovery: the projects root,
// cwd→project-dir resolution (by matching the cwd recorded inside transcripts),
// contained-JSONL enumeration with symlink-out containment, and session-id
// resolution.
package paths

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// SessionHit is one result of ResolveSession: a top-level session whose id
// starts with the requested prefix. It carries the full session id, the working
// dir recorded in the transcript, and a friendly project label.
type SessionHit struct {
	SessionID string // full session id (the .jsonl stem == claude --resume id)
	Path      string // backing transcript file path
	CWD       string // working dir recorded in the transcript (may be "")
	Project   string // friendly project label
}

// ProjectsRoot returns the Claude Code projects root: $CLAUDE_CONFIG_DIR/projects
// if it exists, else ~/.claude/projects.
func ProjectsRoot() string {
	cc := os.Getenv("CLAUDE_CONFIG_DIR")
	if cc != "" {
		candidate := filepath.Join(cc, "projects")
		if isDir(candidate) {
			return candidate
		}
	}
	return ExpandHome("~/.claude/projects")
}

// ConfigDir returns the Claude Code config dir: $CLAUDE_CONFIG_DIR if set, else
// ~/.claude. Unlike ProjectsRoot, this never requires the dir to already exist —
// a writer (e.g. `rawclaw setup`, which creates settings.json and the hooks dir
// on a fresh machine) needs the resolved path before anything is on disk yet.
func ConfigDir() string {
	if cc := os.Getenv("CLAUDE_CONFIG_DIR"); cc != "" {
		return cc
	}
	return ExpandHome("~/.claude")
}

func rawclawDataDir(subdir string) string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "rawclaw", subdir)
	}
	// Lifted from rjarry/aerc lib/xdg/xdg.go L63-L65 (MIT)
	// @db342821ee09094c0919cb7d59f14ef98e5458d4: expand data home before joining relative paths.
	// rawclaw: inline the data local; retain our ExpandHome helper, namespace and subdir.
	return filepath.Join(ExpandHome("~/.local/share/rawclaw"), subdir)
}

// TranscriptsRoot is the durable home for rawclaw's OWN copy of every session
// it indexes — the transcript vault. It lives in the XDG DATA dir, NOT the
// disposable cache (which holds only rebuildable index dbs), because the vault
// is the truth the dbs are rebuilt FROM: deleting the cache must cost nothing.
// $XDG_DATA_HOME/rawclaw/transcripts, else ~/.local/share/rawclaw/transcripts.
// A vault file's mtime records when rawclaw last snapshotted that session,
// NOT when the session was last active: freshness comes from the live
// sources, which are re-indexed on every invoke.
func TranscriptsRoot() string {
	return rawclawDataDir("transcripts")
}

// CatalogDir is the durable home for rawclaw's session catalog: one flat
// directory under the rawclaw data home holding one entry per session id
// written at session birth. Honors $RAWCLAW_CATALOG_DIR if set, else
// $XDG_DATA_HOME/rawclaw/catalog (or ~/.local/share/rawclaw/catalog).
func CatalogDir() string {
	if c := os.Getenv("RAWCLAW_CATALOG_DIR"); c != "" {
		return c
	}
	return rawclawDataDir("catalog")
}

// TombstonePath returns the durable path for deleted session IDs:
// $XDG_DATA_HOME/rawclaw/.deleted, else ~/.local/share/rawclaw/.deleted.
func TombstonePath() string {
	return filepath.Join(rawclawDataDir(""), ".deleted")
}

// DurableTombstonePath returns the path to the persistent tombstone file in the
// durable vault: $XDG_DATA_HOME/rawclaw/.deleted or ~/.local/share/rawclaw/.deleted.
func DurableTombstonePath() string {
	return TombstonePath()
}

// GitRoot finds the canonical root repository directory for a path, following
// Git worktree pointers (.git file -> gitdir -> commondir) to the primary
// checkout. Returns "" if dir is not inside a git repository.
func GitRoot(dir string) string {
	return GitCommonRoot(dir)
}

// CatalogEntry is one entry in the durable session catalog.
type CatalogEntry struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path,omitempty"`
	CWD            string `json:"cwd,omitempty"`
	Source         string `json:"source,omitempty"`
}

// ReadCatalogEntry reads and parses a catalog entry from disk. Readers must
// tolerate unparseable entries (which serve as pure dedup markers).
func ReadCatalogEntry(path string) (CatalogEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return CatalogEntry{}, err
	}
	var e CatalogEntry
	if err := json.Unmarshal(b, &e); err != nil {
		return CatalogEntry{}, err
	}
	return e, nil
}

// WriteCatalogEntry writes a catalog entry to dir/<session_id> atomically.
func WriteCatalogEntry(catalogDir string, entry CatalogEntry) error {
	cleanSessionID := filepath.Clean(entry.SessionID)
	isDot := cleanSessionID == "."
	isClean := cleanSessionID == entry.SessionID
	isFlat := filepath.Base(cleanSessionID) == cleanSessionID
	isLocal := filepath.IsLocal(cleanSessionID)
	if isDot || !isClean || !isFlat || !isLocal {
		return fmt.Errorf("invalid session id: %q", entry.SessionID)
	}
	if err := os.MkdirAll(catalogDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(catalogDir, entry.SessionID)
	tmp := filepath.Join(catalogDir, fmt.Sprintf(".tmp.%s.%d", entry.SessionID, os.Getpid()))
	defer func() { _ = os.Remove(tmp) }()
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	// fsync before rename: without it, os.Rename can make the temp file's
	// NAME durable while its CONTENT is still only in the page cache, so a
	// crash between write and rename can leave target as a 0-byte or
	// truncated file instead of the old or new content.
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// FindTranscriptDir resolves the projects subdir for `cwd` by matching the cwd
// recorded inside transcripts (authoritative), falling back to path encoding.
// Returns "" if none found.
//
// Discovery is location-based only: the known projects root and the cwds its
// transcripts record. A directory that merely holds loose *.jsonl files is NOT
// treated as a transcripts dir here — that fallback once let a bare run from a
// folder like /tmp index the folder itself into the cache. Arbitrary-folder
// indexing is the explicit --dir opt-in: FindTranscriptDirExplicit.
func FindTranscriptDir(cwd string) string {
	target := Realpath(ExpandHome(cwd))
	root := ProjectsRoot()

	// Footgun guard: if the caller already passed a transcripts dir (a child of
	// projects/), use it verbatim — don't re-encode an already-encoded path
	// into nothing.
	if isDir(target) && Realpath(filepath.Dir(target)) == Realpath(root) {
		return target
	}

	if isDir(root) {
		entries, _ := filepath.Glob(filepath.Join(root, "*"))
		slices.Sort(entries)
		for _, d := range entries {
			if !isDir(d) {
				continue
			}
			if TranscriptDirHasCWD(d, func(cwd string) bool { return Realpath(cwd) == target }) {
				return d
			}
		}

		cand := filepath.Join(root, encodePath(target))
		if isDir(cand) {
			return cand
		}

		// Worktree fallback: if this working dir has no transcripts of its own,
		// resolve its parent repository root if it is a Git worktree.
		if gitRoot := GitCommonRoot(target); gitRoot != "" && gitRoot != target {
			for _, d := range entries {
				if !isDir(d) {
					continue
				}
				if TranscriptDirHasCWD(d, func(cwd string) bool { return Realpath(cwd) == gitRoot }) {
					return d
				}
			}
			candGit := filepath.Join(root, encodePath(gitRoot))
			if isDir(candGit) {
				return candGit
			}
		}
	}

	return ""
}

// TranscriptDirHasCWD reports whether any top-level transcript records a
// working directory accepted by match.
func TranscriptDirHasCWD(tdir string, match func(string) bool) bool {
	files, _ := filepath.Glob(filepath.Join(tdir, "*.jsonl"))
	slices.Sort(files)
	for _, f := range files {
		if cwd := firstCWD(f); cwd != "" && match(cwd) {
			return true
		}
	}
	return false
}

// GitCommonRoot returns the root directory of the repository enclosing dir,
// resolving Git worktree pointers (where .git is a file containing "gitdir: ...")
// to the parent repository root. Returns "" if dir is not inside a git repo.
func GitCommonRoot(dir string) string {
	root, _ := gitRoots(dir)
	return root
}

// GitCommonDir returns the physical Git storage directory shared by all
// worktrees of the repository enclosing dir, or "" outside a repository.
// Lifted from RidgetopAi/backstory internal/project/git.go L24-L37.
// rawclaw: return the validated physical common path from the existing marker walk.
func GitCommonDir(dir string) string {
	_, common := gitRoots(dir)
	if common == "" {
		return ""
	}
	return Realpath(common)
}

func gitRoots(dir string) (string, string) {
	if dir == "" {
		return "", ""
	}
	dir = Realpath(ExpandHome(dir))
	curr := dir
	for {
		gitPath := filepath.Join(curr, ".git")
		fi, err := os.Stat(gitPath)
		if err == nil {
			root, common := gitMarkerRoots(curr, gitPath, fi.IsDir())
			if root != "" || !fi.IsDir() {
				return root, common
			}
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}
	return "", ""
}

// Mistral Vibe checks .git/HEAD before grouping an ancestor. Git also
// recognizes a HEAD symlink to an unborn refs/ branch.
func hasGitHEAD(gitDir string) bool {
	path := filepath.Join(gitDir, "HEAD")
	head, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if head.Mode()&os.ModeSymlink != 0 {
		target, _ := os.Readlink(path)
		return strings.HasPrefix(target, "refs/")
	}
	if !head.Mode().IsRegular() {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	// Git examines at most 255 bytes when recognizing a HEAD reference.
	data, err := io.ReadAll(io.LimitReader(file, 255))
	if err != nil {
		return false
	}
	text := strings.TrimRight(string(data), "\r\n")
	if ref, ok := strings.CutPrefix(text, "ref:"); ok {
		return strings.HasPrefix(strings.TrimLeft(ref, " \t\n\v\f\r"), "refs/")
	}
	// go-git accepts both SHA-1 and SHA-256 detached HEADs.
	switch len(text) {
	case 40, 64:
		_, err := hex.DecodeString(text)
		return err == nil
	}
	return false
}

// A directory marker belongs to its checkout even when commondir moves
// its objects and refs elsewhere. Linked worktree pointers share a root.
func gitMarkerRoots(worktree, gitDir string, directory bool) (string, string) {
	if !directory {
		target, err := readGitPath(gitDir, "gitdir: ")
		if err != nil {
			return "", ""
		}
		gitDir = target
	}
	if !hasGitHEAD(gitDir) {
		return "", ""
	}
	common, err := readGitPath(filepath.Join(gitDir, "commondir"), "")
	switch {
	case os.IsNotExist(err):
		common = gitDir
	case err != nil:
		return "", ""
	case !directory:
		worktree = common
		if filepath.Base(common) == ".git" {
			worktree = filepath.Dir(common)
		}
	}
	if !isDir(filepath.Join(common, "objects")) || !isDir(filepath.Join(common, "refs")) {
		return "", ""
	}
	return worktree, common
}

// Gitoxide's path files preserve spaces and strip only the terminating CR/LF.
func readGitPath(file, prefix string) (string, error) {
	info, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 64*1024 {
		return "", os.ErrInvalid
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	path, ok := strings.CutPrefix(strings.TrimRight(string(data), "\r\n"), prefix)
	if !ok || path == "" {
		return "", os.ErrInvalid
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(file), path)
	}
	return Realpath(path), nil
}

// FindTranscriptDirExplicit resolves `dir` like FindTranscriptDir, additionally
// accepting ANY directory that directly holds *.jsonl files. This is the
// explicit --dir opt-in for indexing an arbitrary transcript folder; the
// ordinary resolution runs first, so a working dir that happens to carry stray
// .jsonl data files still resolves to its recorded transcripts dir.
func FindTranscriptDirExplicit(dir string) string {
	if td := FindTranscriptDir(dir); td != "" {
		return td
	}
	target := Realpath(ExpandHome(dir))
	if isDir(target) {
		if hits, _ := filepath.Glob(filepath.Join(target, "*.jsonl")); len(hits) > 0 {
			return target
		}
	}
	return ""
}

// ContainedJSONL returns the recursive *.jsonl under transcriptDir, EXCLUDING
// any whose realpath escapes the root (symlink-out containment).
func ContainedJSONL(transcriptDir string) []string {
	rootRP := strings.TrimRight(Realpath(transcriptDir), string(os.PathSeparator))
	out := []string{}

	matches := globRecursiveJSONL(transcriptDir)
	for _, f := range matches {
		if ContainedRealpath(rootRP, f) != "" {
			out = append(out, f)
		}
	}
	return out
}

// ContainedRealpath returns the physical path inside a resolved transcript root,
// or the empty string when the path escapes it.
func ContainedRealpath(rootRP, path string) string {
	rp := Realpath(path)
	rel, err := filepath.Rel(rootRP, rp)
	if err != nil {
		return ""
	}
	if rp == filepath.Join(rootRP, rel) && strings.HasPrefix(rp, rootRP+string(os.PathSeparator)) {
		return rp
	}
	return ""
}

// ProjectLabel returns a friendly project name = basename of the cwd recorded
// in a transcript, else the encoded dir basename.
func ProjectLabel(tdir string) string {
	enc := filepath.Base(filepath.Clean(tdir))
	if rec := DirCWD(tdir); rec != "" {
		// basename of the recorded cwd (trailing slash stripped), else enc.
		if base := baseName(strings.TrimRight(rec, "/")); base != "" {
			return base
		}
	}
	return enc
}

// DirCWD returns the working directory this project dir's transcripts record,
// or "" when none does. It samples ONE top-level transcript because a project
// dir maps 1:1 to a working directory by construction — the dir's name IS that
// path, encoded — so one sample answers for every session in the dir.
//
// Unlike ProjectCWD it never substitutes the directory's own name for a real
// path: a caller storing a cwd needs to tell "the sessions here ran in /x/y"
// apart from "nothing here records where it ran."
func DirCWD(tdir string) string {
	if f := firstTopLevelJSONL(tdir); f != "" {
		return firstCWD(f)
	}
	return ""
}

// ProjectDirOf returns the project dir a transcript file belongs to: the
// ancestor sitting directly under the projects root. Returns "" when the file
// is not under the projects root at all (an explicit --dir scope, or a source
// that shards by date rather than by project).
//
// The file's own parent directory is NOT the answer in general: subagent and
// workflow transcripts live in SUBDIRECTORIES of their project dir, so reading
// the parent labels them "subagents" or "wf_<id>" instead of the project they
// actually ran in. Resolution is lexical, so it still answers for a transcript
// that has since been purged from disk.
func ProjectDirOf(jsonlPath string) string {
	sep := string(os.PathSeparator)
	root := strings.TrimRight(Realpath(ProjectsRoot()), sep)
	dir := Realpath(filepath.Dir(jsonlPath))
	for {
		parent := filepath.Dir(dir)
		if strings.TrimRight(parent, sep) == root {
			return dir
		}
		if parent == dir { // reached the filesystem root without meeting it
			return ""
		}
		dir = parent
	}
}

// AllProjectDirs returns every project dir under the projects root that holds
// at least one top-level *.jsonl.
func AllProjectDirs() []string {
	root := ProjectsRoot()
	entries, _ := filepath.Glob(filepath.Join(root, "*"))
	slices.Sort(entries)

	out := []string{}
	for _, d := range entries {
		if !isDir(d) {
			continue
		}
		if hits, _ := filepath.Glob(filepath.Join(d, "*.jsonl")); len(hits) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// ProjectCWD returns the working directory recorded in this project's
// transcripts (for path filtering), falling back to the encoded dir name.
func ProjectCWD(tdir string) string {
	if c := DirCWD(tdir); c != "" {
		return c
	}
	return filepath.Base(filepath.Clean(tdir))
}

// ResolveSession finds the TOP-LEVEL session(s) whose id starts with `prefix`
// (the 8-char label printed in search output). Subagent threads are skipped.
// It checks the durable session catalog first for O(1) direct or flat-dir prefix
// resolution, falling back to project-dir stem resolution if the catalog misses.
func ResolveSession(prefix string) []SessionHit {
	if hits := resolveSessionCatalog(prefix); len(hits) > 0 {
		return hits
	}
	return resolveSessionStem(prefix)
}

func resolveSessionCatalog(prefix string) []SessionHit {
	catDir := CatalogDir()
	if catDir == "" {
		return nil
	}

	// 1. Direct O(1) lookup if prefix is an exact session id / file name.
	if prefix != "" && !strings.ContainsRune(prefix, os.PathSeparator) && !strings.ContainsRune(prefix, '/') {
		exactPath := filepath.Join(catDir, prefix)
		if entry, err := ReadCatalogEntry(exactPath); err == nil {
			if hit, ok := validateCatalogHit(entry, prefix); ok {
				return []SessionHit{hit}
			}
		}
	}

	// 2. Prefix scan: readdir the flat catalog directory.
	entries, err := os.ReadDir(catDir)
	if err != nil {
		return nil
	}

	var hits []SessionHit
	for _, de := range entries {
		if de.IsDir() || strings.HasPrefix(de.Name(), ".") {
			continue
		}
		if !strings.HasPrefix(de.Name(), prefix) {
			continue
		}
		entryPath := filepath.Join(catDir, de.Name())
		entry, err := ReadCatalogEntry(entryPath)
		if err != nil {
			continue
		}
		if hit, ok := validateCatalogHit(entry, prefix); ok {
			hits = append(hits, hit)
		}
	}
	return hits
}

func validateCatalogHit(entry CatalogEntry, prefix string) (SessionHit, bool) {
	if entry.SessionID == "" || !strings.HasPrefix(entry.SessionID, prefix) {
		return SessionHit{}, false
	}
	if entry.TranscriptPath == "" {
		return SessionHit{}, false
	}
	fi, err := os.Stat(entry.TranscriptPath)
	if err != nil || fi.IsDir() {
		return SessionHit{}, false
	}
	return sessionHitFromCatalog(entry), true
}

func sessionHitFromCatalog(entry CatalogEntry) SessionHit {
	cwd := entry.CWD
	if cwd == "" {
		cwd = firstCWD(entry.TranscriptPath)
	}
	var proj string
	if pdir := ProjectDirOf(entry.TranscriptPath); pdir != "" {
		proj = ProjectLabel(pdir)
	} else if cwd != "" {
		if base := baseName(strings.TrimRight(cwd, "/")); base != "" {
			proj = base
		} else {
			proj = cwd
		}
	}
	if proj == "" {
		proj = ProjectLabel(filepath.Dir(entry.TranscriptPath))
	}
	return SessionHit{
		SessionID: entry.SessionID,
		Path:      entry.TranscriptPath,
		CWD:       cwd,
		Project:   proj,
	}
}

func resolveSessionStem(prefix string) []SessionHit {
	hits := []SessionHit{}
	for _, d := range AllProjectDirs() {
		files, _ := filepath.Glob(filepath.Join(d, "*.jsonl")) // top-level only (no subagents/ recursion)
		slices.Sort(files)
		for _, f := range files {
			stem := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			if strings.HasPrefix(stem, prefix) {
				hits = append(hits, SessionHit{
					SessionID: stem,
					Path:      f,
					CWD:       firstCWD(f),
					Project:   ProjectLabel(d),
				})
			}
		}
	}
	return hits
}

// FileCWD returns the working directory a single transcript file records, or ""
// when the file is unreadable or records none. It is firstCWD's exported form:
// the scope helpers above answer "what cwd does this PROJECT DIR have", while a
// per-session backfill needs the cwd of one named file.
func FileCWD(jsonlPath string) string { return firstCWD(jsonlPath) }

// LineCWD returns the working dir one transcript line records — top level, else
// nested under "message" — or "" when it records none.
func LineCWD(o map[string]any) string {
	if cwd, ok := o["cwd"].(string); ok && cwd != "" {
		return cwd
	}
	if msg, ok := o["message"].(map[string]any); ok {
		if cwd, ok := msg["cwd"].(string); ok && cwd != "" {
			return cwd
		}
	}
	return ""
}

// firstCWD reads jsonlPath line by line and returns the first non-empty string
// `cwd` (top-level, else nested under "message"). Returns "" on any failure.
func firstCWD(jsonlPath string) string {
	cwd, _ := ReadFileCWD(jsonlPath)
	return cwd
}

// ReadFileCWD returns the first recorded directory, or an empty string at EOF.
// Callers caching the result can distinguish an unreadable file from an empty one.
func ReadFileCWD(jsonlPath string) (string, error) {
	f, err := os.Open(jsonlPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// ReadBytes also delivers the final unterminated record and is not
	// limited by Scanner's maximum token size.
	reader := bufio.NewReader(f)
	for {
		line, readErr := reader.ReadBytes('\n')
		var o map[string]any
		// JSON permits Unicode escapes even in a field name.
		possibleCWD := bytes.Contains(line, []byte(`"cwd"`)) || bytes.Contains(line, []byte(`\u`))
		if len(line) > 0 && possibleCWD && json.Unmarshal(line, &o) == nil {
			if cwd := LineCWD(o); cwd != "" {
				return cwd, nil
			}
		}
		if readErr == io.EOF {
			return "", nil
		}
		if readErr != nil {
			return "", readErr
		}
	}
}

// firstTopLevelJSONL returns the first (sorted) top-level *.jsonl in tdir, or
// "". Used by project_label / project_cwd to sample one transcript.
func firstTopLevelJSONL(tdir string) string {
	files, _ := filepath.Glob(filepath.Join(tdir, "*.jsonl"))
	if len(files) == 0 {
		return ""
	}
	slices.Sort(files)
	return files[0]
}

// globRecursiveJSONL returns every *.jsonl at any depth under root (including
// directly in root). Symlinked directories are NOT followed (filepath.WalkDir
// does not descend symlinks).
func globRecursiveJSONL(root string) []string {
	out := []string{}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries, keep walking
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".jsonl") {
			out = append(out, path)
		}
		return nil
	})
	slices.Sort(out)
	return out
}

// encodePath is Claude Code's project-dir encoding: every "/" and "." becomes
// "-".
func encodePath(p string) string {
	return strings.NewReplacer("/", "-", ".", "-").Replace(p)
}

// baseName returns the substring after the final "/" with NO normalization.
// Unlike filepath.Base it returns "" for "" and for a trailing-slash path, and
// never collapses to ".".
func baseName(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// isDir reports whether path exists and is a directory (symlinks followed via
// os.Stat).
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ExpandHome replaces a leading "~" with the user's home directory, handling
// the "~" and "~/..." forms. Other forms are returned unchanged (we never see
// "~user" here).
func ExpandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path // leave it untouched when HOME is unknown
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/"))
}

// Realpath canonicalizes a path, resolving symlinks for the components that
// exist and lexically normalizing the rest.
// It never errors — a path that does not exist is returned cleaned/absolute.
// filepath.EvalSymlinks errors on missing components, so we resolve the longest
// existing prefix and re-append the non-existent tail.
func Realpath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = filepath.Clean(path)
	}

	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}

	// Walk up to the longest existing prefix, EvalSymlinks it, re-append the tail.
	tail := []string{}
	cur := abs
	for {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			parts := append([]string{resolved}, tail...)
			return filepath.Join(parts...)
		}
		parent := filepath.Dir(cur)
		if parent == cur { // reached the root, nothing resolved
			return abs
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
	}
}
