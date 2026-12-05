package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive/archivetest"
	"github.com/MoonCaves/rawclaw/internal/index"
	"github.com/MoonCaves/rawclaw/internal/paths"
	"github.com/MoonCaves/rawclaw/internal/source"
	"github.com/MoonCaves/rawclaw/internal/source/claude"
	"github.com/MoonCaves/rawclaw/internal/store"
)

func TestDiscoverAllIngestSources_ReportsAdapterErrors(t *testing.T) {
	broken := &tagTestSource{discoverErr: errors.New("broken adapter")}
	working := &tagTestSource{containers: []source.Container{{ID: "working-session", Path: "/tmp/working.jsonl"}}}

	matches, err := discoverAllIngestSources([]source.Registration{
		tagTestRegistration("broken", broken),
		tagTestRegistration("working", working),
	})
	if err == nil || !strings.Contains(err.Error(), "broken adapter") {
		t.Fatalf("discoverAllIngestSources error = %v, want broken adapter error", err)
	}
	if len(matches) != 1 || matches[0].container.ID != "working-session" {
		t.Fatalf("discoverAllIngestSources matches = %+v, want working session", matches)
	}
}

func TestResolveIngestMatches_ReportsPartialDiscoveryError(t *testing.T) {
	broken := &tagTestSource{discoverErr: errors.New("broken adapter")}
	working := &tagTestSource{containers: []source.Container{{ID: "target-session", Path: "/tmp/target.jsonl"}}}

	matches, err := resolveIngestMatches("target-session", []source.Registration{
		tagTestRegistration("broken", broken),
		tagTestRegistration("working", working),
	})
	if err == nil || !strings.Contains(err.Error(), "broken adapter") {
		t.Fatalf("resolveIngestMatches error = %v, want broken adapter error", err)
	}
	if len(matches) != 1 || matches[0].container.ID != "target-session" {
		t.Fatalf("resolveIngestMatches matches = %+v, want target session", matches)
	}
}

// TestPrimeScripts_EmitDetachedIngest verifies that both Claude and Codex prime
// scripts contain the detached background ingest invocation.
func TestPrimeScripts_EmitDetachedIngest(t *testing.T) {
	claudeScript := renderHookScript(rawclawPrimeScript, "'/usr/local/bin/rawclaw'")
	for _, want := range []string{
		`nohup "$RAWCLAW" ingest -- "$session_id"`,
		`</dev/null >/dev/null 2>&1 &`,
	} {
		if !strings.Contains(claudeScript, want) {
			t.Errorf("Claude prime script missing %q", want)
		}
	}

	codexScript := renderHookScript(rawclawCodexPrimeScript, "'/usr/local/bin/rawclaw'")
	for _, want := range []string{
		`nohup "$RAWCLAW" ingest -- "$session_id"`,
		`</dev/null >/dev/null 2>&1 &`,
	} {
		if !strings.Contains(codexScript, want) {
			t.Errorf("Codex prime script missing %q", want)
		}
	}
}

// TestPrimeScripts_StopLaunchDetachedPrewarm verifies that both targets
// dispatch Stop without emitting the SessionStart banner or waiting for the
// prewarm command to finish.
func TestPrimeScripts_StopLaunchDetachedPrewarm(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}

	realBinary := buildHookCatalogRawclaw(t)
	for _, tc := range []struct {
		name string
		tmpl string
	}{
		{name: "claude", tmpl: rawclawPrimeScript},
		{name: "codex", tmpl: rawclawCodexPrimeScript},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubDir := t.TempDir()
			logPath := filepath.Join(t.TempDir(), "calls.log")
			stubPath := filepath.Join(stubDir, "rawclaw")
			stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" > \"$RAWCLAW_TEST_LOG\"\n"
			if err := os.WriteFile(stubPath, []byte(hookCatalogStub(realBinary, stub)), 0o755); err != nil {
				t.Fatal(err)
			}

			scriptPath := filepath.Join(t.TempDir(), "prime.sh")
			if err := os.WriteFile(scriptPath, []byte(renderHookScript(tc.tmpl, "''")), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(sh, scriptPath)
			cmd.Env = append(os.Environ(),
				"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"RAWCLAW_TEST_LOG="+logPath,
			)
			cmd.Stdin = strings.NewReader(`{"hook_event_name":
"St\u006fp","session_id":
"session-stop-12345\u0036"}`)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("Stop hook failed: %v, out: %s", err, out)
			}

			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				if b, err := os.ReadFile(logPath); err == nil {
					if got := strings.TrimSpace(string(b)); got == "prewarm -- session-stop-123456" || got == "prewarm session-stop-123456" {
						return
					} else if got != "" {
						t.Fatalf("prewarm args = %q", got)
					}
				}
				time.Sleep(10 * time.Millisecond)
			}
			t.Fatal("detached prewarm did not run")
		})
	}
}

