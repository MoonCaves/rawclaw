# RawClaw

**Your AI already knew. It just couldn't find it.**

Every decision your agent ever made is sitting in `~/.claude/projects`. The only way back to it is `grep` — which matches the string you typed, not the decision you meant: your past self phrased it differently, the answer got folded into a compaction summary, and grep walks right past it. So your agent re-derives what it already worked out.

Here's the cost — real recall hunts from one developer's history:

| recalling one past decision | grep calls |
|---|--:|
| a deployment/auth decision | **76** |
| how PR-review state got tracked | 68 |
| where the messaging stack landed | 51 |
| a git-worktree-per-desk workflow | 49 |
| model-routing between two services | 26 |
| handling externalized tool-results | 13 |

Dozens of greps to recover one fact — and plenty still came up empty. RawClaw replaces the "grep storm" with one search that hands you the whole arc: **goal → match → resolution**.

**76 → 1.**

```bash
rawclaw "where did we land on auth"
```

---

## Claude Code deletes your history after 30 days

Claude Code removes conversation files older than ~30 days (`cleanupPeriodDays`). RawClaw keeps its own copy: sessions stay searchable and readable after the original file is gone. Results mark them `source file gone — retained history`, and `rawclaw delete` removes them for good.

Newly indexed Claude turns keep the full text of messages, thinking blocks, tool inputs, and tool results. If an older index clipped a turn, recovering the missing text requires a complete transcript copy.

Want RawClaw to track your Claude Code retention setting instead? Set `RAWCLAW_RETENTION=mirror` and sessions drop when their source file does.

## Setup: let your agents discover it

Installing the binary gives *you* the tool; `rawclaw setup` tells your **agents** about it. One
command wires a short session-start note into Claude Code, Codex, and Google Antigravity (when installed) so every
new session knows rawclaw exists and how to search with it — no hand-editing config files.

```bash
rawclaw setup        # shows the plan, asks y/N
rawclaw setup --yes  # non-interactive
```

Global by default (rawclaw searches every project); `--project` narrows the note to the current
project only. Everything else already hooked into your configs is left untouched, and re-running
never duplicates. `rawclaw setup --eject` removes exactly what setup installed — nothing more.

## What it does

Your coding agents quietly save conversations as JSONL transcripts on disk (**Claude Code** in `~/.claude/projects`, **Codex** in `~/.codex/sessions`, and **Google Antigravity** in `~/.gemini/antigravity-cli/brain`). RawClaw indexes them with SQLite **FTS5** and searches them the way you actually type. **Goose** (SQLite sessions under `~/.local/share/goose/sessions/sessions.db`, Goose v1.10.0+) is supported but opt-in — pass `--source goose` or set `RAWCLAW_GOOSE=1`; goose discovery walks the filesystem, so it never runs unless you ask.

- **Answer-first search.** Search answers immediately from the consolidated store without blocking on synchronous directory scans or reindexing. When uningested sessions or stale scopes exist, search returns what it has with an honest staleness note and nudges a background refresh; explicit flags (`--reindex`, `--dir`, `--this-project`) refresh synchronously.
- **Goal → match → resolution.** Every hit returns the session's opening (what it set out to do), the matched message in context, and the closing (what was decided) — so one result usually answers the question without opening a file.
- **All your projects and runtimes by default.** One query spans every coding session across runtimes and folders (`--this-project` and `--source` to narrow).
- **Natural phrasing works.** Multi-word queries OR their terms and rank by how many match — you don't need the exact wording.
- **Reads the full structure, shows the signal.** Subagent threads, tool calls, compaction summaries, and thinking blocks are all indexed, but search defaults to clean human conversation (`--include-tools` / `--include-subagents` to widen).
- **Built for agents too.** `rawclaw "query"` returns ranked refs with a never-silent completeness envelope; `read <ref>` returns a *bounded excerpt* instead of a whole transcript; `--json` on every command.

## Who it's for

- **Anyone who uses AI coding agents (Claude Code, Codex, Antigravity)** and wants to find a past decision in one search instead of a dozen greps.
- **AI / agent builders** who need programmatic recall of prior sessions — JSON in, JSON out.
- **CI / automation / scripts** — non-interactive, composes with `jq`/`fzf`, real exit codes.
- **Resource-constrained / self-hosted / Raspberry Pi.** A single static binary + SQLite FTS5: low RAM, no GPU, no runtime to install. Keyword search needs no network and no API key.

