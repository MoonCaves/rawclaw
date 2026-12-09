# Changelog

All notable changes to RawClaw are documented in this file.

## [Unreleased]

### Added

- Added an offline `rawclaw doctor` check for the selected archive’s last completed local push check. Scheduled pushes and autosyncs report missing or overdue checks before attempting recovery.

- Search prints an actionable hint on stderr when this machine’s last successful archive push is over a day old.

- Bulk Claude ingestion reads the workspace recorded by each transcript in a mixed project folder. Rerunning ingestion also corrects a stale cached workspace for an unchanged transcript.
- Added native filesystem directory completion for `--dir` on the root command, `search`, `find`, and `grep`.
- Added `find` and `grep` as Cobra-native aliases for `search`; use explicit `search` or `--query` when the query starts with either command name.
- Added `--fork-session` as a `--resume` modifier that prints Claude Code's native fork command; RawClaw does not run Claude Code.

### Fixed

- A cache directory ending in `.db` no longer causes search to report a missing project database.

- Claude transcript indexing preserves long text, thinking blocks, tool inputs, and tool results so searches can find terms past the previous cutoffs.

- Project-scoped search and browse include linked worktrees when their shared Git metadata is stored outside the checkout.

- Malformed `.git` pointers, invalid repository HEADs, and incomplete object or reference directories no longer assign unrelated transcripts to the same working project.

- An empty ancestor `.git/` directory no longer combines unrelated workspaces in project-scoped search and browse.

- Repeated searches reuse a Claude child transcript’s recorded working directory when the file is unchanged.
- A keyword search of a known working project keeps an empty result when the requested path excludes its recorded directories.

- A cached Claude child refreshes its workspace after the parent transcript moves projects.

- An explicit vector rebuild embeds in the foreground without starting a second worker for the same store.

- A working-directory search now refreshes matching Claude folders after a workspace rename, including directories outside Git.

- Browsing with a source and `--this-project` checks each recorded working directory before applying the limit, including when unrelated projects share a name.

- Keyword search of an explicit transcript folder filters each session by its recorded working directory, including during a forced refresh or when the shared index is unavailable.

- Path-filtered browse from the consolidated store checks recorded working directories before filling the requested page. Matching retained sessions remain eligible when directories share a project name. Sessions missing their directory keep their existing project and source eligibility.

- Keyword search applies the requested page offset once across the per-project results.

- Current-project search distinguishes unrelated projects with the same name. An explicitly selected transcript folder includes sessions whose recorded working directory differs or is missing.

- A debug search that ranks messages with reciprocal rank fusion now reports that method and its calculated JSON score.

- Debug search uses the requested source and project and explains one selected message per session lineage.

- Upgrading an obsolete project index preserves its cached sessions and schema version when a listed transcript cannot be read. Restoring the transcript allows the next rebuild to finish.
- Forced recovery of a damaged project index now preserves the original when a transcript cannot be read. Searches and consolidation also preserve SQLite journals alongside a damaged database header.

- Live Hermes and Goose searches keep hits from readable catalogs and report incomplete coverage when another catalog cannot be read.

- An explicit archive pull now refreshes foreign search indexes so newly pulled transcripts can be found on a machine that has already indexed local sessions.

- Overlapping ingest hooks now initialize a shared cache atomically. Ingest also repairs missing search triggers and inconsistent search-index rows left by earlier competing rebuilds.
- A failed source inventory leaves previously indexed sessions available without marking them missing or deleting them in mirror mode.
- Forced container searches reread live sessions and preserve retained history after the source removes a session.

- Detect new Claude subagent transcripts and workflow-agent transcripts during bounded project freshness checks.
- `topics --session` reports a database error when saved topics cannot be read. A project that has never stored topics still returns an empty result.
- RawClaw now finds Hermes sessions that have no recorded working directory, including when you look them up by session ID.
- Include the existing Hermes adapter in the shared `--source` help roster.
- Claude-only searches exclude previously indexed Hermes sessions.
- Use exact ID equality in OpenCode's registered session lookup instead of prefix matching.
- Claude Code, Codex, and Antigravity hooks handle multiline JSON and escaped characters in events, session IDs, and catalog paths. Re-run `rawclaw setup` to update installed hooks.
- Corrected consolidated-index warnings that incorrectly promised a per-project fallback during prewarm and cached tag-refresh checks.

- Resolve home-relative durable data paths on Windows by expanding the home prefix before joining path components.
- Codex incremental ingestion skips metadata and empty messages like the full reader, avoiding unnecessary full reindexing.
- Render already-resolved Hermes resume commands with `hermes --resume` instead of the Claude fallback; ordinary Hermes ID/prefix discovery remains unchanged.
- Corrected `read` help to describe capped neighboring previews, the default system-anchor cap, and `--budget`/`--with` behavior.

- Corrected the documented reader roster and the roadmap status of `--source`.
- Corrected the roadmap status of the existing `read` and `outline` `--with` options; content-hash refs remain planned.
- Made topic result headers neutral about ordering and whether the query filtered the returned topics.
- Clarified `topics --session` help: it lists all session topic segments and ignores the query, `--limit`, and `--include-path`.

- Searches, reads and outlines skip a background archive sync when an earlier detached sync is still running.

### Changed

- Project index refreshes reuse each discovered Claude transcript’s canonical path for retention and indexing, saving one filesystem path resolution per transcript per refresh.

- `topics --help` now explains that a session lookup miss may build or refresh project indexes.
- **Setup help guidance.** Disclose that Goose and Hermes shell hooks can record an empty working directory for paths containing double quotes, backslashes, or newlines; hook behavior is unchanged.
- `--resume` honors `CLAUDE_CLI_NAME` for Claude sessions and quotes each printed argument as one shell word.

## [v0.12.0] - 2026-09-02

### Added

- **Lucene / Zoekt Unified Single FTS5 Indexing & Sub-Token Decomposition.** Replaced ad-hoc routing heuristics with a single unified `messages_fts` SQLite FTS5 table with sub-token decomposition for code identifiers (`snake_case`, `camelCase`, and `/paths/`). Mixed queries containing both natural language questions and exact code symbols match stemmed intent and exact code symbols in a single unified query with 50% less disk footprint.
- **Code-Aware Pre-Tokenizer.** Added `internal/text/tokenize.go` exporting `SplitCodeIdentifier` to decompose compound identifiers into searchable components while preserving exact literal tokens.

