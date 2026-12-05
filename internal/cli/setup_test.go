package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MoonCaves/rawclaw/internal/paths"
)

func TestPrimeScripts_RenderedBytesMatchBaseline(t *testing.T) {
	for _, tc := range []struct {
		name string
		tmpl string
		want string
	}{
		// policy: 2026-12-05 measured rendered bytes; see docs/design/hook-catalog-private-serializer.md
		{name: "claude", tmpl: rawclawPrimeScript, want: "2fb3b76e13b20525a3e68e4017621fde852769fdc4746a72cc54ded4ad6bffe9"},
		// policy: 2026-12-05 measured rendered bytes; see docs/design/hook-catalog-private-serializer.md
		{name: "codex", tmpl: rawclawCodexPrimeScript, want: "5f3a7b260d7ddc3cc5f5f111755654667c55b1731dc85fce2d922cf3bf9b1c46"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := sha256.Sum256([]byte(renderHookScript(tc.tmpl, "'/usr/local/bin/rawclaw'")))
			if fmt.Sprintf("%x", got) != tc.want {
				t.Fatalf("rendered script hash = %x, want %s", got, tc.want)
			}
		})
	}
}

// TestReadJSONFileToleratesLineCommentsAndTrailingCommas: settings files in
// the wild carry JSONC-isms — a `//` line comment outside any string, plus
// trailing commas before both a `]` and a `}`, must parse — and a `//`-looking
// substring INSIDE a string value must survive untouched (proving the
// scanner tracks string state rather than blindly stripping `//`).
func TestReadJSONFileToleratesLineCommentsAndTrailingCommas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	fixture := `{ // keep this comment outside strings
  "hooks": {"SessionStart": [{"command": "echo // not a comment"},],},}`
	if err := os.WriteFile(path, []byte(fixture), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	data, err := readJSONFile(path)
	if err != nil {
		t.Fatalf("readJSONFile: %v", err)
	}

	hooks, ok := data["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("hooks missing or wrong type: %#v", data["hooks"])
	}
	arr, ok := hooks["SessionStart"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("SessionStart = %#v, want one entry", hooks["SessionStart"])
	}
	entry, ok := arr[0].(map[string]any)
	if !ok {
		t.Fatalf("entry = %#v, want map", arr[0])
	}
	if got := entry["command"]; got != "echo // not a comment" {
		t.Errorf("in-string comment marker was stripped: got %q", got)
	}
}

// TestReadJSONFileMissingReturnsEmptyMap: a fresh machine with no settings.json
// yet must read as an empty map, not an error — nothing to merge into yet is
// the normal first-run state, not a failure.
func TestReadJSONFileMissingReturnsEmptyMap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "does-not-exist.json")

	data, err := readJSONFile(path)
	if err != nil {
		t.Fatalf("readJSONFile on missing file: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("want empty map for missing file, got %#v", data)
	}
}

// TestWriteJSONFileAtomic: a write leaves the final content readable at path
// and cleans up its `.tmp` sibling (rename, not copy-then-leave-behind).
func TestWriteJSONFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "settings.json")
	data := map[string]any{"hello": "world"}

	if err := writeJSONFile(path, data); err != nil {
		t.Fatalf("writeJSONFile: %v", err)
	}

	got, err := readJSONFile(path)
	if err != nil {
		t.Fatalf("readJSONFile after write: %v", err)
	}
	if got["hello"] != "world" {
		t.Errorf("got %#v, want hello=world", got)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf(".tmp sibling should be gone after rename, stat err=%v", err)
	}
}