---

## Install

```bash
go install github.com/MoonCaves/rawclaw/cmd/rawclaw@latest
```

Or grab a release binary — no runtime dependencies, a single static binary — from the [releases page](https://github.com/MoonCaves/rawclaw/releases) and put it on your `PATH`.

RawClaw is a single static binary: pure Go, no cgo, cross-compiles to Linux / macOS / ARM. The keyword core has **no runtime dependencies, no LLM, and needs no API keys**.

---

## Keeping it current

RawClaw updates itself — the binary you install by hand is the last one you install by hand:

```bash
rawclaw upgrade            # update in place to the latest release
rawclaw upgrade --check    # report whether a newer release exists (exit 10 if so)
```

`upgrade` downloads the release for your OS/arch, **sha256-verifies it against the release's published checksums** (a mismatch aborts without touching your installed binary), then **atomically replaces** the running binary with rollback on failure. `--check` only reports — it downloads nothing and exits `10` when an update is available (so scripts can gate on it). An unstamped `dev` build won't replace itself without `--force`.

---

## Usage

```bash
rawclaw "where did we set up auth"          # search (default): ranked hits + read-refs (all projects)
rawclaw --this-project "auth"               # narrow to the current project
rawclaw ingest [session8]                    # refresh one session, or all discoverable active sessions
rawclaw read <session8>:<uuid8>             # bounded excerpt around a ref (--more/--around/--budget/--focus)
rawclaw outline <session8>                  # the session's goal → resolution arc
rawclaw                                      # browse: your most recent sessions
rawclaw --include-path <regex>              # browse only the projects whose working dir matches
rawclaw --resume <session8>                 # paste-ready resume command for that session
rawclaw --resume <session8> --fork-session  # render Claude Code's native fork command
rawclaw --stats                             # corpus overview (this project; --all for everything)
rawclaw "query" --json                      # machine-readable output for scripts/agents
rawclaw "query" --since 2026-01-01 --before 2026-02-01   # date-scoped
rawclaw --list                              # list searchable projects
rawclaw delete --yes --files <session8>     # delete a session non-interactively (--files: originals still on disk)
rawclaw version                             # print the version + build stamp
rawclaw --timeout 2m "query"                # raise the self-terminating deadline (0 disables it)
```

`rawclaw find "query"` and `rawclaw grep "query"` are aliases for `rawclaw search "query"`,
using RawClaw's query syntax. A leading `find` or `grep` is interpreted as a command; to search
for those words literally, use `rawclaw search find auth` or `rawclaw --query "find auth"`.

For Claude sessions, `CLAUDE_CLI_NAME` selects the executable in the printed resume command. When
unset, it defaults to `claude`; an explicitly empty value stays empty. Each argument is quoted as
one shell word, so executable paths and session IDs with spaces or shell-special characters remain
single arguments.

Add `--fork-session` to `--resume` to print Claude Code's native `--fork-session` command. RawClaw
only renders the command; Claude Code creates a new session ID when you run it. The fork modifier
is available for resolved Claude sessions only.

Search defaults to **answer-first**: queries answer instantly from the consolidated search store instead of waiting on a synchronous disk crawl or reindex. If recent sessions are not yet ingested (or the store is behind), search returns available hits immediately with an honest staleness note (`note: sessions not yet ingested — background ingest triggered` or `note: sessions not yet ingested — run 'rawclaw ingest' to refresh`; in `--json`, `stale: true` and an `index_stale` structured warning) and triggers a background ingest pass. When you need guaranteed synchronous freshness before searching, passing `--reindex`, `--dir`, or `--this-project` refreshes the targeted scope before answering.

If a project index is damaged, a forced rebuild replaces it only after RawClaw reads every selected transcript. When a damaged database header has a recovery journal, RawClaw leaves the files together for recovery. After resolving the reported problem, rerun the search with `--reindex`.

Bare browse (`rawclaw`) follows the same answer-first pattern from the consolidated store; use `--reindex` to bypass the consolidated store and refresh source indexes before browsing.

`rawclaw ingest [session8]` refreshes one session (full id or prefix) into the consolidated search store; without an argument it refreshes all discoverable active sessions. Before search or browse executes, rawclaw ensures that recent/active sessions (including the caller's current session, if any) have their latest appended turns folded into the consolidated store. Repeated or concurrent ingests are safe: unchanged sessions are skipped and the consolidated-store write is serialized with bounded retry.

**A search that finds nothing exits `0`** — an empty result set is a valid answer, not an error (scripts should branch on output, and reserve non-zero for real failures).

**Query tips:** a single distinctive word is sharpest · `"exact phrase"` for adjacency · `term*` for a prefix · `a NOT b` to exclude · `--include-path` / `--exclude-path` to scope by project · `--json` works on every shape.

**Built to never hang.** Every run is bounded by a self-terminating watchdog so an agent never needs an external `timeout(1)`: `--timeout 2m` raises the deadline, `--timeout 0` disables it, and `RAWCLAW_TIMEOUT` (a Go duration like `45s` or `2m`) overrides the default. The default is `30s`; exceeding the deadline exits `124` (the `timeout(1)` convention). The syncing archive verbs (`archive init/push/pull`) are the exception: their transfers are bounded by *stall* detection instead — a hung transfer dies in under a minute, a slow-but-moving push runs as long as it keeps moving (an explicit `--timeout` still applies a hard cap). `delete --yes` (alias `-y`) skips the confirmation prompt for non-interactive use; when the delete would remove original transcript files still on disk, `--yes` alone refuses — add `--files` to authorize that too.

### For agents

The surface is agent-first by default — an LLM recalls its own history without pasting whole transcripts:

```bash
rawclaw "query"                        # ranked hits, each with a copyable read-ref + completeness envelope
rawclaw read <session8>:<uuid8>        # a bounded excerpt around a ref (--more/--around/--budget/--focus)
rawclaw outline <session8>             # the goal → resolution arc, to pick where to read next
```

`--json` throughout — so an agent searches, picks a ref, and reads a bounded slice instead of its whole context on one transcript. Search is the default verb; `read` and `outline` are top-level verbs.

---

## How it works

A consolidated SQLite **FTS5** store over your transcripts that serves keyword search and browse queries. Default searches and bare browse operate answer-first: they query the consolidated store directly — executing in 0.01s store reads and ~0.3s quiet-machine search without blocking on synchronous directory scans or inline transcript parsing.

When newly written transcripts are not yet in the store, search answers immediately with existing data and appends an honest staleness note (in `--json`, `stale: true` and an `index_stale` structured warning), while triggering a detached, rate-limited background ingest (`rawclaw ingest`) to update the store out of band. Passing `--reindex`, `--dir`, or `--this-project` overrides the answer-first behavior and forces a synchronous refresh before answering.

Within a session, messages are ordered by insertion id (not timestamp, which can be non-monotonic), and shaped into the goal → match → resolution view.

For concurrency behavior and search latency under concurrent background writers, see [docs/design/bench-concurrency.md](docs/design/bench-concurrency.md), which records a harness smoke-proof measuring search latency while writers ingest transcripts concurrently.

### Optional semantic search — bring your own embedder

RawClaw is **keyword-only out of the box** — no LLM, no model, no API key; that is the whole product. Semantic search is an opt-in upgrade: configure an embeddings endpoint and pass `--vector`, and RawClaw reciprocal-rank-fuses vector hits with the keyword hits, so a paraphrase whose words never literally appear still finds the right conversation.

```bash
export RAWCLAW_EMBED_ENDPOINT=http://localhost:11434/api/embeddings   # any local Ollama
export RAWCLAW_EMBED_MODEL=nomic-embed-text
rawclaw --reindex-vectors          # embed your history once (incremental, resumable)
rawclaw "monthly billing for the paid tier" --vector   # lexical + semantic, fused
```

- **Local, fully private:** Ollama — no API key, nothing leaves your machine.
- **Hosted:** OpenAI, Voyage, or any OpenAI-compatible gateway (`RAWCLAW_EMBED_WIRE=openai` + `RAWCLAW_EMBED_KEY`).

Vectors live as BLOBs in the same single on-disk store a search reads, alongside the keyword index; cosine scoring and fusion run in pure Go — no LLM, no extra service, no numpy, no GPU. Searches use keywords by default, including when an endpoint is configured.

### Topic tags and routine verdicts — where the conversation pivoted

Every session gets tagged at its topic-change points with concept keywords, so an agent can always find the moment a conversation pivoted — `rawclaw topics "<concept>"` drops it right there.

`rawclaw tag-prep <session-id>` refreshes that exact live session through the registered transcript-source adapters before it prints. The caller does not choose Claude, Codex, Antigravity, a project, or a working directory; a newly registered source gets the same path automatically. Unchanged transcripts reuse their file watermark, while a refresh RawClaw cannot verify fails instead of returning a known-stale partial dump.

`rawclaw tag-write <session-id>` writes a subagent's structured topic segments or `--routine` verdict directly into the index. A session marked with a routine verdict sorts below equal-relevance normal hits via a shared partition at result assembly; it is never hidden, renders a visible `routine` marker, and is detailed in `--debug-search`.

`rawclaw closeout <full-session-id>` queues detached, bounded `tag-prep` -> optional headless tagger -> `tag-write` passes for a completed session. Configure the optional tagger with `~/.cache/session-search/tagger-config.json` as `{"argv":["/absolute/path/to/tagger","--model","name"]}`; its stdin is the exact prep output and its stdout must be only the JSON segment array accepted by `tag-write`. Without that file, run the printed recovery command: `rawclaw tag-prep <full-session-id>`.

### Optional transcript archive — a git remote as durable, multi-machine storage

Raw transcripts die upstream (Claude Code's ~30-day purge) and live on only one machine until they don't. The archive gives them one durable home: any private git remote (GitHub, Gitea, a bare repo over SSH — no rawclaw-specific server).

```bash
rawclaw archive init git@github.com:you/rawclaw-transcripts.git   # clone + register this machine (--name to pick the dir name)
rawclaw archive push                                              # upload this machine's Claude + Codex transcripts
rawclaw archive pull                                              # fetch the other machines' transcripts
rawclaw archive status                                            # remote, clone, last push/pull, per-machine freshness
```

The remote argument accepts a shorthand: `you/rawclaw-transcripts` (or a bare `you`, which assumes a repo named `rawclaw-transcripts`) expands to `git@github.com:you/rawclaw-transcripts.git`; `gitlab.com/you/repo` and `sr.ht/~you/repo` work too. A full URL is used as-is.

**Choosing a remote.** Any private git remote works — RawClaw runs no server of its own.
- **Most private:** a bare repo over SSH on a box you control — `git init --bare ~/archive.git` on your own server, then `rawclaw archive init ssh://you@host/~/archive.git` (or `host:archive.git`). Transcripts never leave your network and there's nothing to encrypt.
- **Convenient:** a private GitHub / GitLab / Gitea repo. Transcripts are stored **unencrypted** in the repo, so it must stay private.

After `rawclaw archive pull` refreshes the clone, it also refreshes the receiver's search indexes. If a local index is busy or unavailable, rerun `rawclaw archive pull` when it is available. A throttled pull that skips the transfer also skips indexing.

**Adding a second machine** is the same command — `rawclaw archive init <same-remote>` clones what the first machine already pushed, so its sessions are searchable immediately. Give machines that share a hostname a distinct `--name`.

Each machine gets a top-level directory in the repo (`<machine>/<source>/...`), so pushes from different machines never conflict on content; concurrent pushes are resolved with a bounded pull-rebase-and-retry. A second push moves only changed files. The local clone lives in the state dir and is a rebuildable cache — deleting it just forces a re-clone (`archive pull` rebuilds everything); a clone left broken by a kill at any point (mid-clone, mid-rebase, even a stale git lock after a power loss) is detected and rebuilt automatically on the next push or pull. Rebuilds are evidence-gated: if the broken clone still holds commits that never reached the remote, rawclaw refuses to wipe it and tells you how to recover them instead.

**Deletes propagate — but only your own, and only explicit ones.** `rawclaw delete <session8>` (or a `--before`/`--project`/`--max-messages` filter) removes the session's transcript file when it is still on disk plus rawclaw's copy (index + archive); deleting a *retained* session — one whose transcript the source tool already purged — removes only rawclaw's copy, leaving Claude Code / Codex transcript files untouched. The confirmation says which of the two you're doing; non-interactively, `--yes` alone covers retained-only deletes and a delete that removes original files requires `--yes --files`. A session removed with `rawclaw delete` is also removed from the archive on this machine's next push, so an explicit delete is never resurrected by a later pull — and once other machines pull, their search indexes drop it too (for archive scopes, gone from the archive means gone). Nothing else ever deletes from the archive: transcripts purged upstream (or pruned locally by `RAWCLAW_RETENTION=mirror`) keep their archive copies — the archive is the durable mirror. Other machines' directories are read-only from here; a delete filter that matches another machine's sessions is refused with a pointer at the origin machine.

**Cross-machine search is automatic.** After a pull, a plain `rawclaw "query"` covers every other machine's pushed sessions like local hits — labeled `<machine>/<project>`, provenance-stamped with the owning machine's id, readable and outlinable by ref. Your own machine's directory in the clone is ignored (the live local tree is fresher), so nothing ever double-counts. `--resume` on a foreign session tells you which machine it lives on and the command to run there. A machine that hasn't pushed in over a day shows up in search output as possibly stale — its results are still served.

If this machine’s last successful archive push was over a day ago, search prints a hint on stderr after returning results. Run `rawclaw archive status` to investigate. The hint uses a local timestamp and respects both archive opt-outs below.

**Staying current is automatic.** Once the archive is configured, ordinary usage keeps it fresh: after a search/read/outline prints its results, rawclaw fires a *detached* background sync (push + throttled pull) — your command never waits on the network, a hung push can never hold a tool call open, and a burst of searches starts at most one sync per five-minute window. Further searches skip the launch while the previous background sync is still running. Receipts land in `archive/autosync.log` under the state dir; set `RAWCLAW_ARCHIVE_AUTOSYNC=off` to disable the background sync, or `RAWCLAW_ARCHIVE=off` to switch the whole archive feature off (searches go local-only, nothing syncs) without touching its config. For machines that mostly run agents rather than searches, `rawclaw archive enable-timer` installs an hourly `archive push` under your user account (a launchd agent on macOS, a systemd user timer on Linux) — never wired silently, and `--eject` removes exactly what was added. Two rawclaw processes syncing at once (timer + search, two shells) is safe: a machine-wide lock serializes them, and the loser skips cleanly.

Run `rawclaw doctor` to check this machine’s last successful archive push without contacting the remote. It exits nonzero if a configured archive has never recorded a push or its last success was over six hours ago. Both timer pushes and background syncs print an overdue warning before contacting Git, so a failed clone leaves the warning in the timer or autosync log. A successful retry clears the warning.

If an older hourly timer still passes `--timeout 15m`, rerun `rawclaw archive enable-timer` to replace its registration. For a custom scheduler, use `--timeout 0` on its archive command. This lets a large first clone finish under Git’s existing transport safeguards. Archive folder names may differ from hostnames. Discovery identifies a machine by the stable ID in its manifest.


> **The remote MUST be a private repository.** Transcripts contain whatever you and your agents pasted into sessions — API keys, tokens, private code. RawClaw prints this warning at `archive init` and cannot verify a host's visibility settings for you.

### Live peek — what is that machine's agent doing *right now*?

The archive is durable, not instant. For seconds-fresh visibility, `rawclaw live` skips it entirely and reads the other machine's in-progress session over one SSH hop:

```bash
rawclaw setup live user@box-a   # auto-provision remote host, install binary & repair PATH in 1 command
rawclaw live box-a               # list box-a's recent sessions, newest first
rawclaw live box-a 3f2a91c0      # render that session's current transcript (messages written seconds ago included)
```

The machine name doubles as the ssh destination — an `~/.ssh/config` Host alias just works — or map it explicitly in the archive config (`"ssh": {"box-a": "user@10.0.0.5"}`). Run `rawclaw setup live <target>` to automatically provision the far end, install the binary, repair non-interactive PATH, and register host aliases in one step. If a remote shell lacks `rawclaw` on its non-interactive PATH, `live` fails with an actionable error pointing straight at `rawclaw setup live <machine>`. `--json` gives agents the structured form (raw message text, tool calls and all); `--tail N` widens the transcript window. The rendered transcript follows the same display posture as `read` and `outline` — tool calls stripped unless `--include-tools` asks for them. No summarizing, no interpretation.

---

## Roadmap

Where RawClaw is headed — new source formats (Codex/Gemini/opencode), semantic tuning, and the trade-offs we deliberately *won't* make — is in **[ROADMAP.md](ROADMAP.md)**.

---

## License

MIT