func TestPrimeScripts_SessionStartCatalogClaimIsPathSafe(t *testing.T) {
	// Lifted build helper from MoonCaves/rawclaw internal/live/loopback_test.go L43-L64 (MIT) @61fac14e674095678e47cad202e4a255c381047f.
	// rawclaw: call the renamed copied helper; no new build policy.
	realBinary := buildHookCatalogRawclaw(t)
	shells := []struct {
		name string
		path string
	}{{name: "sh", path: "sh"}}
	if _, err := exec.LookPath("dash"); err == nil {
		shells = append(shells, struct {
			name string
			path string
		}{name: "dash", path: "dash"})
	}
	templates := []struct {
		name string
		tmpl string
		json bool
	}{
		{name: "claude", tmpl: rawclawPrimeScript},
		{name: "codex", tmpl: rawclawCodexPrimeScript, json: true},
		{name: "antigravity", tmpl: rawclawAntigravityPrimeScriptTemplate, json: true},
	}
	tests := []struct {
		name       string
		sessionID  string
		kind       string
		wantIngest bool
	}{
		{name: "fifo", sessionID: "claim-session-123", kind: "fifo"},
		{name: "directory", sessionID: "claim-session-123", kind: "directory"},
		{name: "traversal", sessionID: "x/../../outside", kind: "invalid-traversal", wantIngest: true},
	}

	for _, shell := range shells {
		shellPath, err := exec.LookPath(shell.path)
		if err != nil {
			continue
		}
		for _, tmpl := range templates {
			if tmpl.json {
				if _, err := exec.LookPath("python3"); err != nil {
					continue
				}
			}
			for _, tt := range tests {
				t.Run(tmpl.name+"/"+shell.name+"/"+tt.name, func(t *testing.T) {
					root := t.TempDir()
					catalogDir := filepath.Join(root, "catalog")
					if err := os.Mkdir(catalogDir, 0o755); err != nil {
						t.Fatal(err)
					}

					entry := filepath.Join(catalogDir, tt.sessionID)
					var beforeMode os.FileMode
					switch tt.kind {
					case "fifo":
						// Lifted from openclaw/crabbox internal/providers/machine0/backend_test.go L997-L1000.

						if output, err := exec.Command("mkfifo", "-m", "600", entry).CombinedOutput(); err != nil {
							t.Fatalf("mkfifo: %v: %s", err, output)
						}
					case "directory":
						if err := os.Mkdir(entry, 0o755); err != nil {
							t.Fatal(err)
						}
					case "invalid-traversal":
						if err := os.Mkdir(filepath.Join(catalogDir, ".tmp.x"), 0o755); err != nil {
							t.Fatal(err)
						}
					}
					if tt.kind == "fifo" || tt.kind == "directory" {
						info, err := os.Lstat(entry)
						if err != nil {
							t.Fatal(err)
						}
						beforeMode = info.Mode()
					}

					stubDir := t.TempDir()
					logPath := filepath.Join(t.TempDir(), "calls.log")
					stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$RAWCLAW_TEST_LOG\"\n"
					// Dispatch lifted from tarantool/tarantool docker/entrypoint/docker-entrypoint.sh L36-L39 (BSD-2-Clause) @ee34381e9bf268bf9ae06ee48162137e0702f5bf.
					// rawclaw: pass the original stub through hookCatalogStub; its existing helper substitutes
					// the named command/executable and restores the fixed subcommand.
					if err := os.WriteFile(filepath.Join(stubDir, "rawclaw"), []byte(hookCatalogStub(realBinary, stub)), 0o755); err != nil {
						t.Fatal(err)
					}
					script := strings.Replace(renderHookScript(tmpl.tmpl, "''"), "set -eu\n", "set -eu\ntrap 'wait' 0\n", 1)
					scriptPath := filepath.Join(t.TempDir(), "prime.sh")
					if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
						t.Fatal(err)
					}

					ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer cancel()
					cmd := exec.CommandContext(ctx, shellPath, scriptPath)
					cmd.Env = append(os.Environ(),
						"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
						"RAWCLAW_TEST_LOG="+logPath,
						"RAWCLAW_CATALOG_DIR="+catalogDir,
					)
					payload := `{"session_id":"` + tt.sessionID + `"}`
					if tmpl.name == "antigravity" {
						payload = `{"conversationId":"` + tt.sessionID + `","invocationNum":0}`
					}
					cmd.Stdin = strings.NewReader(payload)
					out, err := cmd.Output()
					if ctx.Err() == context.DeadlineExceeded {
						t.Fatalf("hook hung on %s", tt.kind)
					}
					if err != nil {
						t.Fatalf("hook failed: %v; output=%q", err, out)
					}

					calls, err := os.ReadFile(logPath)
					if err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
					gotCall := strings.TrimSpace(string(calls))
					if tt.wantIngest {
						if gotCall != "ingest -- "+tt.sessionID && gotCall != "ingest "+tt.sessionID {
							t.Fatalf("rawclaw call = %q, want %q", gotCall, "ingest -- "+tt.sessionID)
						}
					} else if gotCall != "" {
						t.Fatalf("unexpected rawclaw call: %q", gotCall)
					}

					switch tt.kind {
					case "fifo", "directory":
						after, err := os.Lstat(entry)
						if err != nil {
							t.Fatal(err)
						}
						if after.Mode() != beforeMode {
							t.Fatalf("existing path mode changed from %v to %v", beforeMode, after.Mode())
						}
						if tt.kind == "directory" {
							entries, err := os.ReadDir(entry)
							if err != nil || len(entries) != 0 {
								t.Fatalf("existing directory mutated: %v, %v", entries, err)
							}
						}
					}
					if tt.kind == "invalid-traversal" {
						rootEntries, err := os.ReadDir(root)
						if err != nil {
							t.Fatal(err)
						}
						if len(rootEntries) != 1 || rootEntries[0].Name() != "catalog" {
							t.Fatalf("unsafe session id escaped catalog: %v", rootEntries)
						}
					}
					catalogEntries, err := os.ReadDir(catalogDir)
					if err != nil {
						t.Fatal(err)
					}
					for _, catalogEntry := range catalogEntries {
						if strings.HasPrefix(catalogEntry.Name(), ".tmp.") && catalogEntry.Name() != ".tmp.x" {
							t.Fatalf("temporary claim leaked: %s", catalogEntry.Name())
						}
					}
				})
			}
		}
	}
}