### Changed

- **Read-Only Engine Query Enforcement.** Configured `_pragma=query_only(1)` in `store.ConnectRO` to enforce at the SQLite engine level that read-only search and browse connections cannot issue mutating statements.
- **Silent Hot-Path Logging.** Downgraded internal consolidated fence acquisition/release logging from `slog.Info` to `slog.Debug`, ensuring zero stderr noise on normal CLI and hook execution paths.

### Fixed

- **POSIX Atomic Directory Lock in LRVL Merge.** Replaced Python subshell `flock` in `scripts/lrvl-merge.sh` with POSIX atomic directory locking (`mkdir .git/merge.lock.d`) and trap cleanup, eliminating subshell hanging risks.
- **Pi Container Freshness Resolution.** Resolved symlinked and relative `projectCWD` paths before checking Pi session container freshness in `internal/index/consolidated.go`.
- **Pre-Clone Verification in Archive Bundle Import.** Added upfront `git bundle verify` before wiping existing clone targets in `internal/archive/bundle.go`.
- **Hermes DB Path Fragment Stripping.** Stripped `#<uuid>` fragment suffixes before calling `os.Stat` on SQLite database paths in `internal/cli/cmd_prewarm.go`.

## [v0.11.0] - 2026-09-02

### Added

- **Archive bundle export and 15-second cold-start seeding.** Added `rawclaw archive export-bundle <path>`
  to package the entire local transcript archive clone into a portable git bundle file, and
  `rawclaw archive init --from-bundle <path> <remote-url>` to seed new machines locally in ~15 seconds,
  bypassing multi-gigabyte WAN clones while automatically reattaching upstream remotes and stamping sentinels.
- **New runtime adapters: Hermes Agent, OpenCode, and Pi.** Added native transcript adapters and session-birth
  discovery hooks for Hermes Agent (`~/.hermes/state.db`), OpenCode & Crush (`~/.local/share/opencode/`),
  and Pi (`~/.pi/sessions/`).
- **Multi-runtime session closeout parity.** `rawclaw closeout <session_id>` provides unified closeout
  guidance and subagent delegation across all supported runtimes (Claude Code, Codex, Antigravity, Goose,
  OpenCode, and Pi).
- **Durable session catalog and catalog-first O(1) session resolution.** `rawclaw setup` now installs
  upgraded Claude Code and Codex hooks that record session metadata (`session_id`, `transcript_path`,
  `cwd`, `source`) into a flat, lightweight catalog at `~/.local/share/rawclaw/catalog` (or
  `$XDG_DATA_HOME/rawclaw/catalog`). Session resolution (`read`, `outline`, `tag-prep`, `--resume`)
  queries the catalog first for instant O(1) resolution without scanning project directories on
  disk, with stem resolution for subagents and session ID prefixes.
- **Proactive background session ingest via `rawclaw ingest`.** `rawclaw setup` hooks now trigger
  detached background ingestion (`rawclaw ingest <session_id>`) at session birth, keeping the
  consolidated search store continuously fresh so subsequent searches and reads execute against an
  already-indexed store. `rawclaw ingest [session]` is available as a top-level command for targeted
  or bulk session indexing. A single shared file lock (`flock` on `consolidated.lock`) serializes
  every write to the consolidated store — indexing, rebuilds, and tag writes alike — so concurrent
  hooks and commands can never race each other or the store's own rebuild-and-swap.
- **Routine verdict tagging and search partition.** `rawclaw tag-write --routine` records a `routine`
  verdict for standard maintenance sessions. Search results and `topics` badge routine sessions with
  a visible `· routine` marker and partition them into a lower ranking tier, allowing non-routine
  engineering discussions to surface first while keeping routine sessions fully searchable.
  `--debug-search` displays the active ranking tier (`normal` vs `routine`).
- **Vector coverage reporting and partial-embedding warnings.** When semantic search runs with an
  embedder, RawClaw measures candidate message coverage across the index. If candidate messages lack
  vector embeddings, search results and `--json` emit a structured `vector_gap` warning stating the
  exact missing count and directing the user to run `rawclaw --reindex-vectors`.

### Changed

- **Answer-first search with staleness reporting and background refresh.** Default searches (`rawclaw "query"`)
  and bare browse now answer immediately from the consolidated search store without blocking on synchronous
  transcript discovery or reindexing. When uningested sessions or stale scopes are detected, search outputs
  what is already indexed along with an honest staleness note (`note: sessions not yet ingested — background ingest triggered`
  or `note: sessions not yet ingested — run 'rawclaw ingest' to refresh`; in `--json`, `stale: true` and an
  `index_stale` structured warning) and triggers a throttled background ingest. Passing explicit `--reindex`,
  `--dir`, or `--this-project` forces a synchronous refresh before answering.
- **Consolidated single-connection browse.** Multi-project and scoped browse (bare `rawclaw`,
  `rawclaw --all`, and path-filtered browse) now answers directly from the consolidated search store
  using a single SQLite connection and SQL-level project and source filtering, avoiding the overhead
  of opening dozens of per-project database files sequentially. Ordering includes a deterministic
  session ID tiebreaker.
- **SQLite read-path tuning with 256 MiB memory-mapped I/O.** Read-only SQLite database connections
  configure a 256 MiB `mmap_size` window, serving hot database pages directly from memory-mapped
  I/O to accelerate search, read, and browse operations.
- **POSIX single-quoting for `--resume` commands.** Resume commands generated by `--resume`
  (`cd '<dir>' && <cmd>`) wrap directory paths in POSIX single quotes instead of double quotes,
  preventing accidental shell variable expansions (`$HOME`, `$VAR`) or command substitutions when
  pasted into a terminal.

### Fixed

- **Semantic index worker goroutines no longer leak on database write errors.** `VecIndex` properly
  terminates background worker goroutines if a database upsert fails mid-batch, preventing goroutine
  leaks during partial vector indexing failures.