// TestContainsRawclaw covers the marker match across nested shapes, and the
// negative case (a foreign entry with no rawclaw substring anywhere).
func TestContainsRawclaw(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want bool
	}{
		{"bare string match", "/home/user/.claude/hooks/rawclaw/prime.sh", true},
		{"bare string no match", "/home/user/.claude/hooks/othertool/prime.sh", false},
		{
			"nested in map",
			map[string]any{"command": "/x/hooks/rawclaw/prime.sh"},
			true,
		},
		{
			"nested in array of maps",
			[]any{map[string]any{"type": "command", "command": "/x/hooks/rawclaw/prime.sh"}},
			true,
		},
		{
			"foreign entry, no match",
			map[string]any{"hooks": []any{
				map[string]any{"type": "command", "command": "/x/hooks/othertool/prime.sh"},
			}},
			false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := containsRawclaw(tc.in); got != tc.want {
				t.Errorf("containsRawclaw(%#v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

// TestAddRawclawHookReplacesExistingRawclawEntry: seed SessionStart
// with a stale rawclaw entry (an old script path) plus a foreign custom
// entry, then call addRawclawSessionStartHook — the stale rawclaw row must be
// replaced (not duplicated), and the foreign entry must be untouched
// (identity-equal, not just "looks similar").
func TestAddRawclawHookReplacesExistingRawclawEntry(t *testing.T) {
	foreign := map[string]any{
		"hooks": []any{
			map[string]any{"type": "command", "command": "/foreign/tool/hook.sh"},
		},
	}
	stale := map[string]any{
		"hooks": []any{
			map[string]any{"type": "command", "command": "/old/path/hooks/rawclaw/prime.sh"},
		},
	}
	data := map[string]any{
		"hooks": map[string]any{
			"SessionStart": []any{stale, foreign},
		},
	}

	addRawclawHooks(data, map[string]string{"SessionStart": "/new/path/hooks/rawclaw/prime.sh"})

	hooks := data["hooks"].(map[string]any)
	arr := hooks["SessionStart"].([]any)
	if len(arr) != 2 {
		t.Fatalf("SessionStart has %d entries, want 2 (foreign kept + one fresh rawclaw): %#v", len(arr), arr)
	}

	var sawForeign, sawFreshRawclaw bool
	newCount := 0
	for _, e := range arr {
		if containsRawclaw(e) {
			newCount++
			m := e.(map[string]any)
			cmdArr := m["hooks"].([]any)
			cmdEntry := cmdArr[0].(map[string]any)
			if cmdEntry["command"] == "/new/path/hooks/rawclaw/prime.sh" {
				sawFreshRawclaw = true
			}
		} else {
			sawForeign = true
			m := e.(map[string]any)
			cmdArr := m["hooks"].([]any)
			cmdEntry := cmdArr[0].(map[string]any)
			if cmdEntry["command"] != "/foreign/tool/hook.sh" {
				t.Errorf("foreign entry mutated: %#v", e)
			}
		}
	}
	if newCount != 1 {
		t.Errorf("want exactly 1 rawclaw entry after replace, got %d", newCount)
	}
	if !sawFreshRawclaw {
		t.Errorf("want the fresh scriptPath present, arr=%#v", arr)
	}
	if !sawForeign {
		t.Errorf("foreign entry was dropped, arr=%#v", arr)
	}
}

// TestAddRawclawHookIdempotentSecondCall: calling addRawclawHooks
// twice with the same scriptPath must still leave exactly one rawclaw entry —
// the re-run story the CLI-level idempotency test also covers, isolated here
// at the merge-engine seam.
func TestAddRawclawHookIdempotentSecondCall(t *testing.T) {
	data := map[string]any{}
	addRawclawHooks(data, map[string]string{"SessionStart": "/x/hooks/rawclaw/prime.sh"})
	addRawclawHooks(data, map[string]string{"SessionStart": "/x/hooks/rawclaw/prime.sh"})

	hooks := data["hooks"].(map[string]any)
	arr := hooks["SessionStart"].([]any)
	if len(arr) != 1 {
		t.Fatalf("want exactly 1 entry after two calls, got %d: %#v", len(arr), arr)
	}
}

// TestInstallRawclawHook_RegistersUserPromptSubmit verifies that installRawclawHook
// registers SessionStart, Stop, and UserPromptSubmit in Claude Code settings.json.
func TestInstallRawclawHook_RegistersUserPromptSubmit(t *testing.T) {
	dir := t.TempDir()
	if err := installRawclawHook(dir); err != nil {
		t.Fatalf("installRawclawHook: %v", err)
	}

	scriptPath := hookScriptPath(dir)
	if _, err := os.Stat(scriptPath); err != nil {
		t.Fatalf("hook script missing: %v", err)
	}

	data, err := readJSONFile(settingsPath(dir))
	if err != nil {
		t.Fatalf("readJSONFile(settings.json): %v", err)
	}
	hooks, ok := data["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("hooks missing or wrong type: %#v", data["hooks"])
	}

	for _, event := range []string{"SessionStart", "Stop", "UserPromptSubmit"} {
		arr, ok := hooks[event].([]any)
		if !ok || len(arr) != 1 {
			t.Fatalf("%s = %#v, want one entry", event, hooks[event])
		}
		if !containsRawclaw(arr[0]) {
			t.Errorf("%s entry does not carry the rawclaw marker: %#v", event, arr[0])
		}
	}
}

// TestInstallRawclawCodexHookWritesHooksJSON verifies the Codex target reuses
// the same merge engine and script as Claude Code — same
// installRawclawHookAt seam, same SessionStart shape — writing to hooks.json
// instead of settings.json. Also locks the rule that install must never write a
// Codex `[features]` flag (no feature-flag writes, no auto-trust).
func TestInstallRawclawCodexHookWritesHooksJSON(t *testing.T) {
	dir := t.TempDir()
	if err := installRawclawCodexHook(dir); err != nil {
		t.Fatalf("installRawclawCodexHook: %v", err)
	}

	scriptPath := hookScriptPath(dir)
	if _, err := os.Stat(scriptPath); err != nil {
		t.Fatalf("hook script missing: %v", err)
	}

	data, err := readJSONFile(codexHooksPath(dir))
	if err != nil {
		t.Fatalf("readJSONFile(hooks.json): %v", err)
	}
	if _, hasFeatures := data["features"]; hasFeatures {
		t.Errorf("installRawclawCodexHook must not write a [features] flag, got %#v", data["features"])
	}
	hooks, ok := data["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("hooks missing or wrong type: %#v", data["hooks"])
	}
	arr, ok := hooks["SessionStart"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("SessionStart = %#v, want one entry", hooks["SessionStart"])
	}
	if !containsRawclaw(arr[0]) {
		t.Errorf("entry does not carry the rawclaw marker: %#v", arr[0])
	}
}

// TestRemoveRawclawHooksDropsEmptyEventAndHooksKey: when a rawclaw entry is
// the ONLY thing in an event array, removing it must drop that event key
// entirely; when it's the only event, the whole "hooks" key is dropped too —
// no empty husks left behind, and the exact shape --eject depends on.
func TestRemoveRawclawHooksDropsEmptyEventAndHooksKey(t *testing.T) {
	data := map[string]any{
		"other_setting": true,
		"hooks": map[string]any{
			"SessionStart": []any{
				map[string]any{"hooks": []any{
					map[string]any{"type": "command", "command": "/x/hooks/rawclaw/prime.sh"},
				}},
			},
		},
	}

	removeRawclawHooks(data)

	if _, ok := data["hooks"]; ok {
		t.Errorf("hooks key should be fully removed, got %#v", data["hooks"])
	}
	if data["other_setting"] != true {
		t.Errorf("unrelated top-level key was disturbed: %#v", data)
	}
}

// TestScopeConfigDirGlobalDefault: with project=false, scopeConfigDir must
// return globalDir verbatim, never touching cwd — the global default.
func TestScopeConfigDirGlobalDefault(t *testing.T) {
	got, err := scopeConfigDir(false, "/global/.claude", ".claude")
	if err != nil {
		t.Fatalf("scopeConfigDir: %v", err)
	}
	if got != "/global/.claude" {
		t.Errorf("scopeConfigDir(false, ...) = %q, want the global dir untouched", got)
	}
}

// TestScopeConfigDirProjectOptIn: with project=true, scopeConfigDir must
// resolve to cwd joined with base, ignoring globalDir entirely — the
// --project narrowing opt-in.
func TestScopeConfigDirProjectOptIn(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	got, err := scopeConfigDir(true, "/global/.claude", ".claude")
	if err != nil {
		t.Fatalf("scopeConfigDir: %v", err)
	}
	want := filepath.Join(dir, ".claude")
	if got != want {
		t.Errorf("scopeConfigDir(true, ...) = %q, want %q", got, want)
	}
}

// TestProjectConfigDirUsesBase proves projectConfigDir is parameterized on
// base rather than hardcoded to ".claude" — the seam a future Codex slice
// reuses with ".codex" instead of forking its own resolver.
func TestProjectConfigDirUsesBase(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	got, err := projectConfigDir(".codex")
	if err != nil {
		t.Fatalf("projectConfigDir: %v", err)
	}
	want := filepath.Join(dir, ".codex")
	if got != want {
		t.Errorf("projectConfigDir(\".codex\") = %q, want %q", got, want)
	}
}

// TestMaybePrintProjectTrustWarning covers every target/scope combination:
// the warning is Codex-only AND project-scope-only — the
// Claude Code target must never print it, in any scope, proving the call is
// a safe unconditional no-op everywhere except a project-scoped Codex wire.
func TestMaybePrintProjectTrustWarning(t *testing.T) {
	tests := []struct {
		name    string
		target  setupTarget
		project bool
		want    bool
	}{
		{"claude-code, global", targetClaudeCode, false, false},
		{"claude-code, project", targetClaudeCode, true, false},
		{"codex, global", targetCodex, false, false},
		{"codex, project", targetCodex, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			maybePrintProjectTrustWarning(&buf, tc.target, tc.project)
			got := buf.Len() > 0
			if got != tc.want {
				t.Errorf("maybePrintProjectTrustWarning(target=%s, project=%v) printed=%v, want %v; output=%q",
					tc.target, tc.project, got, tc.want, buf.String())
			}
		})
	}
}

// TestRemoveRawclawHooksSparesForeignRawclawNamedPath: a sibling tool whose
// command merely lives under a rawclaw-named directory is NOT ours — the
// identity marker must match the installed script's path suffix, not the bare
// word. Repro'd live before the fix: the loose marker deleted this entry.
func TestRemoveRawclawHooksSparesForeignRawclawNamedPath(t *testing.T) {
	data := map[string]any{
		"hooks": map[string]any{
			"SessionStart": []any{
				map[string]any{
					"hooks": []any{
						map[string]any{"type": "command", "command": "/home/me/rawclaw-notes/hooks/other-tool.sh"},
					},
				},
			},
		},
	}
	if err := addRawclawHooks(data, map[string]string{"SessionStart": "/cfg/hooks/rawclaw/prime.sh"}); err != nil {
		t.Fatalf("add: %v", err)
	}
	arr := data["hooks"].(map[string]any)["SessionStart"].([]any)
	if len(arr) != 2 {
		t.Fatalf("want foreign entry + rawclaw entry (2), got %d: %#v", len(arr), arr)
	}
	var foreign int
	for _, e := range arr {
		if !containsRawclaw(e) {
			foreign++
		}
	}
	if foreign != 1 {
		t.Errorf("foreign rawclaw-named-path entry was treated as ours (foreign=%d)", foreign)
	}
}

// TestAddRawclawHookRefusesOffShapeSessionStart: legal JSON with SessionStart
// holding a non-array must be refused, never silently clobbered.
func TestAddRawclawHookRefusesOffShapeSessionStart(t *testing.T) {
	data := map[string]any{
		"hooks": map[string]any{
			"SessionStart": map[string]any{"weird": true},
		},
	}
	if err := addRawclawHooks(data, map[string]string{"SessionStart": "/cfg/hooks/rawclaw/prime.sh"}); err == nil {
		t.Fatal("want an error on off-shape SessionStart, got nil (silent clobber)")
	}
	if _, ok := data["hooks"].(map[string]any)["SessionStart"].(map[string]any); !ok {
		t.Errorf("off-shape value was mutated despite the refusal")
	}
}

// TestStripJSON5TrailingCommaBeforeComment: a trailing comma separated from
// its closing bracket by a `//` comment must still be stripped.
func TestStripJSON5TrailingCommaBeforeComment(t *testing.T) {
	in := "{\n  \"a\": [1, // note\n  ],\n}\n"
	var out map[string]any
	if err := json.Unmarshal([]byte(stripJSON5(in)), &out); err != nil {
		t.Fatalf("stripJSON5 left invalid JSON: %v\nstripped: %q", err, stripJSON5(in))
	}
}

// TestRemoveIfEmptyDeletesOnlyWhenEmpty: an empty dir is removed; a dir
// holding a sibling file is left standing; a missing dir is a silent no-op —
// the whole safety story eject's directory cascade depends on.
func TestRemoveIfEmptyDeletesOnlyWhenEmpty(t *testing.T) {
	root := t.TempDir()

	empty := filepath.Join(root, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatalf("mkdir empty: %v", err)
	}
	removeIfEmpty(empty)
	if _, err := os.Stat(empty); !os.IsNotExist(err) {
		t.Errorf("empty dir should be gone, stat err=%v", err)
	}

	nonEmpty := filepath.Join(root, "non-empty")
	if err := os.Mkdir(nonEmpty, 0o755); err != nil {
		t.Fatalf("mkdir non-empty: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nonEmpty, "sibling.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatalf("write sibling file: %v", err)
	}
	removeIfEmpty(nonEmpty)
	if _, err := os.Stat(nonEmpty); err != nil {
		t.Errorf("non-empty dir should survive, stat err=%v", err)
	}

	// Missing dir: must not panic or error.
	removeIfEmpty(filepath.Join(root, "does-not-exist"))
}

// TestWriteOrRemoveConfigFileDeletesWhenEmpty: an empty data map removes the
// file (missing is fine too); a non-empty map is written normally.
func TestWriteOrRemoveConfigFileDeletesWhenEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	if err := writeJSONFile(path, map[string]any{"other_setting": true}); err != nil {
		t.Fatalf("seed file: %v", err)
	}

	if err := writeOrRemoveConfigFile(path, map[string]any{}); err != nil {
		t.Fatalf("writeOrRemoveConfigFile(empty): %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("file should be removed when data is empty, stat err=%v", err)
	}

	// Removing an already-missing file must not error.
	if err := writeOrRemoveConfigFile(path, map[string]any{}); err != nil {
		t.Errorf("writeOrRemoveConfigFile on missing file: %v", err)
	}

	if err := writeOrRemoveConfigFile(path, map[string]any{"other_setting": true}); err != nil {
		t.Fatalf("writeOrRemoveConfigFile(non-empty): %v", err)
	}
	got, err := readJSONFile(path)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got["other_setting"] != true {
		t.Errorf("non-empty data should be written, got %#v", got)
	}
}

// TestEjectRawclawHookAtRawclawOnlyFileDeletesFileAndCascadesDirs: a config
// dir holding NOTHING but rawclaw's own script and entry must end up with the
// script gone, the config file deleted (nothing else was in it), and every
// directory cascaded away including configDir itself — no sibling content
// anywhere means nothing survives to keep any of it around.
func TestEjectRawclawHookAtRawclawOnlyFileDeletesFileAndCascadesDirs(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "cfg")
	if err := installRawclawHook(configDir); err != nil {
		t.Fatalf("installRawclawHook: %v", err)
	}

	out, err := ejectRawclawHook(configDir)
	if err != nil {
		t.Fatalf("ejectRawclawHook: %v", err)
	}
	if !out.scriptRemoved {
		t.Errorf("want scriptRemoved=true, got %#v", out)
	}
	if !out.entryRemoved {
		t.Errorf("want entryRemoved=true, got %#v", out)
	}
	if !out.fileDeleted {
		t.Errorf("want fileDeleted=true (rawclaw-only file), got %#v", out)
	}

	if _, serr := os.Stat(hookScriptPath(configDir)); !os.IsNotExist(serr) {
		t.Errorf("script should be gone, stat err=%v", serr)
	}
	if _, serr := os.Stat(settingsPath(configDir)); !os.IsNotExist(serr) {
		t.Errorf("settings.json should be deleted, stat err=%v", serr)
	}
	if _, serr := os.Stat(filepath.Join(configDir, "hooks")); !os.IsNotExist(serr) {
		t.Errorf("hooks dir should be cascaded away, stat err=%v", serr)
	}
	if _, serr := os.Stat(configDir); !os.IsNotExist(serr) {
		t.Errorf("configDir itself should be cascaded away once fully empty, stat err=%v", serr)
	}
}

// TestEjectRawclawHookAtKeepsSiblingOnlyFile: a config file holding a foreign
// entry alongside rawclaw's own must survive eject with the foreign entry
// intact and the file NOT deleted, even though rawclaw's own entry and script
// are both gone.
func TestEjectRawclawHookAtKeepsSiblingOnlyFile(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "cfg")
	seeded := seedForeignSessionStartHook(t, settingsPath(configDir))
	if err := installRawclawHook(configDir); err != nil {
		t.Fatalf("installRawclawHook: %v", err)
	}

	out, err := ejectRawclawHook(configDir)
	if err != nil {
		t.Fatalf("ejectRawclawHook: %v", err)
	}
	if !out.scriptRemoved || !out.entryRemoved {
		t.Errorf("want script and entry both removed, got %#v", out)
	}
	if out.fileDeleted {
		t.Errorf("sibling-holding file must not be deleted, got %#v", out)
	}

	if _, serr := os.Stat(settingsPath(configDir)); serr != nil {
		t.Errorf("settings.json should survive (sibling entry remains): %v", serr)
	}
	assertForeignEntryIntact(t, seeded, settingsPath(configDir))

	data, rerr := readJSONFile(settingsPath(configDir))
	if rerr != nil {
		t.Fatalf("read settings after eject: %v", rerr)
	}
	if containsRawclaw(data["hooks"]) {
		t.Errorf("rawclaw entry should be gone, got %#v", data["hooks"])
	}
	if _, serr := os.Stat(hookScriptPath(configDir)); !os.IsNotExist(serr) {
		t.Errorf("script should be gone, stat err=%v", serr)
	}
}

// TestEjectRawclawHookAtNothingInstalledIsCleanNoOp: ejecting a configDir that
// was never installed into must return a nothing-to-report outcome, create
// nothing, and error on nothing.
func TestEjectRawclawHookAtNothingInstalledIsCleanNoOp(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "cfg")

	out, err := ejectRawclawHook(configDir)
	if err != nil {
		t.Fatalf("ejectRawclawHook on virgin dir: %v", err)
	}
	if out.didAnything() {
		t.Errorf("want a clean no-op, got %#v", out)
	}
	if _, serr := os.Stat(configDir); !os.IsNotExist(serr) {
		t.Errorf("eject must not create configDir for a target that was never installed, stat err=%v", serr)
	}
}

// TestEjectKeepsConfigFileWithNonHookKeys: a config whose only other content
// is non-hook top-level keys (e.g. a model preference) must survive eject with
// those keys intact — eject deletes the file only when truly nothing remains.
func TestEjectKeepsConfigFileWithNonHookKeys(t *testing.T) {
	dir := t.TempDir()
	cf := settingsPath(dir)
	if err := os.MkdirAll(filepath.Dir(cf), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cf, []byte(`{"model": "opus"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installRawclawHookAt(dir, cf, rawclawPrimeScript); err != nil {
		t.Fatalf("install: %v", err)
	}
	if _, err := ejectRawclawHookAt(dir, cf); err != nil {
		t.Fatalf("eject: %v", err)
	}
	data, err := readJSONFile(cf)
	if err != nil {
		t.Fatalf("config file deleted despite non-hook keys: %v", err)
	}
	if data["model"] != "opus" {
		t.Errorf("non-hook key lost across install/eject round-trip: %#v", data)
	}
	if _, hasHooks := data["hooks"]; hasHooks {
		t.Errorf("empty hooks key left behind after eject: %#v", data)
	}
}

// TestEjectSparesUserFilesInScriptDir (third-party review, critical): a user
// file parked inside hooks/rawclaw must survive eject — only the installed
// script is ours to remove, and the dir cascade fires only on truly empty.
func TestEjectSparesUserFilesInScriptDir(t *testing.T) {
	dir := t.TempDir()
	cf := settingsPath(dir)
	if err := installRawclawHookAt(dir, cf, rawclawPrimeScript); err != nil {
		t.Fatalf("install: %v", err)
	}
	userFile := filepath.Join(filepath.Dir(hookScriptPath(dir)), "notes.txt")
	if err := os.WriteFile(userFile, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ejectRawclawHookAt(dir, cf); err != nil {
		t.Fatalf("eject: %v", err)
	}
	if _, err := os.Stat(hookScriptPath(dir)); !os.IsNotExist(err) {
		t.Errorf("installed script should be gone, stat err=%v", err)
	}
	if b, err := os.ReadFile(userFile); err != nil || string(b) != "mine" {
		t.Errorf("user file in hooks/rawclaw was destroyed by eject: %v %q", err, b)
	}
}

// TestEjectLeavesForeignEmptyConfigUntouched (third-party review, high): a
// pre-existing config with NO rawclaw entry — even an empty {} — is not ours
// to rewrite or delete; a no-op eject leaves it byte-identical.
func TestEjectLeavesForeignEmptyConfigUntouched(t *testing.T) {
	dir := t.TempDir()
	cf := settingsPath(dir)
	if err := os.MkdirAll(filepath.Dir(cf), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := []byte("{}\n")
	if err := os.WriteFile(cf, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ejectRawclawHookAt(dir, cf); err != nil {
		t.Fatalf("eject: %v", err)
	}
	b, err := os.ReadFile(cf)
	if err != nil {
		t.Fatalf("user's empty config was deleted by a no-op eject: %v", err)
	}
	if string(b) != string(orig) {
		t.Errorf("no-op eject rewrote the file: %q -> %q", orig, b)
	}
}

// TestInstallRefusesNonObjectHooksValue (third-party review, high): a config
// where top-level "hooks" holds a non-object is refused, never overwritten.
func TestInstallRefusesNonObjectHooksValue(t *testing.T) {
	dir := t.TempDir()
	cf := settingsPath(dir)
	if err := os.MkdirAll(filepath.Dir(cf), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := []byte(`{"hooks": "user-defined-value", "model": "opus"}`)
	if err := os.WriteFile(cf, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installRawclawHookAt(dir, cf, rawclawPrimeScript); err == nil {
		t.Fatal("want an error on non-object hooks value, got nil (silent clobber)")
	}
	b, err := os.ReadFile(cf)
	if err != nil || string(b) != string(orig) {
		t.Errorf("config mutated despite the refusal: %v %q", err, b)
	}
}

// TestAddRawclawAntigravityHooksReplacesExistingAndKeepsSibling: seed hooks.json
// with a foreign group (other-tool) plus a stale/hand-wired rawclaw group.
// Adding the rawclaw hook must update rawclaw and leave other-tool byte-untouched.
func TestAddRawclawAntigravityHooksReplacesExistingAndKeepsSibling(t *testing.T) {
	foreignTool := map[string]any{
		"PreInvocation": []any{
			map[string]any{"type": "command", "command": "/opt/other-tool/hook.sh"},
		},
		"Stop": []any{
			map[string]any{"type": "command", "command": "/opt/other-tool/stop.sh"},
		},
	}
	staleRawclaw := map[string]any{
		"PreInvocation": []any{
			map[string]any{"type": "command", "command": "/old/path/hooks/rawclaw/prime.sh"},
		},
	}
	data := map[string]any{
		"other-tool": foreignTool,
		"rawclaw":    staleRawclaw,
	}

	if err := addRawclawAntigravityHooks(data, "/new/path/hooks/rawclaw/prime.sh"); err != nil {
		t.Fatalf("addRawclawAntigravityHooks: %v", err)
	}

	// other-tool must be preserved
	if _, ok := data["other-tool"]; !ok {
		t.Fatal("other-tool was dropped")
	}
	toolGroup := data["other-tool"].(map[string]any)
	if len(toolGroup["PreInvocation"].([]any)) != 1 || len(toolGroup["Stop"].([]any)) != 1 {
		t.Errorf("other-tool was mutated: %#v", toolGroup)
	}

	// rawclaw group must have exactly one PreInvocation and Stop entry.
	rawclawGroup, ok := data["rawclaw"].(map[string]any)
	if !ok {
		t.Fatalf("rawclaw group missing: %#v", data)
	}
	arr, ok := rawclawGroup["PreInvocation"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("PreInvocation = %#v, want 1 entry", rawclawGroup["PreInvocation"])
	}
	entry := arr[0].(map[string]any)
	if entry["command"] != "/new/path/hooks/rawclaw/prime.sh" {
		t.Errorf("command = %q, want new path", entry["command"])
	}
	stopArr, ok := rawclawGroup["Stop"].([]any)
	if !ok || len(stopArr) != 1 || !containsRawclaw(stopArr[0]) {
		t.Fatalf("Stop = %#v, want one rawclaw entry", rawclawGroup["Stop"])
	}
	if stopArr[0].(map[string]any)["command"] != "/new/path/hooks/rawclaw/prime.sh" {
		t.Errorf("Stop command = %v, want shared prime script", stopArr[0].(map[string]any)["command"])
	}
}

// TestAddRawclawAntigravityHooksIdempotent: calling addRawclawAntigravityHooks
// twice leaves exactly one rawclaw entry.
func TestAddRawclawAntigravityHooksIdempotent(t *testing.T) {
	data := map[string]any{}
	if err := addRawclawAntigravityHooks(data, "/x/hooks/rawclaw/prime.sh"); err != nil {
		t.Fatal(err)
	}
	if err := addRawclawAntigravityHooks(data, "/x/hooks/rawclaw/prime.sh"); err != nil {
		t.Fatal(err)
	}

	if len(data) != 1 {
		t.Fatalf("data len = %d, want 1 (rawclaw only)", len(data))
	}
	rawclawGroup := data["rawclaw"].(map[string]any)
	arr := rawclawGroup["PreInvocation"].([]any)
	if len(arr) != 1 {
		t.Fatalf("PreInvocation len = %d, want 1", len(arr))
	}
	stopArr := rawclawGroup["Stop"].([]any)
	if len(stopArr) != 1 {
		t.Fatalf("Stop len = %d, want 1", len(stopArr))
	}
}

// TestInstallRawclawAntigravityHookWritesHooksJSON: installs script and writes
// hooks.json with rawclaw PreInvocation entry.
func TestInstallRawclawAntigravityHookWritesHooksJSON(t *testing.T) {
	dir := t.TempDir()
	if err := installRawclawAntigravityHook(dir); err != nil {
		t.Fatalf("installRawclawAntigravityHook: %v", err)
	}

	scriptPath := hookScriptPath(dir)
	if _, err := os.Stat(scriptPath); err != nil {
		t.Fatalf("hook script missing: %v", err)
	}

	data, err := readJSONFile(antigravityHooksPath(dir))
	if err != nil {
		t.Fatalf("readJSONFile(hooks.json): %v", err)
	}
	rawclawGroup, ok := data["rawclaw"].(map[string]any)
	if !ok {
		t.Fatalf("rawclaw group missing in hooks.json: %#v", data)
	}
	arr, ok := rawclawGroup["PreInvocation"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("PreInvocation = %#v, want 1 entry", rawclawGroup["PreInvocation"])
	}
	stopArr, ok := rawclawGroup["Stop"].([]any)
	if !ok || len(stopArr) != 1 {
		t.Fatalf("Stop = %#v, want 1 entry", rawclawGroup["Stop"])
	}
	if !containsRawclaw(arr[0]) {
		t.Errorf("entry does not carry rawclaw marker: %#v", arr[0])
	}
}

// TestEjectRawclawAntigravityHookSolo: ejecting a directory holding only
// rawclaw files removes script, hooks.json, and cascades directories.
func TestEjectRawclawAntigravityHookSolo(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	if err := installRawclawAntigravityHook(configDir); err != nil {
		t.Fatalf("installRawclawAntigravityHook: %v", err)
	}

	out, err := ejectRawclawAntigravityHook(configDir)
	if err != nil {
		t.Fatalf("ejectRawclawAntigravityHook: %v", err)
	}
	if !out.scriptRemoved || !out.entryRemoved || !out.fileDeleted {
		t.Errorf("want scriptRemoved=true, entryRemoved=true, fileDeleted=true; got %#v", out)
	}
	if _, serr := os.Stat(hookScriptPath(configDir)); !os.IsNotExist(serr) {
		t.Errorf("script should be deleted, stat err=%v", serr)
	}
	if _, serr := os.Stat(antigravityHooksPath(configDir)); !os.IsNotExist(serr) {
		t.Errorf("hooks.json should be deleted, stat err=%v", serr)
	}
	if _, serr := os.Stat(configDir); !os.IsNotExist(serr) {
		t.Errorf("configDir should cascade away, stat err=%v", serr)
	}
}

// TestEjectRawclawAntigravityHookWithSibling: ejecting with a sibling group
// (other-tool) keeps hooks.json and the sibling group intact.
func TestEjectRawclawAntigravityHookWithSibling(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	hooksFile := antigravityHooksPath(configDir)
	if err := os.MkdirAll(filepath.Dir(hooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"other-tool":{"PreInvocation":[{"type":"command","command":"/opt/other-tool/hook.sh"}],"Stop":[{"type":"command","command":"/opt/other-tool/stop.sh"}]}}`
	if err := os.WriteFile(hooksFile, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := installRawclawAntigravityHook(configDir); err != nil {
		t.Fatalf("install: %v", err)
	}
	out, err := ejectRawclawAntigravityHook(configDir)
	if err != nil {
		t.Fatalf("eject: %v", err)
	}
	if !out.scriptRemoved || !out.entryRemoved {
		t.Errorf("want script and entry removed, got %#v", out)
	}
	if out.fileDeleted {
		t.Errorf("hooks.json must not be deleted when sibling group exists: %#v", out)
	}

	data, err := readJSONFile(hooksFile)
	if err != nil {
		t.Fatalf("read hooks.json after eject: %v", err)
	}
	if _, ok := data["other-tool"]; !ok {
		t.Errorf("other-tool was lost after eject: %#v", data)
	}
	otherTool := data["other-tool"].(map[string]any)
	stopArr := otherTool["Stop"].([]any)
	if len(stopArr) != 1 || !strings.Contains(stopArr[0].(map[string]any)["command"].(string), "/opt/other-tool/stop.sh") {
		t.Errorf("foreign Stop hook was mutated: %#v", otherTool)
	}
	if _, ok := data["rawclaw"]; ok {
		t.Errorf("rawclaw group was not removed: %#v", data)
	}
}

// TestEjectRawclawAntigravityHookAdoptsHandWired: the 2026-08-23 hand-wired
// entry pointing to Claude's prime.sh must be cleanly removed on eject.
func TestEjectRawclawAntigravityHookAdoptsHandWired(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	hooksFile := antigravityHooksPath(configDir)
	if err := os.MkdirAll(filepath.Dir(hooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{
  "other-tool": {"PreInvocation": [{"type": "command", "command": "/opt/other-tool/hook.sh"}]},
  "rawclaw": {"PreInvocation": [{"type": "command", "command": "/home/user/.claude/hooks/rawclaw/prime.sh"}]}
}`
	if err := os.WriteFile(hooksFile, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := ejectRawclawAntigravityHook(configDir)
	if err != nil {
		t.Fatalf("eject: %v", err)
	}
	if !out.entryRemoved {
		t.Errorf("hand-wired entry should be removed, got %#v", out)
	}

	data, err := readJSONFile(hooksFile)
	if err != nil {
		t.Fatalf("read hooks.json: %v", err)
	}
	if _, ok := data["rawclaw"]; ok {
		t.Errorf("rawclaw group still present after eject: %#v", data)
	}
	if _, ok := data["other-tool"]; !ok {
		t.Errorf("sibling group lost: %#v", data)
	}
}

// TestInstallRawclawAntigravityHookAdoptsHandWired: verify that install replaces
// any pre-existing hand-wired rawclaw group with the fresh Antigravity script
// without duplicating or corrupting sibling entries.
func TestInstallRawclawAntigravityHookAdoptsHandWired(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	hooksFile := antigravityHooksPath(configDir)
	if err := os.MkdirAll(filepath.Dir(hooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	// Seed with other-tool sibling + hand-wired rawclaw pointing to Claude's prime.sh
	seed := `{
  "other-tool": {
    "PreInvocation": [{"type": "command", "command": "/home/user/.other-tool/hooks/hook.sh", "timeout": 10}],
    "Stop": [{"type": "command", "command": "/home/user/.other-tool/hooks/hook.sh", "timeout": 10}]
  },
  "rawclaw": {
    "PreInvocation": [{"type": "command", "command": "/home/user/.claude/hooks/rawclaw/prime.sh"}]
  }
}`
	if err := os.WriteFile(hooksFile, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := installRawclawAntigravityHook(configDir); err != nil {
		t.Fatalf("installRawclawAntigravityHook: %v", err)
	}

	data, err := readJSONFile(hooksFile)
	if err != nil {
		t.Fatalf("read hooks.json after install: %v", err)
	}

	// Verify other-tool survived untouched
	toolGroup, ok := data["other-tool"].(map[string]any)
	if !ok {
		t.Fatalf("other-tool group missing: %#v", data)
	}
	if len(toolGroup["PreInvocation"].([]any)) != 1 || len(toolGroup["Stop"].([]any)) != 1 {
		t.Errorf("other-tool mutated: %#v", toolGroup)
	}

	// Verify rawclaw was adopted and now points to Antigravity's prime.sh
	rawclawGroup, ok := data["rawclaw"].(map[string]any)
	if !ok {
		t.Fatalf("rawclaw group missing: %#v", data)
	}
	arr, ok := rawclawGroup["PreInvocation"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("PreInvocation len = %d, want 1", len(arr))
	}
	entry := arr[0].(map[string]any)
	wantScript := hookScriptPath(configDir)
	if entry["command"] != wantScript {
		t.Errorf("command = %q, want %q", entry["command"], wantScript)
	}
}

// TestInstallAndEjectRawclawAntigravityHook_EmptyFile verifies install and eject
// behavior when hooks.json is an empty 0-byte file.
func TestInstallAndEjectRawclawAntigravityHook_EmptyFile(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	hooksFile := antigravityHooksPath(configDir)
	if err := os.MkdirAll(filepath.Dir(hooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hooksFile, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := installRawclawAntigravityHook(configDir); err != nil {
		t.Fatalf("install on empty file failed: %v", err)
	}

	data, err := readJSONFile(hooksFile)
	if err != nil {
		t.Fatalf("read hooks.json after install: %v", err)
	}
	if _, ok := data["rawclaw"]; !ok {
		t.Errorf("rawclaw group missing after install into empty file: %#v", data)
	}

	out, err := ejectRawclawAntigravityHook(configDir)
	if err != nil {
		t.Fatalf("eject failed: %v", err)
	}
	if !out.fileDeleted {
		t.Errorf("hooks.json should be deleted after ejecting sole rawclaw install, got %#v", out)
	}
	if _, serr := os.Stat(hooksFile); !os.IsNotExist(serr) {
		t.Errorf("hooks.json should be removed, stat err=%v", serr)
	}
}

// TestInstallAndEjectRawclawAntigravityHook_EmptyJSONObject verifies install and
// eject behavior when hooks.json contains an empty JSON object `{}`.
func TestInstallAndEjectRawclawAntigravityHook_EmptyJSONObject(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	hooksFile := antigravityHooksPath(configDir)
	if err := os.MkdirAll(filepath.Dir(hooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hooksFile, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := installRawclawAntigravityHook(configDir); err != nil {
		t.Fatalf("install failed: %v", err)
	}

	out, err := ejectRawclawAntigravityHook(configDir)
	if err != nil {
		t.Fatalf("eject failed: %v", err)
	}
	if !out.entryRemoved || !out.fileDeleted {
		t.Errorf("want entryRemoved=true, fileDeleted=true; got %#v", out)
	}
}

// TestEjectRawclawAntigravityHook_EmptyConfigLeavesUntouched verifies that ejecting
// when hooks.json is `{}` with no rawclaw entry leaves the file completely untouched.
func TestEjectRawclawAntigravityHook_EmptyConfigLeavesUntouched(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "ag-cfg")
	hooksFile := antigravityHooksPath(configDir)
	if err := os.MkdirAll(filepath.Dir(hooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := []byte("{}\n")
	if err := os.WriteFile(hooksFile, orig, 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := ejectRawclawAntigravityHook(configDir)
	if err != nil {
		t.Fatalf("eject on empty config failed: %v", err)
	}
	if out.didAnything() {
		t.Errorf("want clean no-op, got %#v", out)
	}

	b, err := os.ReadFile(hooksFile)
	if err != nil {
		t.Fatalf("read hooks.json: %v", err)
	}
	if string(b) != string(orig) {
		t.Errorf("hooks.json mutated by no-op eject: got %q, want %q", string(b), string(orig))
	}
}

// TestAntigravityPrimeScript_SessionStartDeduplicatesDetachedIngest verifies that
// starting an Antigravity session (invocationNum 0) creates the catalog dedup marker,
// parses transcriptPath and workspacePaths, launches detached ingest exactly once across
// repeated starts, and suppresses duplicate banner injections.
func TestAntigravityPrimeScript_SessionStartDeduplicatesDetachedIngest(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}

	root := t.TempDir()
	stubDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(stubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(root, "calls.log")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$RAWCLAW_TEST_LOG\"\n"
	if err := os.WriteFile(filepath.Join(stubDir, "rawclaw"), []byte(hookCatalogStub(buildHookCatalogRawclaw(t), stub)), 0o755); err != nil {
		t.Fatal(err)
	}
	rendered, err := renderAntigravityPrimeScript("''")
	if err != nil {
		t.Fatalf("renderAntigravityPrimeScript: %v", err)
	}
	scriptPath := filepath.Join(root, "prime.sh")
	if err := os.WriteFile(scriptPath, []byte(rendered), 0o755); err != nil {
		t.Fatal(err)
	}

	catalogDir := filepath.Join(root, "catalog")
	sessionID := "agy-dedup-session-123"
	wantTranscript := `/tmp/a\b`
	wantCWD := `/tmp/a"b`
	env := append(os.Environ(),
		"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"RAWCLAW_TEST_LOG="+logPath,
		"RAWCLAW_CATALOG_DIR="+catalogDir,
		"HOME="+root,
		"TMPDIR="+root,
	)
	payload := `{"conversationId":"` + sessionID + `","invocationNum":0,"transcriptPath":
"/tmp/a\\b","workspacePaths":["/tmp/a\"b"]}`

	// 1. First run: should create catalog entry, launch detached ingest, and print banner JSON.
	cmd1 := exec.Command(sh, scriptPath)
	cmd1.Env = env
	cmd1.Stdin = strings.NewReader(payload)
	out1, err := cmd1.Output()
	if err != nil {
		t.Fatalf("first invocation failed: %v (out=%s)", err, out1)
	}
	if !strings.Contains(string(out1), "injectSteps") {
		t.Fatalf("first invocation missing injectSteps JSON; got: %q", string(out1))
	}

	// Verify catalog entry was created with source="antigravity", session_id, transcript_path, and cwd
	entryPath := filepath.Join(catalogDir, sessionID)
	entry, err := paths.ReadCatalogEntry(entryPath)
	if err != nil {
		t.Fatalf("read catalog entry at %s: %v", entryPath, err)
	}
	if entry.SessionID != sessionID {
		t.Errorf("entry.SessionID = %q, want %q", entry.SessionID, sessionID)
	}
	if entry.Source != "antigravity" {
		t.Errorf("entry.Source = %q, want \"antigravity\"", entry.Source)
	}
	if entry.TranscriptPath != wantTranscript {
		t.Errorf("entry.TranscriptPath = %q, want %q", entry.TranscriptPath, wantTranscript)
	}
	if entry.CWD != wantCWD {
		t.Errorf("entry.CWD = %q, want %q", entry.CWD, wantCWD)
	}

	// 2. Second run (same session, invocationNum 0): must exit 0 with empty stdout (dedup).
	cmd2 := exec.Command(sh, scriptPath)
	cmd2.Env = env
	cmd2.Stdin = strings.NewReader(payload)
	out2, err := cmd2.Output()
	if err != nil {
		t.Fatalf("second invocation failed: %v (out=%s)", err, out2)
	}
	if len(strings.TrimSpace(string(out2))) != 0 {
		t.Errorf("second invocation should produce empty output (dedup), got: %q", string(out2))
	}

	// 3. Verify exactly one background ingest call was launched (polling for absence like concurrent suite).
	assertSingleIngestCall(t, logPath, sessionID, "detached ingest did not run")
}

func assertSingleIngestCall(t *testing.T, logPath, sessionID, errMsg string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(logPath)
		if err != nil || strings.TrimSpace(string(b)) == "" {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		time.Sleep(250 * time.Millisecond)
		b, err = os.ReadFile(logPath)
		if err != nil {
			t.Fatalf("read ingest log: %v", err)
		}
		if got := strings.TrimSpace(string(b)); got != "ingest -- "+sessionID && got != "ingest "+sessionID {
			t.Fatalf("ingest calls = %q, want exactly one %q", got, "ingest -- "+sessionID)
		}
		return
	}
	t.Fatal(errMsg)
}

// TestAntigravityPrimeScript_MalformedPayloadsDeduplicateAcrossInvocations verifies that
// 3 successive malformed/missing invocationNum invocations against the rendered script
// spawn at most 1 detached ingest and silence the banner after turn 1.
func TestAntigravityPrimeScript_MalformedPayloadsDeduplicateAcrossInvocations(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}

	root := t.TempDir()
	stubDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(stubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(root, "calls.log")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$RAWCLAW_TEST_LOG\"\n"
	if err := os.WriteFile(filepath.Join(stubDir, "rawclaw"), []byte(hookCatalogStub(buildHookCatalogRawclaw(t), stub)), 0o755); err != nil {
		t.Fatal(err)
	}
	rendered, err := renderAntigravityPrimeScript("''")
	if err != nil {
		t.Fatalf("renderAntigravityPrimeScript: %v", err)
	}
	scriptPath := filepath.Join(root, "prime.sh")
	if err := os.WriteFile(scriptPath, []byte(rendered), 0o755); err != nil {
		t.Fatal(err)
	}

	catalogDir := filepath.Join(root, "catalog")
	sessionID := "agy-malformed-session-456"
	env := append(os.Environ(),
		"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"RAWCLAW_TEST_LOG="+logPath,
		"RAWCLAW_CATALOG_DIR="+catalogDir,
		"HOME="+root,
		"TMPDIR="+root,
	)
	// Malformed invocation payload: non-numeric invocationNum and missing fields
	payload := `{"conversationId":"` + sessionID + `","invocationNum":"malformed-non-number"}`

	// Turn 1: Should emit banner and trigger 1 ingest spawn
	cmd1 := exec.Command(sh, scriptPath)
	cmd1.Env = env
	cmd1.Stdin = strings.NewReader(payload)
	out1, err := cmd1.Output()
	if err != nil {
		t.Fatalf("turn 1 failed: %v (out=%s)", err, out1)
	}
	if !strings.Contains(string(out1), "injectSteps") {
		t.Fatalf("turn 1 should emit banner, got: %q", string(out1))
	}

	// Turn 2: Same malformed session must be silenced (empty output) and not spawn ingest
	cmd2 := exec.Command(sh, scriptPath)
	cmd2.Env = env
	cmd2.Stdin = strings.NewReader(payload)
	out2, err := cmd2.Output()
	if err != nil {
		t.Fatalf("turn 2 failed: %v (out=%s)", err, out2)
	}
	if len(strings.TrimSpace(string(out2))) != 0 {
		t.Errorf("turn 2 must be silenced, got: %q", string(out2))
	}

	// Turn 3: Same malformed session must also be silenced
	cmd3 := exec.Command(sh, scriptPath)
	cmd3.Env = env
	cmd3.Stdin = strings.NewReader(payload)
	out3, err := cmd3.Output()
	if err != nil {
		t.Fatalf("turn 3 failed: %v (out=%s)", err, out3)
	}
	if len(strings.TrimSpace(string(out3))) != 0 {
		t.Errorf("turn 3 must be silenced, got: %q", string(out3))
	}

	// Verify at most 1 background ingest call was launched across all 3 turns
	assertSingleIngestCall(t, logPath, sessionID, "detached ingest did not run on turn 1")
}

func TestSetup_RuntimeExtensionsInstallAndEject(t *testing.T) {
	for _, tc := range []struct {
		name       string
		envKey     string
		installFn  func() error
		ejectFn    func()
		targetPath func() string
		needles    []string
	}{
		{
			name:       "pi",
			envKey:     "PI_CODING_AGENT_DIR",
			installFn:  installPiBirthHook,
			ejectFn:    ejectPiBirthHook,
			targetPath: piExtensionPath,
			needles:    []string{"pi.on(\"session_start\"", "rawclaw closeout <full-session-id>", "pi.on(\"session_end\""},
		},
		{
			name:       "opencode",
			envKey:     "OPENCODE_CONFIG_DIR",
			installFn:  installOpenCodeBirthHook,
			ejectFn:    ejectOpenCodeBirthHook,
			targetPath: openCodePluginPath,
			needles:    []string{"session.created", "rawclaw closeout <full-session-id>", "context.inject"},
		},
		{
			name:       "hermes",
			envKey:     "HERMES_HOME",
			installFn:  installHermesBirthHook,
			ejectFn:    ejectHermesBirthHook,
			targetPath: hermesAgentHooksScriptPath,
			needles:    []string{"nohup"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(tc.envKey, dir)

			if err := tc.installFn(); err != nil {
				t.Fatalf("install: %v", err)
			}
			p := tc.targetPath()
			if !fileExists(p) {
				t.Fatalf("expected file at %s", p)
			}
			content, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			for _, needle := range tc.needles {
				if !strings.Contains(string(content), needle) {
					t.Fatalf("expected %s in content: %s", needle, string(content))
				}
			}

			tc.ejectFn()
			if fileExists(p) {
				t.Fatalf("expected file to be removed after eject")
			}
		})
	}
}

func TestSetup_GooseInstallAndEject(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOOSE_HOME", dir)

	if err := installGooseBirthHook(); err != nil {
		t.Fatalf("install: %v", err)
	}
	sp := goosePluginScriptPath()
	hp := goosePluginHookPath()
	if !fileExists(sp) || !fileExists(hp) {
		t.Fatalf("expected goose hook files installed")
	}

	content, err := os.ReadFile(sp)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "rawclaw closeout <full-session-id>") {
		t.Fatalf("expected banner with closeout in goose script: %s", string(content))
	}

	hookData, err := readJSONFile(hp)
	if err != nil {
		t.Fatal(err)
	}
	hooks, ok := hookData["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("expected hooks map in %s", hp)
	}
	if _, hasStart := hooks["SessionStart"]; !hasStart {
		t.Fatalf("expected SessionStart in goose hooks.json")
	}
	if _, hasStop := hooks["Stop"]; !hasStop {
		t.Fatalf("expected Stop in goose hooks.json")
	}

	ejectGooseBirthHook()
	if fileExists(sp) || fileExists(hp) {
		t.Fatalf("expected goose hook files removed")
	}
}

func TestSetup_LeadingHyphenSessionID_IsRejectedFromCatalog(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}
	dir := t.TempDir()
	catDir := filepath.Join(dir, "catalog")
	t.Setenv("RAWCLAW_CATALOG_DIR", catDir)

	scriptPath := filepath.Join(dir, "prime.sh")
	if err := writeHookScript(scriptPath, renderRuntimeScript(rawclawGooseCatalogScript)); err != nil {
		t.Fatal(err)
	}

	// Payload with leading hyphen session ID (e.g. "--help" or "-evil")
	payload := `{"session_id":"--flag-injection","working_dir":"/test"}`
	cmd := exec.Command(sh, scriptPath)
	cmd.Stdin = strings.NewReader(payload)
	if err := cmd.Run(); err != nil {
		t.Fatalf("run failed: %v", err)
	}

	// Catalog must NOT contain entry for leading-hyphen ID
	entry := filepath.Join(catDir, "--flag-injection")
	if fileExists(entry) {
		t.Fatalf("leading-hyphen session ID was not rejected from catalog")
	}
}