func TestPrimeScripts_SessionStartDeduplicatesConcurrentIngest(t *testing.T) {
	// Lifted build helper from MoonCaves/rawclaw internal/live/loopback_test.go L43-L64 (MIT) @61fac14e674095678e47cad202e4a255c381047f.
	// rawclaw: call the renamed copied helper; no new build policy.
	realBinary := buildHookCatalogRawclaw(t)
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}

	for _, tc := range []struct {
		name string
		tmpl string
	}{
		{name: "claude", tmpl: rawclawPrimeScript},
		{name: "codex", tmpl: rawclawCodexPrimeScript},
		{name: "antigravity", tmpl: rawclawAntigravityPrimeScriptTemplate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			stubDir := filepath.Join(root, "bin")
			if err := os.MkdirAll(stubDir, 0o755); err != nil {
				t.Fatal(err)
			}
			logPath := filepath.Join(root, "calls.log")
			stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$RAWCLAW_TEST_LOG\"\n"
			// Dispatch lifted from tarantool/tarantool docker/entrypoint/docker-entrypoint.sh L36-L39 (BSD-2-Clause) @ee34381e9bf268bf9ae06ee48162137e0702f5bf.
			// rawclaw: pass the original stub through hookCatalogStub; its existing helper substitutes
			// the named command/executable and restores the fixed subcommand.
			if err := os.WriteFile(filepath.Join(stubDir, "rawclaw"), []byte(hookCatalogStub(realBinary, stub)), 0o755); err != nil {
				t.Fatal(err)
			}
			scriptPath := filepath.Join(root, "prime.sh")
			if err := os.WriteFile(scriptPath, []byte(renderHookScript(tc.tmpl, "''")), 0o755); err != nil {
				t.Fatal(err)
			}

			const sessionID = "dedup-session-123"
			env := append(os.Environ(),
				"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"RAWCLAW_TEST_LOG="+logPath,
				"RAWCLAW_CATALOG_DIR="+filepath.Join(root, "catalog"),
				"HOME="+root,
			)
			payload := `{"session_id":"` + sessionID + `"}`
			if tc.name == "antigravity" {
				payload = `{"conversationId":"` + sessionID + `","invocationNum":0}`
			}
			start := make(chan struct{})
			errs := make(chan error, 2)
			var wg sync.WaitGroup
			for range 2 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					cmd := exec.Command(sh, scriptPath)
					cmd.Env = env
					cmd.Stdin = strings.NewReader(payload)
					if out, err := cmd.CombinedOutput(); err != nil {
						errs <- fmt.Errorf("SessionStart failed: %w (out=%q)", err, out)
					}
				}()
			}
			close(start)
			wg.Wait()
			close(errs)
			for err := range errs {
				t.Fatal(err)
			}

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
					t.Fatalf("ingest calls = %q, want exactly one call", got)
				}
				return
			}
			t.Fatal("detached ingest did not run")
		})
	}
}