- **Antigravity transcript parsing fidelity and scanner buffer limits.** The Antigravity adapter
  increases its line scanner buffer to 1 MB to prevent scan errors on oversized transcript records,
  prioritizes tool-call `Cwd` over configuration headers to ensure accurate workspace detection, and
  resolves subagent lineage directly from transcript records rather than history membership. Backing
  file switches (such as transitioning from `transcript.jsonl` to `transcript_full.jsonl`) cleanly
  drop stale watermarks to prevent retained sessions from falsely disappearing.
- **Goose adapter SQL identifier sanitization and error handling.** Dynamic table and column
  identifiers discovered from SQLite schemas are validated against an alphanumeric allowlist to guard
  against SQL injection on untrusted schemas. Row iteration errors (`rows.Err()`) are explicitly
  checked to prevent silent message truncation, and databases moved without SQLite WAL sidecars
  degrade cleanly to last-checkpointed state.
- **Tombstone pruning and multi-source tracking during consolidation.** Store consolidation prunes
  tombstones unconditionally so deleted sessions do not leave orphaned tombstone rows. Multi-source
  merged sessions track individual source databases (`session_sources`), updating cleanly when a
  contributing source file is purged.
- **Scope freshness honesty under lock contention.** When SQLite write locks are contended during
  background indexing passes, affected scopes are marked as stale so search results honestly report
  potential incompleteness rather than falsely claiming freshness.
- **Honest error propagation in topic segmentation checks.** `SessionHasRealSegments` propagates
  underlying SQLite query errors instead of silently swallowing errors as "no real segments".
- **CI race detector gate and source registry thread-safety.** The CI test step now runs
  `go test -race -count=1 ./...` matching the `CONTRIBUTING.md` contract, and matrices over the
  declared Go floor (`1.24.0`) and `stable` with a `CGO_ENABLED=0` build check. Synchronized the
  global source adapter registry with a `sync.RWMutex` to eliminate an intermittent data race during
  concurrent test execution.
- **`consolidate --rebuild` no longer drops history it cannot re-derive.** A rebuild refilled the
  store solely from surviving per-project indexes, so any session with no remaining source — exactly
  the purged-transcript history the store exists to keep — was silently dropped. Sessions unique to
  the store are now carried forward automatically, with the carried count reported in the command's
  output and a hard refusal if the carry-forward cannot be verified complete.
- **Merged session metadata no longer prefers stale identity.** When a session's contributions tie
  on presence, message count, and last-activity time, the merge now prefers the current absolute-path
  source identity over a legacy bare-filename one, so a stale project or working directory can no
  longer win the tie-break and stick indefinitely.
- **Consolidated store writes are now serialized against rebuilds and each other.** Indexing,
  `consolidate --rebuild`, `rebuild --from-transcripts`, and direct tag writes (`tag-write`,
  `tag-write --routine`, `tag-write --source floor`) now share one file lock, closing a window where
  a rebuild's snapshot-and-swap could silently discard a tag or verdict committed at the same moment.
  A background wait past 2 seconds logs which process is holding the store.
- **Per-project freshness watermarks are now stamped for every source, not just Claude.** Codex,
  Antigravity, and Goose indexes previously never recorded a freshness watermark, so search and
  browse against them could report "freshness unknown" indefinitely and keep nudging a background
  ingest that could never resolve the state. All indexed sources now stamp the same watermark Claude
  already did.
- **Deleting a session now removes its topic tags and verdict too.** A user delete previously left
  `topic_segment` and `session_verdict` rows behind — a summary of the deleted conversation surviving
  the delete meant to remove it.

### Changed

- **Goose discovery is now opt-in.** Goose is the only source whose discovery walks the filesystem
  and opens every candidate SQLite database it finds — expensive on a real machine, and unwanted work
  for the far larger number of users who have never run Goose. Discovery and per-directory refresh now
  run only on explicit request: pass `--source goose`, or set `RAWCLAW_GOOSE=1` to enable it every
  run. Sessions already indexed from an earlier opted-in run keep being served either way — opting out
  never hides history the store already holds.
- **Tests can no longer write to your real session store.** The Goose and Codex test suites picked up
  the machine's actual `HOME`, so a full test run could open and hold a lock on the real, multi-
  gigabyte consolidated store for the length of the suite — occasionally blocking a live `rawclaw`
  command with a lock-contention error. Both suites are now fully isolated to a temporary directory.


## [0.9.0] — 2026-08-24

### Added

- **Antigravity (Google's agent CLI) is a third `setup` target.** `rawclaw setup` now detects an
  Antigravity install and registers a PreInvocation hook that injects the discovery banner as an
  ephemeral message on a conversation's first turn — emitted as pre-encoded `injectSteps` JSON at
  install time, so the hook script needs no jq or python3 at runtime. Antigravity discards plain
  stdout from hooks (verified live with positive and negative probes), which is also why a
  hand-wired plain-text hook never worked. `setup --eject` removes exactly what setup installed and
  leaves sibling hook groups semantically intact. Searches run from inside an Antigravity session
  exclude the just-typed turn via `ANTIGRAVITY_CONVERSATION_ID`, with flag > `off` > env precedence
  and a warning when multiple runtime session variables are inherited.

- **A search hit now says what the session was ABOUT and where it ENDED UP.** A hit used to carry a
  timestamp, a session id, a project and a matched snippet — nothing that let you pick the right
  session without opening several refs. Two facts are added to the hit line. The topic label the
  tagging layer already stored rides the header (measured on the live corpus: 96.2% of messages in
  tagged sessions fall inside a labeled segment, so most hits carry one). And a `now →` line reports
  the session's most recent real activity, because a hit is a point in the MIDDLE of a conversation:
  the top hit for "adversarial review" matched on *"write me a prompt for an adversarial review"*
  while that session's actual last word was *"closeout is complete."* Both facts are looked up
  AFTER collection, fusion, sorting, dedup and capping, keyed on results already chosen, so neither
  can reach ranking — asserted by tests that build the corpus so the query word sits in the WEAKEST
  match's label and tail, the arrangement most likely to reorder results if either leaked. An
  untagged session or a machinery-only tail simply omits its line. The header stamp shortens to a
  compact marked-UTC form (`2026-06-01 10:00Z`) to pay for the width: seconds went, the `Z` stayed.
- **`browse` shows what a session is doing NOW, not only what it opened with.** "Go look at what
  the myproject desk is saying right now" was answered with the prompt that desk was given 1552
  messages ago, because a recency-ordered list previewed each session's OPENING message. The
  opening is kept — it is the session's identity and stays true forever — and the newest real
  message is added beside it as a second field, which is OpenClaw's `firstUserMessage` /
  `lastMessagePreview` split ported onto our index. Records that are only machinery are stepped
  over: tool runs, injected envelopes, the runtime's "operator stopped me" marker, and a block
  label with an empty body (a model that withholds its reasoning still emits a thinking block —
  about 99.5% of stored thinking records are that empty shell, and a row captioned `now →
  [THINKING]` tells a reader nothing). Reasoning that carries text still captions the row. When the
  whole tail is machinery the row gets no `now` line at all — honest silence beats captioning a
  session with a tool result.
- **Your history now lives in raw transcript files RawClaw owns, not only in its database.**
  Every session RawClaw indexes is copied into a transcript vault at
  `~/.local/share/rawclaw/transcripts` (or `$XDG_DATA_HOME/rawclaw/transcripts`), in the same
  JSONL shape `claude-web import` already writes. The search index becomes what it should always
  have been — a cache you can throw away. That matters because a session whose original file was
  purged upstream used to survive *only* as a database row: one corrupt or deleted index and the
  history was gone for good. Nothing to configure, and no archive required — durable retention no
  longer depends on `archive init`, which goes back to being purely a sync mechanism.
- **`rawclaw consolidate --from-transcripts` rebuilds the store from those transcripts alone.**
  Delete the index and run it: every session comes back, including the ones whose original
  transcript no longer exists anywhere on disk, still labelled as retained-but-gone. Sessions you
  deleted stay deleted — the rebuild reads the same tombstone the delete wrote. Copies of *other*
  machines' sessions are never vaulted locally, so a teammate's delete still propagates to you.
  It refuses to run when the vault holds fewer sessions than the store it would replace — on a
  machine that indexed history before the vault existed, the vault fills as sessions are
  re-indexed, and recovering less than you had is not recovery. Set `RAWCLAW_REBUILD_FORCE=1`
  when the store is known to be junk and you want it gone anyway.
- **`rawclaw delete` removes the vaulted copy too**, so "removed RawClaw's copy" stays literally
  true. The tombstone already stopped a rebuild from bringing a deleted session back; now the
  bytes go with it.

### Removed

- **The `tag-queue` command is gone.** `rawclaw tag-queue` (and its `add` / `remove`
  subcommands), the SessionEnd `tagqueue.sh` hook `setup` installed, and `tag-write`'s
  dequeue side-effect have all been removed. Sessions self-tag at closeout, which the
  SessionStart banner already instructs. A queue of stragglers earned nothing but drift —
  entries accumulated for sessions that never wrote a transcript and so could never
  resolve. The topic layer itself (`tag-prep`, `tag-write`, `topics`) is untouched.
- Upgrading is handled for you: `rawclaw setup` deletes a `tagqueue.sh` left by an earlier
  version and unregisters its SessionEnd entry, so no install is left calling a verb that no
  longer exists. The script is removed only after the settings write succeeds, so a failed
  write cannot strand a registered hook pointing at a deleted file. `setup --eject` still
  removes it too.

### Fixed

- **`tag-prep` no longer hands a tagging agent a stale consolidated snapshot.** It first refreshes
  the exact requested session through RawClaw's registered transcript-source adapters, publishes
  the result into the consolidated store, verifies the live-file watermark and published message
  count, and only then prints. The path contains no Claude/Codex/Antigravity branch and does not
  depend on the caller's working directory; a future registered source inherits it automatically.
  An unchanged transcript stays cheap through the existing file watermark. If parsing, indexing,
  or publishing the changed live source cannot be verified, the command returns an error and
  prints no stale fallback.
- **Search stops ranking injected envelopes as conversation.** A runtime writes records into a
  transcript that no person and no model authored — `<task-notification>`, `<system-reminder>`,
  slash-command plumbing, captured shell IO — and stores them with `role="user"`, so search ranked
  and displayed them as discussion. Searching "task-notification" returned raw XML blocks instead
  of the conversations about them. Tool runs were already handled this way, so the same path was
  extended rather than a second filter added: a record made only of generated material now has
  nothing left to match and drops out by the rule that already existed. The tag list is closed and
  measured, not guessed — across 34,704 live user rows, 84.6% opened with a generated marker.
  Nothing leaves the index: the records stay stored, stay readable by ref, and `--include-tools`
  puts them back in the haystack.
- **A search run inside a live session no longer hands back the caller's own prompt.** The prompt is
  the freshest, densest match for the query it contains, so it won on relevance every time — and it
  is the one record the caller already has. The exclusion is scoped to the TURN in flight, never the
  session and never the lineage: earlier parts of the same conversation are legitimate history,
  often the most relevant there is, and stay searchable. The boundary is found by a predicate over
  the whole session rather than by walking a fixed window back from the tail, because that window
  was the bug — roughly 85% of `role=user` rows are machinery, the newest human-typed record sat 65
  rows back in the session that exposed this, and a window that finds nothing silently means "do
  not exclude", so the feature was inert while every test stayed green. `--current-session off`
  still searches the live turn deliberately. An empty result that withheld rows now says so and
  names that flag, instead of sending you after a wording problem that does not exist.
- **A bare browse now honors `--include-path` / `--exclude-path` instead of silently ignoring
  them.** `rawclaw --include-path myproject --sort newest` with no query browsed the shell's working
  directory and printed "2 most-recent sessions on tmp" — one question's flags over another
  question's answer. The path flags bound WHICH projects a run covers, so like search they now
  select across projects; `--this-project` still pins the universe to the cwd, and the predicate
  then applies to that one project. A scope that matches nothing is reported as empty with its real
  boundary (`No project matches --include-path X (0 of 111 searchable)`) and exits 0 — never
  widened back out, never answered from the cwd. The header names the scope actually covered, so
  "across all projects" no longer appears over a narrowed run.
- **`topics` returns one row per conversation per label.** A long session is cut into many
  segments, and a tagger often gives several of them the SAME label — each of which was a separate
  row here, so one heavily-segmented session could fill the list (observed live: `topics "tagging"`
  returned four identical rows for one session, differing only in which message each read-ref
  pointed at). Repeats now collapse on the session's lineage root plus the label, so a resumed or
  forked session counts as the one conversation it is, and the surviving row points at that
  conversation's strongest match. A session carrying several DIFFERENT labels still gets one row
  per label. Ordering and `--limit` remain per-project, as documented.
- **The same session id is now ONE session, however many projects hold a row.** Continue a
  session from a different directory and the agent writes a second transcript under the new
  project while keeping the id; delete the first directory and durable retention keeps its row
  as a stub. `read`, `outline` and `tag` reported that as an ambiguity and advised "give a
  longer prefix" — which cannot help, because the full ids are byte-identical. The session was
  simply unreachable. Rows sharing a full id now collapse to one, preferring the row whose
  source file is still live and then the one holding more messages. A real prefix collision
  between DIFFERENT ids still raises, as it should.

### Changed

- **Search footer notes are structured warnings, not prose.** The footer used to be English the
  renderer assembled from conditions it evaluated itself, which cost twice: an agent could only
  consume it by pattern-matching prose, and the text path and `--json` path each held their own copy
  of the conditions — which is how `--json` came to report a withheld-record count while the text
  above it said "No matches". The envelope now carries a `warnings` array, each entry a stable
  `code`, the `facts` that triggered it, and the human `message`. They are built once during the
  search, so the two surfaces cannot drift apart without a test failing. Order is reading order:
  what changes your next command first (`recency_skew`, `broad_query`, `current_turn_excluded`),
  what qualifies the result set next (`scope_incomplete`, `project_spread`), the standing
  `raw_history` caveat last. `scope_incomplete` stays unconditional — the others are hints you may
  ignore, but a result set that silently omits a project reads as complete, and acting on it is
  acting on a lie.
- **The cross-project browse `--json` shape reports its scope.** Alongside `scope` and `sessions`
  it now carries `projects` (how many survived the scope flags) and echoes `include_path` /
  `exclude_path` when set, so an agent reading `sessions: []` can tell an empty corpus from a
  filter that matched no project.
- **SessionStart no longer assigns old-session tagging to the new agent.** The Claude Code and
  Codex discovery banners no longer inspect or print a pending tag queue or its session ids.
  Instead they tell the current agent to delegate its own `tag-prep` → `tag-write` closeout work
  to a background subagent whenever the user signals that the session is ending, keeping the main
  agent available.

## [0.7.1] — 2026-07-21

### Changed

- **`archive init` help and the README now steer you to a remote.** `rawclaw archive init --help`
  and the README explain the choice a first-time user actually faces: a bare repo over SSH on a box
  you control is the most private option (transcripts never leave your network, nothing to encrypt);
  a private GitHub/GitLab/Gitea repo is convenient but stores transcripts **unencrypted**, so it
  must stay private. Both also note that adding a second machine is the same `init` command, and
  that machines sharing a hostname need a distinct `--name`. Docs only — no behavior change.

## [0.7.0] — 2026-07-20

### Added

- **`setup` now points at the optional transcript archive.** After wiring the discovery hooks,
  `setup` prints one non-blocking line pointing at `rawclaw archive init <your-private-repo>` — so
  the cross-machine backup/sync feature is discoverable without `setup` ever provisioning it (it
  wires local hooks; `archive init` stays a separate, opt-in step). Never a prompt.
- **`archive init` accepts a remote shorthand.** `user/repo` expands to
  `git@github.com:user/repo.git`, a bare `user` to `git@github.com:user/rawclaw-transcripts.git`,
  and `host/user[/repo]` (GitLab, Codeberg, sourcehut, …) likewise — always to the SSH form, since
  rawclaw runs git with credential prompts disabled. A full URL (`git@…`, `https://…`, `ssh://…`)
  is used as-is. The resolved remote is printed so you see exactly what it became.

## [0.6.1] — 2026-07-20

### Fixed

- **`setup`'s discovery hooks now fire regardless of PATH.** The generated SessionStart/SessionEnd
  hook scripts gated on a bare `command -v rawclaw`. On any machine whose hook PATH doesn't include
  the binary's directory (e.g. `~/.local/bin` when it isn't on a non-login shell's PATH), that gate
  failed and the hook silently no-opped: `setup` reported success, but the discovery banner never
  printed and the agent never learned rawclaw was installed. `setup` now bakes the binary's
  absolute path into each hook (resolved via `os.Executable`), falls back to a `command -v` PATH
  lookup if that path later moves (a reinstall or package upgrade), and degrades to a silent no-op
  only when neither resolves. A hook that was wired but dead now fires. Re-run `rawclaw setup` to
  refresh the installed hooks.

## [0.6.0] — 2026-07-20

### Added

- **Topic tags and verdicts now sync across your machines.** Tags — the topic segments a session
  is split into, plus a `routine` verdict — used to live only in each machine's local index. They
  now ride the transcript archive: each machine writes its tags to per-machine files beside its
  transcripts, `archive push`/`pull` carry them, and a pull ingests every other machine's tags. If
  two machines tag the same session differently, ingest keeps one deterministic winner and surfaces
  the disagreement in `rawclaw archive status` — and every machine's tag file is retained, so
  nothing is lost. Agent tagging labor now travels with the archive the way raw transcripts already
  do.

### Fixed

- **Codex accepts the rawclaw discovery banner again.** On Codex, `setup`'s SessionStart hook
  printed a `[rawclaw]…` banner that Codex's hook parser rejected as invalid JSON (it treats stdout
  starting with `[` as a JSON object), so the banner was silently dropped. The Codex hook now
  delivers the banner as a proper SessionStart hook-JSON object; Claude Code is unchanged. Re-run
  `rawclaw setup` to refresh the installed hook. (Uses `python3` for the JSON encoding; if it's
  absent the banner is skipped rather than erroring the hook.)