func TestPrimeScripts_SessionStartIngestsWhenCatalogUnavailable(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}

	realBinary := buildHookCatalogRawclaw(t)
	for _, tc := range []struct {
		name string
		tmpl string
	}{
		{name: "claude", tmpl: rawclawPrimeScript},
		{name: "codex", tmpl: rawclawCodexPrimeScript},
		{name: "antigravity", tmpl: rawclawAntigravityPrimeScriptTemplate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			stubDir := filepath.Join(root, "bin")
			if err := os.MkdirAll(stubDir, 0o755); err != nil {
				t.Fatal(err)
			}
			logPath := filepath.Join(root, "calls.log")
			stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$RAWCLAW_TEST_LOG\"\n"
			if err := os.WriteFile(filepath.Join(stubDir, "rawclaw"), []byte(hookCatalogStub(realBinary, stub)), 0o755); err != nil {
				t.Fatal(err)
			}
			parent := filepath.Join(root, "catalog-parent")
			if err := os.WriteFile(parent, []byte("not a directory"), 0o644); err != nil {
				t.Fatal(err)
			}
			scriptPath := filepath.Join(root, "prime.sh")
			if err := os.WriteFile(scriptPath, []byte(renderHookScript(tc.tmpl, "''")), 0o755); err != nil {
				t.Fatal(err)
			}

			const sessionID = "catalog-unavailable-session"
			cmd := exec.Command(sh, scriptPath)
			cmd.Env = append(os.Environ(),
				"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"RAWCLAW_TEST_LOG="+logPath,
				"RAWCLAW_CATALOG_DIR="+filepath.Join(parent, "catalog"),
			)
			unavailPayload := `{"session_id":"` + sessionID + `"}`
			if tc.name == "antigravity" {
				unavailPayload = `{"conversationId":"` + sessionID + `","invocationNum":0}`
			}
			cmd.Stdin = strings.NewReader(unavailPayload)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("SessionStart failed: %v (out=%q)", err, out)
			}

			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				b, err := os.ReadFile(logPath)
				if err == nil && strings.TrimSpace(string(b)) != "" {
					if got := strings.TrimSpace(string(b)); got != "ingest -- "+sessionID && got != "ingest "+sessionID {
						t.Fatalf("ingest calls = %q, want exactly one call", got)
					}
					return
				}
				time.Sleep(10 * time.Millisecond)
			}
			t.Fatal("detached ingest did not run")
		})
	}
}