- **The tagging queue only accepts sessions that produced a transcript.** Claude Code fires
  SessionEnd for ephemeral sessions too — opened and closed without a message ever landing —
  which flooded the queue with hundreds of ids per day that nothing could resolve. The
  SessionEnd hook now checks the `transcript_path` Claude Code hands it and queues only when
  that file exists on disk. Pure mechanics, no judgment: a real session has a transcript, an
  ephemeral one doesn't. Re-run `rawclaw setup` to refresh the installed hook script.

## [0.5.0] — 2026-07-19

### Added

- **Automatic topic tagging: a SessionEnd queue behind `rawclaw setup`.** `setup` now wires a
  second Claude Code hook: on SessionEnd the finished session is queued for topic tagging
  (`rawclaw tag-queue add`, called by the installed `tagqueue.sh`), and the SessionStart banner
  lists the queue so the next session's agent tags what's pending (`tag-prep` → `tag-write`; a
  successful `tag-write` dequeues its session). Tagging happens on its own, agent to agent —
  no human closeout discipline needed, and rawclaw itself still calls no model. New verb:
  `rawclaw tag-queue` (bare = list pending as 8-char ids, silent when empty; `add` is the hook's
  entry point, idempotent; `remove` skips a session that won't resolve or isn't worth tagging;
  `--json` on the listing). The queue is a plain-text file in the state dir, one session id per
  line. Codex keeps SessionStart only — its SessionEnd event surface is unverified, so nothing
  is registered there that might never fire. `setup --eject` removes both scripts and both
  entries, same symmetry as before.