// TestClaudePrimeScript_ExecutesDetachedIngest verifies that running the Claude
// prime script in sh executes without blocking and exits 0 when rawclaw is stubbed.
func TestClaudePrimeScript_ExecutesDetachedIngest(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh available")
	}

	stubDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(stubDir, "rawclaw"), []byte(hookCatalogStub(buildHookCatalogRawclaw(t), "#!/bin/sh\nexit 0\n")), 0o755); err != nil {
		t.Fatal(err)
	}

	scriptPath := filepath.Join(t.TempDir(), "prime.sh")
	if err := os.WriteFile(scriptPath, []byte(renderHookScript(rawclawPrimeScript, "''")), 0o755); err != nil {
		t.Fatal(err)
	}

	catalogDir := filepath.Join(t.TempDir(), "catalog")
	sessionID := "12345678-hook-ingest-0001"
	transcriptPath := filepath.Join(t.TempDir(), "session.jsonl")
	cwd := "/Users/test/workspace"

	payload := `{
		"session_id": "` + sessionID + `",
		"transcript_path": "` + transcriptPath + `",
		"cwd": "` + cwd + `"
	}`

	cmd := exec.Command(sh, scriptPath)
	cmd.Env = append(os.Environ(),
		"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"RAWCLAW_CATALOG_DIR="+catalogDir,
	)
	cmd.Stdin = strings.NewReader(payload)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("hook execution failed: %v, out: %s", err, out)
	}

	if !strings.Contains(string(out), "[rawclaw] Raw transcript history") {
		t.Errorf("expected banner output, got: %q", string(out))
	}
}