- **Positional session delete: `rawclaw delete <session8>` (or the full id).** Deletes exactly
  that one session — same dry-run-first plan, same y/N prompt (`--yes` works), same tombstone and
  receipts as a filter delete. Sub-8-char prefixes must match a full id exactly; a prefix
  matching two sessions deletes neither (refused, exit 1); an unknown id is a clear error, exit
  1; a session that lives only in another machine's archive is refused with the origin-machine
  pointer. Retained sessions (source file already purged) are deletable by id too. This makes the
  README's `rawclaw delete --yes <session8>` example true.
- **`--all` in the folder-scoped shapes.** Bare browse and `--stats` now honor `--all`: browse
  merges the most recent sessions across every project (newest first, per-row project label,
  `--json` scope-tagged); the corpus stats aggregate no longer needs a history-bearing `--dir`.
  The "No transcript history for --dir …" hint now names both escapes: `--list`, or `--all` for
  every project. `--this-project` wins over `--all`, as it already did for stats.
- **Delete provenance note.** After a real delete rawclaw states what was removed: the session's
  transcript file plus rawclaw's copy (index + archive) for live sessions; for retained-only
  deletes, rawclaw's copy alone — Claude Code / Codex transcript files untouched. The same
  sentence lives in `delete --help` and the README.

- **Transcript archive (tracer): `rawclaw archive init <remote-url>` + `rawclaw archive push`.**
  Any private git remote becomes durable, multi-machine storage for raw transcripts: init clones
  the repo (an empty remote works — it is born on the first push), registers the machine under a
  human-readable top-level dir (`--name`, default the sanitized hostname; a committed manifest
  maps the dir to a stable machine id, and init refuses a dir already claimed by a different
  machine), and prints a hard the-remote-must-be-PRIVATE warning. Push mirrors the Claude + Codex
  transcript trees into `<machine>/<source>/...`, copying only changed files (size + mtime +
  content-fingerprint quick check); nothing changed = no commit. Concurrent pushes from other
  machines are absorbed by a bounded pull-rebase-and-retry loop (never a force-push, never a
  clone left mid-rebase). Unconfigured, the feature is off: `archive push` is a clean no-op
  pointing at init.
- **Live peek: `rawclaw live <machine> [session-prefix]`.** "What is the agent on that machine
  doing right now" — one direct SSH hop that lists the machine's recent sessions (newest first,
  Claude + Codex, ages computed on the far end so clock skew never lies) or renders one
  in-progress session's current transcript, messages written seconds ago included. The archive
  is never touched. The machine name is the ssh destination by default (an `~/.ssh/config` alias
  just works); the archive config's optional `"ssh"` map overrides it per machine. Degrades with
  distinct, actionable errors: unresolvable machine name, unreachable ssh, no rawclaw on the
  remote's non-interactive PATH (with the install one-liner), or a remote rawclaw too old to
  serve. `--json` for agents (raw message text, tool calls and all); `--tail N` to widen the
  transcript window. The human render follows the same display posture as `read`/`outline` —
  tool calls stripped by default, `--include-tools` to render them. No summarization.

- **Cross-machine search: `rawclaw archive pull` + transparent foreign scopes.**
  Pull refreshes the local clone (a deleted/corrupt clone is simply re-cloned; `--throttle`
  honors a 5-minute stamp-file window for background callers, an explicit pull always runs).
  From then on a plain `rawclaw "query"` covers every other machine's pushed sessions like
  local hits: each foreign machine dir is enumerated as extra search scopes (own dir excluded,
  so local sessions never double-count), indexed through the existing ingest paths into
  archive-namespaced cache dbs, and provenance-stamped with the owning machine's id from the
  dir's committed manifest. Hits are labeled `<machine>/<project>`; `read`/`outline` resolve
  foreign refs like any local ref; `--resume` on a foreign session degrades to a clear
  run-it-there hint naming the machine. A machine silent for over a day is reported through the
  existing stale-scope posture ("N stale — results may be incomplete") with its results still
  served.

- **`rawclaw archive status`** — an offline freshness report: remote, local clone (and whether it
  is usable), this machine's last successful push and pull, and one line per machine dir with the
  time new content last arrived. Wording is honest about what the clone can know: an idle machine
  with nothing new to push and a dead one look identical from here, so no machine is ever labeled
  stale/dead — the only warning raised is for what THIS machine knows first-hand, its own sync
  stamps going overdue (no successful push/pull sync in over a day; a verified-nothing-to-push
  run counts as a successful sync). Search's possibly-out-of-date posture for silent machines is
  unchanged.
- **Deletes propagate to the archive — own sessions, explicit deletes only.** A session removed
  with `rawclaw delete` (file gone + tombstone recorded) is also removed from the archive on this
  machine's next push, so an explicit delete is never resurrected by a later pull. On the OTHER
  machines, the next pull + search reindex drops the session from their archive-replica dbs too:
  for archive scopes the synced clone is the source of truth and absence is authoritative, so an
  owner's delete can never be resurrected by a replica's index. Absence alone never deletes
  LOCALLY: upstream purges and `RAWCLAW_RETENTION=mirror` prunes keep their archive copies — the
  archive is the durable mirror. Foreign machine dirs are read-only from every box: a delete
  filter reaching another machine's archived sessions is refused with a pointer at the origin
  machine, and foreign replica dbs can never enter the tombstone path.

### Changed

- **The delete confirmation says which copy dies — and `--yes` alone no longer removes
  original files.** A delete reaching live sessions (original transcript files still on disk)
  prompts with "This removes rawclaw's copy (index and archive) and the original session
  transcript files. Confirm with your user." and the receipt matches; retained-only deletes
  keep the rawclaw's-copy-only prompt and receipt. Non-interactively, `--yes` alone now covers
  retained-only deletes only — a delete that removes original files errors (exit 2) unless
  `--yes --files` authorizes it. `--dry-run` is unchanged.
- **Archive transfers are stall-bounded, not wall-clock-capped.** `archive init/push/pull`
  (and the background autosync) now run with the wall-clock watchdog off by default and catch
  hangs the way rsync/curl do — stall detection: `http.lowSpeedLimit/lowSpeedTime` for HTTP(S)
  remotes and ssh keepalives (`ServerAliveInterval`/`CountMax`, layered onto any existing
  `GIT_SSH_COMMAND`) for SSH remotes. A hung transfer dies in ~30–60s; a slow-but-moving
  multi-GB first push runs to completion. An explicit `--timeout` / `RAWCLAW_TIMEOUT` still
  applies a hard cap.
- **One seam for user-facing time.** All user-facing timestamps now render through a single
  policy package: agent-parsed surfaces (search results, the outline header, the live list and
  stream, `--json` fields) are marked UTC — RFC3339 `Z`, or `HH:MM:SSZ` for bare clocks — and
  human surfaces (`archive status`) are local time with the zone abbreviation. The outline
  header previously rendered unmarked local time and the live stream an unmarked UTC clock;
  both now carry explicit markers.
- **Empty query coaching.** `rawclaw ""` (or an all-whitespace query) prints a distinct
  "Empty query…" line pointing at bare browse and `--all`, instead of the no-matches coaching.
- **Delete abort exit code.** Answering `n` (or EOF) at the delete prompt still prints
  "Aborted; nothing deleted." but now exits 1 so scripts can distinguish an abort from a
  completed delete; `--dry-run` stays exit 0.

### Fixed

- **Timer install/eject hardening.** A launchd reinstall whose registration fails now restores
  the previous working timer instead of leaving none; eject checks by CONTENT that the
  plist/units were written by rawclaw before disabling or deleting a same-named file; on Linux,
  install records where the systemd units landed so a later `XDG_CONFIG_HOME` change can't
  strand them at eject time.
- **Folder guard: a directory merely holding loose `.jsonl` files is no longer treated as a
  transcripts dir by implicit discovery.** A bare `rawclaw` run from a folder like `/tmp` used
  to index that folder itself into the cache. Location-based discovery (the known Claude Code /
  Codex dirs and recorded cwds) is untouched; indexing an arbitrary jsonl-bearing folder now
  requires the explicit `--dir` opt-in.
- **Kill-safety across the whole push sequence.** A push killed at any point — mid-copy, before
  the commit, before the push, during the rebase, even mid-`git clone` — now leaves a clone the
  next push fully recovers on its own: a clone interrupted mid-creation is detected
  (completed-clone sentinel) and rebuilt; leftover mid-rebase/mid-merge state is aborted, and a
  clone whose HEAD stays unresolvable after recovery is rebuilt outright; a stale
  `.git/index.lock` left by git itself dying (power loss, process-group kill) is aged out after
  15 minutes while fresh locks stay honored. The remote never sees partial state beyond git's
  own commit atomicity.