// TestIngestCmd_IndexesFreshSession_EndToEnd exercises end-to-end ingestion of
// a newly created session transcript into consolidated.db and proves it is searchable.
func TestIngestCmd_IndexesFreshSession_EndToEnd(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("HOME", cfg)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(cfg, ".claude"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(cfg, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cfg, ".cache"))
	t.Setenv("RAWCLAW_CATALOG_DIR", filepath.Join(cfg, ".local", "share", "rawclaw", "catalog"))

	cacheDir := store.CacheDir()
	if !strings.HasPrefix(cacheDir, cfg) {
		t.Fatalf("store.CacheDir() = %q not isolated inside %q", cacheDir, cfg)
	}

	sessionID := "11112222-3333-4444-5555-666677778888"
	projectDir := filepath.Join(cfg, "projects", "my-app")
	transPath := filepath.Join(projectDir, sessionID+".jsonl")

	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create Claude JSONL transcript
	jsonlContent := strings.Join([]string{
		`{"type":"user","message":{"role":"user","content":"How do I configure redis cache pool?"},"uuid":"u-101","timestamp":"2026-08-20T10:00:00Z"}`,
		`{"type":"assistant","message":{"role":"assistant","content":"Configure redis with PoolSize and MinIdleConns."},"uuid":"u-102","timestamp":"2026-08-20T10:00:05Z"}`,
	}, "\n") + "\n"

	if err := os.WriteFile(transPath, []byte(jsonlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// Write catalog entry as prime.sh would
	catalogEntry := paths.CatalogEntry{
		SessionID:      sessionID,
		TranscriptPath: transPath,
		CWD:            filepath.Join(cfg, "work", "my-app"),
		Source:         "claude",
	}
	if err := paths.WriteCatalogEntry(paths.CatalogDir(), catalogEntry); err != nil {
		t.Fatalf("write catalog entry: %v", err)
	}

	// 1. Run rawclaw ingest <session_id>
	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", sessionID)
	if err != nil {
		t.Fatalf("ingest failed: %v, out: %s", err, out)
	}

	if !strings.Contains(out, "Ingested session") || !strings.Contains(out, "2 messages") {
		t.Errorf("unexpected ingest output: %q", out)
	}

	// 2. Verify consolidated.db holds the session and messages
	con, err := store.ConnectRO(index.ConsolidatedPath())
	if err != nil {
		t.Fatalf("open consolidated store: %v", err)
	}
	defer con.Close()

	var msgCount int
	if err := con.QueryRow("SELECT message_count FROM sessions WHERE id=?", sessionID).Scan(&msgCount); err != nil {
		t.Fatalf("query session from consolidated: %v", err)
	}
	if msgCount != 2 {
		t.Errorf("session message_count = %d, want 2", msgCount)
	}

	var rowCount int
	if err := con.QueryRow("SELECT COUNT(*) FROM messages WHERE session_id=?", sessionID).Scan(&rowCount); err != nil {
		t.Fatalf("query messages count: %v", err)
	}
	if rowCount != 2 {
		t.Errorf("messages rows count = %d, want 2", rowCount)
	}

	// 3. Search query finds the freshly ingested session
	searchOut, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "--json", "redis cache pool")
	if err != nil {
		t.Fatalf("search failed: %v, out: %s", err, searchOut)
	}

	var sRes struct {
		Results []struct {
			SessionID string `json:"session_id"`
			Role      string `json:"role"`
			Snippet   string `json:"snippet"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(searchOut), &sRes); err != nil {
		t.Fatalf("unmarshal search json: %v, raw: %s", err, searchOut)
	}
	if len(sRes.Results) == 0 {
		t.Fatalf("expected search results, got 0; search output: %s", searchOut)
	}
	if sRes.Results[0].SessionID != sessionID {
		t.Errorf("hit session_id = %q, want %q", sRes.Results[0].SessionID, sessionID)
	}
}

// TestIngestCmd_Idempotent_RepeatedRunIsNoOp verifies that a repeated ingest run
// on an unchanged session is a clean no-op and does not duplicate messages.
func TestIngestCmd_Idempotent_RepeatedRunIsNoOp(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("HOME", cfg)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(cfg, ".claude"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(cfg, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cfg, ".cache"))
	t.Setenv("RAWCLAW_CATALOG_DIR", filepath.Join(cfg, ".local", "share", "rawclaw", "catalog"))

	sessionID := "22223333-4444-5555-6666-777788889999"
	projectDir := filepath.Join(cfg, "projects", "app-dup")
	transPath := filepath.Join(projectDir, sessionID+".jsonl")

	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}

	jsonlContent := strings.Join([]string{
		`{"type":"user","message":{"role":"user","content":"Implement idempotent background worker"},"uuid":"u-201","timestamp":"2026-08-21T10:00:00Z"}`,
		`{"type":"assistant","message":{"role":"assistant","content":"Idempotency guaranteed by deduplication key."},"uuid":"u-202","timestamp":"2026-08-21T10:00:05Z"}`,
	}, "\n") + "\n"

	if err := os.WriteFile(transPath, []byte(jsonlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	catalogEntry := paths.CatalogEntry{
		SessionID:      sessionID,
		TranscriptPath: transPath,
		CWD:            filepath.Join(cfg, "work", "app-dup"),
		Source:         "claude",
	}
	if err := paths.WriteCatalogEntry(paths.CatalogDir(), catalogEntry); err != nil {
		t.Fatalf("write catalog entry: %v", err)
	}

	// First ingest run
	out1, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", sessionID)
	if err != nil {
		t.Fatalf("first ingest failed: %v, out: %s", err, out1)
	}

	// Second ingest run
	out2, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", sessionID)
	if err != nil {
		t.Fatalf("second ingest failed: %v, out: %s", err, out2)
	}

	// Verify database row counts are unchanged
	con, err := store.ConnectRO(index.ConsolidatedPath())
	if err != nil {
		t.Fatalf("open consolidated store: %v", err)
	}
	defer con.Close()

	var msgCount int
	if err := con.QueryRow("SELECT message_count FROM sessions WHERE id=?", sessionID).Scan(&msgCount); err != nil {
		t.Fatalf("query session from consolidated: %v", err)
	}
	if msgCount != 2 {
		t.Errorf("session message_count = %d, want 2", msgCount)
	}

	var rowCount int
	if err := con.QueryRow("SELECT COUNT(*) FROM messages WHERE session_id=?", sessionID).Scan(&rowCount); err != nil {
		t.Fatalf("query messages count: %v", err)
	}
	if rowCount != 2 {
		t.Errorf("messages rows count = %d, want 2 (no duplicate rows)", rowCount)
	}
}

// TestIngestCmd_ConcurrentRuns verifies that multiple concurrent ingest invocations
// serialize safely without SQLite lock contention errors or corrupted state.
func TestIngestCmd_ConcurrentRuns(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("HOME", cfg)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(cfg, ".claude"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(cfg, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cfg, ".cache"))
	t.Setenv("RAWCLAW_CATALOG_DIR", filepath.Join(cfg, ".local", "share", "rawclaw", "catalog"))

	const numSessions = 8
	var sessionIDs []string

	for i := 0; i < numSessions; i++ {
		sid := fmt.Sprintf("33334444-5555-6666-7777-%012d", i)
		sessionIDs = append(sessionIDs, sid)
		projectDir := filepath.Join(cfg, "projects", fmt.Sprintf("proj-%d", i))
		transPath := filepath.Join(projectDir, sid+".jsonl")
		if err := os.MkdirAll(projectDir, 0o755); err != nil {
			t.Fatal(err)
		}
		jsonlContent := strings.Join([]string{
			`{"type":"user","message":{"role":"user","content":"Concurrent test message ` + sid + `"},"uuid":"u-` + sid + `-1","timestamp":"2026-08-22T10:00:00Z"}`,
			`{"type":"assistant","message":{"role":"assistant","content":"Response for ` + sid + `"},"uuid":"u-` + sid + `-2","timestamp":"2026-08-22T10:00:05Z"}`,
		}, "\n") + "\n"
		if err := os.WriteFile(transPath, []byte(jsonlContent), 0o644); err != nil {
			t.Fatal(err)
		}
		catalogEntry := paths.CatalogEntry{
			SessionID:      sid,
			TranscriptPath: transPath,
			CWD:            filepath.Join(cfg, "work", fmt.Sprintf("proj-%d", i)),
			Source:         "claude",
		}
		if err := paths.WriteCatalogEntry(paths.CatalogDir(), catalogEntry); err != nil {
			t.Fatalf("write catalog entry: %v", err)
		}
	}

	// Run 16 concurrent ingest operations (both unique and overlapping sessions)
	var wg sync.WaitGroup
	errCh := make(chan error, 16)

	for i := 0; i < 16; i++ {
		wg.Add(1)
		targetSID := sessionIDs[i%numSessions]
		go func(sid string) {
			defer wg.Done()
			_, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", sid)
			if err != nil {
				errCh <- err
			}
		}(targetSID)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent ingest returned error: %v", err)
	}

	// Verify all sessions were properly indexed
	con, err := store.ConnectRO(index.ConsolidatedPath())
	if err != nil {
		t.Fatalf("open consolidated store: %v", err)
	}
	defer con.Close()

	for _, sid := range sessionIDs {
		var msgCount int
		if err := con.QueryRow("SELECT message_count FROM sessions WHERE id=?", sid).Scan(&msgCount); err != nil {
			t.Errorf("session %s missing from consolidated store: %v", sid, err)
		}
		if msgCount != 2 {
			t.Errorf("session %s message_count = %d, want 2", sid, msgCount)
		}
	}
}

// TestIngestCmd_NonExistentTranscript_SkipsGracefully verifies that attempting
// to ingest a session whose transcript file does not exist yet exits 0 cleanly.
func TestIngestCmd_NonExistentTranscript_SkipsGracefully(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("HOME", cfg)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(cfg, ".claude"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(cfg, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cfg, ".cache"))
	t.Setenv("RAWCLAW_CATALOG_DIR", filepath.Join(cfg, ".local", "share", "rawclaw", "catalog"))

	sessionID := "99990000-1111-2222-3333-444455556666"
	catalogEntry := paths.CatalogEntry{
		SessionID:      sessionID,
		TranscriptPath: filepath.Join(cfg, "nonexistent", "session.jsonl"),
		CWD:            filepath.Join(cfg, "work"),
		Source:         "claude",
	}
	if err := paths.WriteCatalogEntry(paths.CatalogDir(), catalogEntry); err != nil {
		t.Fatal(err)
	}

	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", sessionID)
	if err != nil {
		t.Fatalf("ingest should not error on nonexistent transcript, got: %v, out: %s", err, out)
	}
	if !strings.Contains(out, "No active session matching") && !strings.Contains(out, "No sessions to ingest") {
		t.Logf("ingest output for non-existent transcript: %q", out)
	}
}

// TestIngestCmd_ErrorLogging verifies that logIngestError writes traces to ingest.log.
func TestIngestCmd_ErrorLogging(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("HOME", cfg)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cfg, ".cache"))

	testErr := sql.ErrConnDone
	testSID := "err-test-session-123"
	logIngestError(testSID, testErr)

	logPath := filepath.Join(store.CacheDir(), "ingest.log")
	b, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read ingest.log: %v", err)
	}

	content := string(b)
	if !strings.Contains(content, testSID) || !strings.Contains(content, "sql: connection is already closed") {
		t.Errorf("ingest.log missing error details; got: %q", content)
	}
}

// TestIngestCmd_HookChainDoesNotNestTheConsolidatedLock pins the #4 writer-fence
// bug: ingestContainerWithRetry -> EnsureFreshContainer -> SyncConsolidatedFrom
// must acquire the consolidated-store lock EXACTLY ONCE. Two independent
// flock.New() calls on the same path do not nest even within one process
// (flock() locks belong to the open file description, not the process), so a
// caller that ALSO locks before this chain runs would make every hook-
// triggered ingest hang for the fence's full wait window and then fail.
// Reproduced live before the fix: this exact test hung 40s+ and timed out.
func TestIngestCmd_HookChainDoesNotNestTheConsolidatedLock(t *testing.T) {
	_, _, sessionID, _, _ := setupFreshnessTestEnv(t)

	done := make(chan struct{})
	var out string
	var err error
	go func() {
		out, err = runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", sessionID)
		close(done)
	}()
	select {
	case <-done:
		if err != nil {
			t.Fatalf("ingest failed: %v, out: %s", err, out)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ingest hook chain hung past 5s — the consolidated lock nested (see #4)")
	}
}

func TestBulkIngestReadsEachClaudeTranscriptWorkspace(t *testing.T) {
	root := newCfgRoot(t)
	const first = "11111111-0000-0000-0000-000000000001"
	const second = "22222222-0000-0000-0000-000000000002"
	writeLiveSession(t, root, "-workspace-harbor", first, "/workspace/harbor", "harbor transcript")
	writeLiveSession(t, root, "-workspace-harbor", second, "/workspace/orchard", "orchard transcript")
	if _, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", "--json"); err != nil {
		t.Fatal(err)
	}
	con, _, err := index.OpenConsolidated()
	if err != nil {
		t.Fatal(err)
	}
	defer con.Close()
	for id, want := range map[string]string{first: "/workspace/harbor", second: "/workspace/orchard"} {
		var project, cwd string
		if err := con.QueryRow("SELECT project, cwd FROM sessions WHERE id=?", id).Scan(&project, &cwd); err != nil {
			t.Fatal(err)
		}
		if cwd != want || project != filepath.Base(want) {
			t.Fatalf("session %s stored project %q and directory %q, want %q and %q", id, project, cwd, filepath.Base(want), want)
		}
	}
}

func TestBulkIngestRepairsPreviouslyStoredWorkspace(t *testing.T) {
	root := newCfgRoot(t)
	const sid = "22222222-0000-0000-0000-000000000002"
	const cwd = "/workspace/orchard"
	path := writeLiveSession(t, root, "-workspace-harbor", sid, cwd, "orchard transcript")
	dbp := index.RefreshDBPath("claude", sid, path)
	old := source.Container{ID: sid, Path: path, CWD: "/workspace/harbor"}
	if _, err := index.EnsureFreshContainer(dbp, old, claude.New().Messages, "claude"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", "--json"); err != nil {
		t.Fatal(err)
	}
	for _, dbPath := range []string{dbp, index.ConsolidatedPath()} {
		con, err := store.ConnectRO(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		var project, got string
		err = con.QueryRow("SELECT project, cwd FROM sessions WHERE id=?", sid).Scan(&project, &got)
		_ = con.Close()
		if err != nil {
			t.Fatal(err)
		}
		if got != cwd || project != filepath.Base(cwd) {
			t.Fatalf("stored identity is (%q, %q), want (%q, %q)", project, got, filepath.Base(cwd), cwd)
		}
	}
}

func TestIngestCmd_ArchiveOnlyRefuses(t *testing.T) {
	archivetest.Setup(t, "")
	if _, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "--reindex", archivetest.ForeignBeacon); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd(t, NewRootCmd(BuildInfo{}), "", "ingest", archivetest.ForeignSession)
	if err == nil || !strings.Contains(err.Error(), "refresh archived sessions with rawclaw --all --reindex") {
		t.Fatalf("ingest archive-only session: %v, output %s", err, out)
	}
}