- **Rebuild only with proof, recover under a dying watchdog.** The wipe-and-reclone recovery
  path now refuses to destroy anything it cannot prove disposable: before any rebuild the clone
  is checked for commits the remote lacks (a stranded, unpushed sync) and the rebuild is refused
  with instructions instead of eating them; a sentinel-less but structurally complete clone
  (created before the sentinel existed) is adopted in place — the marker is stamped — rather
  than wiped, where "complete" demands a finished checkout (resolvable branch HEAD AND a clean
  status — a clone killed mid-checkout has the former but not the latter, and adopting it would
  let the next push commit a tree missing every other machine's dir); `archive init` refuses to
  wipe a leftover clone that still holds unpushed commits (config lost after a sync committed
  but before it pushed); and the mid-rebase/mid-merge abort runs on its own short-deadline
  context, so the watchdog cancelling a verb mid-recovery can no longer make a recoverable
  wedge look like corruption and trigger a destructive re-clone.
- **Replica reconciliation only from a verified, quiescent clone.** Because absence from the
  clone is now authoritative for archive scopes, search-time replica ingest is gated twice: a
  clone without the completed-clone sentinel (torn, or not yet adopted) is not enumerated at
  all, and while a sibling sync holds the machine-wide lock (a pull may be mid-rebase, with the
  worktree half-rewritten) enumeration serves the previously built scope dbs without
  reconciling — foreign sessions can no longer transiently vanish from search mid-sync.

## [0.4.0] — 2026-07-18

### Added

- **`rawclaw setup`** — one command to wire the discovery hook into your agent runtimes: a short
  session-start note teaching agents rawclaw exists and how to call it. Targets Claude Code
  (always) and Codex (when its config dir exists — never created for you). Global by default
  (honors `$CLAUDE_CONFIG_DIR` / `$CODEX_HOME`); `--project` writes to the current project's own
  config instead (Codex project installs print a trust-gating note). `--yes` for non-interactive
  use. Sibling hooks in the same config files are never touched; re-running replaces rawclaw's
  own entry, never duplicates it.
- **`rawclaw setup --eject`** — symmetric removal: the hook script, rawclaw's config entries, and
  any directories left truly empty; a config file that still holds anything else survives intact.
  Known limitation: Codex may keep a stale per-hook trust-state row in its own config (its format
  is undocumented and deliberately left alone).

## [0.3.0] — 2026-07-18

### Added

- **Durable retention — your history outlives Claude Code's 30-day cleanup.** When a source tool
  purges a transcript, RawClaw now keeps its indexed copy: still searchable and readable, labeled
  `source file gone — retained history` in results (keyword and semantic paths both). Controlled by
  `RAWCLAW_RETENTION` (`keep`, the default, or `mirror` for the old drop-on-purge behavior; mirror
  governs live scans only — retained history is removed by `rawclaw delete` alone). Sessions carry
  origin provenance (machine / source tool / source path), the groundwork for cross-machine search.
- **`rawclaw delete` reaches retained sessions** — the plan lists them as
  `(retained, source file already gone)` and a real delete tombstones them permanently.

### Fixed

- Search is read-only: retention bookkeeping happens at indexing, so repeated searches never write
  to (or slow down on) archived project databases.
- The one-time in-place database upgrade is kill-safe: interrupted at any instant, the next run
  completes the provenance backfill with no rebuild and no lost rows.
- Purged-source discovery now covers Codex session groups too, not only Claude projects.

## [0.2.0] — 2026-07-17

### Added

- **Multi-source recall via a pluggable `Source` port** — the index no longer knows a transcript's
  on-disk format. A small port (enumerate sessions → stream ordered messages) feeds the FTS5 index,
  and each agent CLI is an adapter behind it. Ships with two: **Claude Code** (`~/.claude/projects`)
  and **Codex** (`~/.codex/sessions/**/rollout-*.jsonl`). `--source claude|codex` scopes a search to
  one tool, or search across both at once; refs, `read`/`outline`, ranking, and the completeness
  envelope are identical regardless of source.
- **Codex-aware `--resume`** — prints the paste-ready `codex resume <id>` for a Codex hit (and the
  `claude --resume` form for a Claude hit).
- **Topic layer** — `rawclaw tag` records agent-supplied topic segments for a session (RawClaw itself
  calls no model — the agent feeds the tags in), and `rawclaw topics` surfaces them on demand as a
  delayed-disclosure fallback when an ambiguous keyword search buries the right segment. Topic tags
  never pollute the primary search ranking.
- **Drowning-steer** — when a query's terms are corpus-common (so relevance ranking is near-useless),
  the agent envelope says so and steers toward a narrower query instead of returning a confident wrong
  top hit.

### Changed

- **Agent-first is now the only surface.** The default output is the machine-readable agent envelope;
  the separate human-formatted view and the bundled skill were removed — `read` / `outline` are
  top-level verbs and `--help` is the documentation. `--json` remains for scripted use.

## [0.1.0] — 2026-06-20

Initial release.

### Added

- **Agent-first search by default** over Claude Code transcripts (`~/.claude/projects/*.jsonl`) —
  `rawclaw "query"` returns ranked refs wrapped in a never-silent completeness envelope (which scopes
  searched / empty / skipped / stale, and whether more matches exist). SQLite FTS5, a single static Go
  binary, no LLM, no API key.
- **Freshness + project-spread signals** — a recency hint surfaces a buried "what just happened" match,
  and a spread line flags when hits cross multiple projects.
- **All projects by default** (`--this-project` to narrow, `--list` to enumerate); boolean
  operators (`a NOT b`, `x OR y`), `"exact phrase"`, `term*` prefix, and date / role / path /
  `--min-messages` scoping.
- **Top-level `read` / `outline` verbs** — `read <session8>:<uuid8>` returns a bounded excerpt around a
  ref, `outline <session8>` its goal → resolution arc. Refs are source-stable (survive reindex and
  transcript appends), ambiguity is rejected git-style, reads are whole by default with an opt-in
  `--budget` ceiling, `--more` / `--around` / `--focus` operate on the same ref, and any trim emits the
  literal recovery command — never silent.
- **`--json` on every command** for scripted and agent use.
- **Session lifecycle** — `archive` and `delete` (filter-gated, dry-run-first, confirm-before-delete)
  with a tombstone so a delete survives reindex.
- **`--debug-search`** — an honest, LLM-free scoring explainer (the real bm25 / coverage / sort ranking).
- **LLM-free titles + noise filtering** — a session's title comes from its first substantive message,
  and low-signal messages are filtered from previews without ever dropping the session.
- **Optional semantic tier** — RRF keyword + vector search: a bring-your-own embedder reciprocal-rank-fused
  with the keyword hits, pure-Go cosine, off by default (keyword search needs no model or network).
- **Self-update** — `rawclaw upgrade` (alias `update`) downloads the latest release for your
  OS/arch, sha256-verifies it against the release's published checksums (a mismatch aborts
  without touching the installed binary), and atomically replaces the running binary with
  rollback on failure; `rawclaw upgrade --check` reports whether a newer release exists
  (exit 10) without downloading anything.
- **`version` command + `--version` flag** — print the build stamp (version / commit / date)
  injected via ldflags at release time.
- **Self-terminating `--timeout` watchdog** — every run is bounded by a hard wall-clock deadline
  so an agent never needs an external `timeout(1)`; default 30s, `--timeout 0` disables it,
  `RAWCLAW_TIMEOUT` overrides the default, and exceeding the deadline exits 124.
- **`delete --yes`** (alias `-y`) — skip the y/N confirmation prompt for non-interactive use.

### Fixed

- **`browse` no longer deadlocks** on the single-connection read pool: session rows are now
  drained and the cursor closed before per-session preview queries run, instead of issuing a
  second query while the first cursor still holds the only connection.
- **`read` / `outline` session resolution** resolves a bare session UUID to its parent
  session rather than false-tripping the ambiguity guard against that session's own subagent
  transcript (which shares the UUID prefix).

[0.1.0]: https://github.com/MoonCaves/rawclaw/releases/tag/v0.1.0
