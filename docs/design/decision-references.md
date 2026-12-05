# Decision references

Source: created here as a catalog of verified upstream material; the linked immutable files own the patterns.

## Hermes source help roster (2026-11-18)

Source: created here as a factual documentation-adaptation record; linked immutable `MoonCaves/rawclaw@2e391b6af9901fb2e260a7552f05b68621437719` files own the facts ([MIT](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/LICENSE)).

- Builtin roster/order: [sources.go26–33](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/sources/sources.go#L26-L33) registers Claude, Codex, Antigravity, Goose, Pi, OpenCode, Hermes; [source.go80–101](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/source.go#L80-L101) preserves insertion order.
- Hermes identity/default construction: [hermes.go23–36](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/hermes/hermes.go#L23-L36) and [hermes.go50–57](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/hermes/hermes.go#L50-L57) supply `hermes`, default roots and registration without an opt-in callback.
- Discovery/default eligibility: [scopes.go40–69](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/scopes/scopes.go#L40-L69) selects registered sources and checks nonnil opt-in callbacks; [goose.go58–87](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/goose/goose.go#L58-L87) supplies the Goose opt-in caveat.
- Existing surrounding help wording: [cli_options.go174](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/cli/cli_options.go#L174-L174) supplies the unchanged default-search statement and Goose caveat; the adaptation appends the already implemented Hermes ID in builtin order.

This list adaptation documents existing behavior; it adds no discovery/default choice and has no literal full-help donor. Original `1d99790` REJECT remains preserved. Revised commit `594efa09c9f32e432d2deb5efa233df5e13b1319` received normal pre-push gate APPROVE for the exact range `2e391b6af9901fb2e260a7552f05b68621437719..594efa09c9f32e432d2deb5efa233df5e13b1319` (diff `ad04fba1da8a`) and was published as draft PR #171. That receipt covers only the exact range above; every subsequent diff, including this note correction, requires its own normal gate evaluation before push and publication.
## POSIX FIFO fixtures for shell-hook tests

The shell-hook tests create a private named pipe with the POSIX utility and mode `0600`, using the same fixture operation as the donor. They compare the observed mode before and after the hook. [Upstream implementation](https://github.com/openclaw/crabbox/blob/e9c4d594f537c71abee372d05c50c8f4259cb03d/internal/providers/machine0/backend_test.go#L997-L1000) · [MIT license](https://github.com/openclaw/crabbox/blob/e9c4d594f537c71abee372d05c50c8f4259cb03d/LICENSE)

## Native filesystem directory completion (2026-11-18)

Source: `sigstore/cosign` at immutable revision `0743bfcff5f81ec49ffcea2f61b98938f6ba70ec` supplies the proposed application call unit; `spf13/cobra` at `88b30ab89da2d0d0abb153818746c5a2d30eccec` (v1.10.2) owns the native mechanism.

- Actual local-directory caller: [`sigstore/cosign`, `cmd/cosign/cli/options/load.go` lines 33–35](https://github.com/sigstore/cosign/blob/0743bfcff5f81ec49ffcea2f61b98938f6ba70ec/cmd/cosign/cli/options/load.go#L33-L35) declares a local string `dir` flag and executes `_ = cmd.MarkFlagDirname("dir")`, explicitly ignoring the annotation error.
- Copied unit: only that `MarkFlagDirname` call, adapting receiver `cmd` to `root`. RawClaw retains its existing flag declaration, default, help and option storage. Cosign's adjacent `MarkFlagRequired("dir")` is an independent annotation and is not adopted; RawClaw's `--dir` remains optional. Neither the whole `AddFlags` method nor Cosign's required-directory product behavior is copied.
- Caller license: [Cosign Apache-2.0, `LICENSE`](https://github.com/sigstore/cosign/blob/0743bfcff5f81ec49ffcea2f61b98938f6ba70ec/LICENSE), Copyright 2021 The Sigstore Authors in the caller header. Full caller and license bytes were independently fetched before the proposed adoption.
- Native API: [Cobra `shell_completions.go` lines 81–98](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/shell_completions.go#L81-L98), `MarkFlagDirname` attaches the directory annotation to an existing flag.
- Directive contract: [Cobra `completions.go` lines 75–80](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/completions.go#L75-L80) and [lines 416–423](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/completions.go#L416-L423) map the annotation to `ShellCompDirectiveFilterDirs`.
- Mechanism license: [Cobra Apache-2.0, `LICENSE.txt`](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/LICENSE.txt). Complete source and license bytes were fetched before implementation.

This record precedes the proposed code correction and is not publication or gate approval. The earlier mechanism-only and separately composed `CheckErr` candidates remain rejected; their gate records are preserved. The selected Cosign call ignores the result and does not source `CheckErr`, a general ignored-error policy, or equivalence to Cobra's test helper `assertNoErr`.

The bounded adoption targets RawClaw's existing root/shared `--dir` flag, also used by `search` and its `find`/`grep` aliases. Cobra delegates directory discovery to shell filesystem completion. No session-ID or known-project catalog enumeration is added, and unrelated subcommands are outside this change.

## OpenCode registered full-ID lookup equality (2026-11-18)

Source: `MoonCaves/rawclaw` at immutable revision `e0420b85a30f2b4f562d72e531bcab64f23b6aa9`, [MIT](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/LICENSE).

- Equality mechanism: [`internal/source/hermes/hermes.go` lines 86–90](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/source/hermes/hermes.go#L86-L90), specifically the bound `WHERE id = ?` query.
- Interface and caller correspondence: [`internal/source/source.go` lines 60–61](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/source/source.go#L60-L61) defines full-ID lookup; [`internal/cli/cli.go` lines 675–683](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/cli/cli.go#L675-L683) retains exact returned IDs without parent/subagent metadata.
- Retained tests: the same-codebase donor [`TestHermesAdapter_Lookup`, lines 101–114](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/source/hermes/hermes_test.go#L101-L114) and destination [`TestLookup`, lines 208–222](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/source/opencode/opencode_test.go#L208-L222) already exist and remain unchanged. Keeping these existing donor tests waives no source-test requirement; neither test pins prefix rejection.

The adoption replaces only the two approximate predicates in OpenCode's registered lookup with the donor's equality unit, adapting existing table/column/scan bindings. OpenCode's existing singular-to-plural fallback on query/scan error and its metadata projection remain unchanged; they are not attributed to Hermes. Removing a singular prefix hit can expose that existing fallback. The CLI's UUID-shaped admission remains unchanged, so this does not add native `ses_*` CLI lookup support. Complete source and license bytes were independently fetched before the prospective source ACK and edits. This source record is not gate approval or a claim of persistent prefix-regression coverage.

## OpenCode proper-prefix lookup rejection test (2026-11-21)

Two tests in `keon/algorithms` each insert the single key `apple`. One finds `apple`. The other rejects its proper prefix `app`. [Upstream tests, lines 91–100](https://github.com/keon/algorithms/blob/9d9d822875f938d921032f220f7721ce653e0e20/tests/test_data_structures.py#L91-L100) · [MIT license, copyright 2017 Keon](https://github.com/keon/algorithms/blob/9d9d822875f938d921032f220f7721ce653e0e20/LICENSE)

RawClaw's OpenCode fixture contains `ses_root1` and `ses_sub1`. The additional assertion in `TestLookup` rejects `ses_root` alongside the existing exact-hit and unrelated-miss checks. [SQLite fixture, lines 80–92](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/opencode/opencode_test.go#L80-L92) · [Existing test, lines 208–222](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/opencode/opencode_test.go#L208-L222)

| Pinned upstream file | SHA-256 |
| --- | --- |
| `tests/test_data_structures.py` | `293d525ad809f393c1440a290a5fd4e95a8d3a1475032230d608b3f89bd15e4a` |
| `LICENSE` | `f676cbf8e504df7f12c9628ab17dddf686671d785f2a9f403098f29fadde4a96` |

## Expand the user data home before relative data paths (2026-11-12)

- Repository: `rjarry/aerc`, immutable revision `db342821ee09094c0919cb7d59f14ef98e5458d4`.
- Data-directory sequencing: [`lib/xdg/xdg.go` lines 54–68](https://github.com/rjarry/aerc/blob/db342821ee09094c0919cb7d59f14ef98e5458d4/lib/xdg/xdg.go#L54-L68). With no XDG override, line 63 expands `~/.local/share`; line 65 then joins the resolved data home and relative data components.
- Expansion context: [`lib/xdg/home.go` lines 17–38](https://github.com/rjarry/aerc/blob/db342821ee09094c0919cb7d59f14ef98e5458d4/lib/xdg/home.go#L17-L38). Its helper behavior differs from RawClaw and is not copied.
- License: [MIT](https://github.com/rjarry/aerc/blob/db342821ee09094c0919cb7d59f14ef98e5458d4/LICENSE), Copyright (c) 2018–2019 Drew DeVault and 2021–2022 Robin Jarry. Pinned source, helper and license fetched on 2026-11-12.

The candidate adoption is limited to expanding the default user-data home before joining relative data paths. RawClaw retains its existing namespace, subdirectory and `ExpandHome` behavior; the intermediate data variable is inlined. The donor's Darwin location, absolute-path detection, initial variadic join, and current-user fallback are not adopted. This source was found after the local correction. It is a source record, not a gate verdict or native Windows runtime result.

## Expand home before joining path components (2026-11-12)

- Repository: `sipeed/picoclaw`, immutable revision `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`.
- Composition: [`pkg/agent/instance.go` lines 585–598](https://github.com/sipeed/picoclaw/blob/bbf6893ca7afad27f1d00a0f5a45982a549c6ed6/pkg/agent/instance.go#L585-L598), specifically line 597: `return filepath.Join(expandHome(defaults.Workspace), "..", "workspace-"+id)`.
- Helper context: [lines 788–800](https://github.com/sipeed/picoclaw/blob/bbf6893ca7afad27f1d00a0f5a45982a549c6ed6/pkg/agent/instance.go#L788-L800) resolves a leading tilde using `os.UserHomeDir`.
- License: [MIT](https://github.com/sipeed/picoclaw/blob/bbf6893ca7afad27f1d00a0f5a45982a549c6ed6/LICENSE), Copyright (c) 2026 PicoClaw contributors. Source and license fetched independently on 2026-11-12.

The canonical provenance gate rejected this candidate because workspace resolution did not supply the same user-data-directory role. The donor helper's missing-home and general tilde behavior also differs from RawClaw and is not copied. This source was found after the local correction; it remains a research record rather than the selected attribution. It does not establish native Windows execution or provenance-gate approval.

## Lifetime lock for detached archive autosync

A foreground trigger checks the existing five-minute token, obtains a nonblocking file lock, rechecks the token, and passes the held file to its detached worker. Closing the parent’s copy leaves ownership with the worker until it exits. The existing Git archive transfer lock remains in place.

- Both platform handoffs follow the Daedalus installation lock. Unix passes the open file through Go's extra descriptor list. The receiving worker marks the descriptor close-on-exec before starting Git. Windows opens the lock with no sharing, marks its handle inheritable, and passes it through Go's explicit additional-handle list. [Unix handoff and close-on-exec](https://github.com/anchor-inference/daedalus/blob/b5e217706126876985682ab1b21de7699f855afe/desktop/lockpass_unix.go#L13-L55) · [Windows handoff](https://github.com/anchor-inference/daedalus/blob/b5e217706126876985682ab1b21de7699f855afe/desktop/lockpass_windows.go#L18-L34) · [Exclusive Windows open](https://github.com/anchor-inference/daedalus/blob/b5e217706126876985682ab1b21de7699f855afe/desktop/lock_windows.go#L11-L26)
- RawClaw passes exactly one extra Unix descriptor. The hidden worker uses the marker only to prevent propagation to descendants. It makes no authorization or archive decision based on an inherited descriptor. The Windows worker needs no handle identifier. The native process handle list limits inheritance to the named children. [Go process startup](https://github.com/golang/go/blob/9f5405cb10388d27afa4b6c774bca19017a64c3a/src/syscall/exec_windows.go#L441-L490)
- The nonblocking flock, close-on-error and child ownership after closing the parent's descriptor also appear in Beads. [Acquire](https://github.com/gastownhall/beads/blob/c9d5848a9f844883f269ec59442bb95a0fdc5311/internal/storage/dbproxy/util/flock.go#L27-L48) · [Nonblocking flock](https://github.com/gastownhall/beads/blob/c9d5848a9f844883f269ec59442bb95a0fdc5311/internal/lockfile/lock_unix.go#L14-L27) · [Transfer test](https://github.com/gastownhall/beads/blob/c9d5848a9f844883f269ec59442bb95a0fdc5311/cmd/bd/proxied_local_identity_lifecycle_linux_test.go#L465-L510) · [MIT license](https://github.com/gastownhall/beads/blob/c9d5848a9f844883f269ec59442bb95a0fdc5311/LICENSE)
- The Windows open also appears in [davidmz/owysync](https://github.com/davidmz/owysync/blob/0258bc2c2347b1383e27ea420ce5816685e13dba/internal/localfs/lock_windows.go#L13-L28). [MIT license](https://github.com/davidmz/owysync/blob/0258bc2c2347b1383e27ea420ce5816685e13dba/LICENSE)
- The existing [archive pull](https://github.com/MoonCaves/rawclaw/blob/09062f76704df8a1223570c40ce5eb9d86e339ec/internal/archive/pull.go#L28-L44) checks freshness before and after acquiring ownership. The autosync path keeps its existing [clock and token rules](https://github.com/MoonCaves/rawclaw/blob/09062f76704df8a1223570c40ce5eb9d86e339ec/internal/archive/autosync.go#L24-L55).
- The held/released assertions follow [uvwt/agentdock's process lock test](https://github.com/uvwt/agentdock/blob/96cbbfcbb94f768b115e404f077b5f9eac5e6d43/internal/fs/processlock/lock_test.go#L11-L26). [Apache-2.0 license](https://github.com/uvwt/agentdock/blob/96cbbfcbb94f768b115e404f077b5f9eac5e6d43/LICENSE)

- The detached read-triggered synchronizer in ctx-optimize uses a per-store `.autosync.lock`. RawClaw places that name in its existing archive state directory beside the transfer lock. [muthuishere/ctx-optimize name and path](https://github.com/muthuishere/ctx-optimize/blob/91fa9d74b53e4f3ba04054bcc147ea2f3d14cb3c/internal/app/autosync.go#L95-L112) · [Filename](https://github.com/muthuishere/ctx-optimize/blob/91fa9d74b53e4f3ba04054bcc147ea2f3d14cb3c/internal/app/autosync.go#L23-L29) · [MIT license](https://github.com/muthuishere/ctx-optimize/blob/91fa9d74b53e4f3ba04054bcc147ea2f3d14cb3c/LICENSE)
- The native contender test follows Kubetail’s killed-holder sequence: observe readiness, probe while held, kill and wait, then reacquire. It holds a separate input-pipe writer until after waiting for the worker and tests the grandchild's liveness through that pipe. [kubetail-org/kubetail test](https://github.com/kubetail-org/kubetail/blob/73eb1a148ccae0971c7f32b48e373689176dcbfe/apps/desktop/sidecar/internal/lib/filelock/filelock_test.go#L73-L104) · [Apache-2.0 license](https://github.com/kubetail-org/kubetail/blob/73eb1a148ccae0971c7f32b48e373689176dcbfe/LICENSE) · [Daedalus pipe ownership across Wait](https://github.com/anchor-inference/daedalus/blob/b5e217706126876985682ab1b21de7699f855afe/desktop/native.go#L197-L226) · [Go's live pipe-reader check](https://github.com/golang/go/blob/9f5405cb10388d27afa4b6c774bca19017a64c3a/src/os/exec/exec_test.go#L968-L981)

MIT notices for the adapted lock operations ([Daedalus license](https://github.com/anchor-inference/daedalus/blob/b5e217706126876985682ab1b21de7699f855afe/LICENSE))

> MIT License
>
> Copyright (c) 2026 Aleksandr Tikhonov
>
> Copyright (c) 2025 Beads Contributors
>
> Copyright (c) 2026 David Mzareulyan
>
> Copyright (c) 2026 Muthukumaran Navaneethakrishnan
>
> Permission is hereby granted, free of charge, to any person obtaining a copy
> of this software and associated documentation files (the "Software"), to deal
> in the Software without restriction, including without limitation the rights
> to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
> copies of the Software, and to permit persons to whom the Software is
> furnished to do so, subject to the following conditions:
>
> The above copyright notice and this permission notice shall be included in all
> copies or substantial portions of the Software.
>
> THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
> IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
> FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
> AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
> LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
> OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
> SOFTWARE.

## Temporary HOME and XDG fixture isolation

- Repository: `cisco-ai-defense/defenseclaw`.
- Immutable revision: `6b6888d75e09c1134e0dfd3a874bec9b318cac42`.
- Pattern: [`internal/testenv/home.go`, lines 27–34](https://github.com/cisco-ai-defense/defenseclaw/blob/6b6888d75e09c1134e0dfd3a874bec9b318cac42/internal/testenv/home.go#L27-L34).
- Temporary caller: [`internal/config/bundled_mcp_test.go`, lines 32–34](https://github.com/cisco-ai-defense/defenseclaw/blob/6b6888d75e09c1134e0dfd3a874bec9b318cac42/internal/config/bundled_mcp_test.go#L32-L34).
- License: [Apache-2.0](https://github.com/cisco-ai-defense/defenseclaw/blob/6b6888d75e09c1134e0dfd3a874bec9b318cac42/LICENSE); source header credits Cisco Systems, Inc. and its affiliates, 2026.

The upstream helper redirects HOME and durable XDG data to the same fixture home:

```go
t.Setenv("HOME", home)
t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
```

The caller supplies `home := t.TempDir()`. The same helper bytes are present at introduction commit `1060b05d3c0d37fcf4e9c98435ee2ac5a4f5007c` (2026-07-16) and the revision above. Source and license were fetched and independently checked on 2026-11-05.

This source was discovered after the initial local fixture correction. The subsequent provenance annotation records adoption of the verified upstream pattern now; it does not claim the original correction was copied from this source.

## Archive and scopes fixture subset

The 2026-11-05 extraction applies only the HOME-relative XDG data assignment and its temporary HOME binding to existing fixtures in `internal/archive/archive_test.go`, `internal/archive/archivetest/archivetest.go`, and `internal/scopes/scopes_test.go`. The copied assignment is literal from `internal/testenv/home.go` line 34; the caller's `home := t.TempDir()` binding is literal from `internal/config/bundled_mcp_test.go` line 33. Each destination records its own immutable copy-site citation and `Prior-Art` trailer. Supervisor ACKed this exact nine-statement scope after independently matching the pinned sources and license.

This is a narrow archive/scopes fixture adoption. It does not cover the 47 direct `XDG_DATA_HOME` `t.TempDir()` assignments in other fixture files, or the contract files and contract edits excluded from the PR114 extraction. It does not establish whole-suite XDG isolation. The upstream source was discovered after the initial local fixture diagnosis; the citations document this later adoption and do not change that chronology.

## Direct temporary XDG data fixtures

- Exact statement: `t.Setenv("XDG_DATA_HOME", t.TempDir())`.
- Immutable source: [`dundee/gdu` `pkg/remove/trash_error_test.go`, lines 116–116](https://github.com/dundee/gdu/blob/4361b09ccc5850413bfec35bb2b904d96d2e5cb7/pkg/remove/trash_error_test.go#L116-L116), in a concrete `*testing.T` test.
- License: [MIT](https://github.com/dundee/gdu/blob/4361b09ccc5850413bfec35bb2b904d96d2e5cb7/LICENSE.md), Copyright 2020-2021 Daniel Milde.
- Source SHA256: `5364b655973b1cc64ba6c890c35358a84810315d31682309cf658badbb13fc1b`; license SHA256: `613e9144d1403bba9553d64daf6a5e28d4c6bd9fabed81da80efaf91eb573dad`.

The source and license were fetched and independently checked on 2026-11-05. This records prospective adoption now, not provenance of the earlier held correction. Scope is only 46 direct fixture statements in 11 existing test files under `internal/agentproto` and `internal/view`, each immediately after an existing HOME assignment. Contract files, contract rows, assertions, imports, system messages, and the separate Cisco archive/scopes fixtures are excluded. Each copied statement carries an immutable copy-site citation and each target file its own `Prior-Art` trailer.

The isolated statement uses standard-library APIs available at RawClaw's Go 1.24 floor; no gdu dependency or its module's Go 1.26 floor is adopted. Existing fixtures are nonparallel in the inspected source. This narrow adoption does not establish whole-suite XDG isolation.

## Claude resume executable selection and shell argument quotation

Source: `git/git` at immutable revision `b8242b093d9e941a34460d715e3ce616a34ac3fe`; the linked upstream files own these patterns.

- [`connect.c` lines 1406–1408](https://github.com/git/git/blob/b8242b093d9e941a34460d715e3ce616a34ac3fe/connect.c#L1406-L1408): select an environment-provided executable, defaulting only when the variable is absent.
- [`quote.c` lines 11–48](https://github.com/git/git/blob/b8242b093d9e941a34460d715e3ce616a34ac3fe/quote.c#L11-L48): single-quote a shell word and escape embedded single quotes and exclamation points.
- [`quote.c` lines 85–95](https://github.com/git/git/blob/b8242b093d9e941a34460d715e3ce616a34ac3fe/quote.c#L85-L95): quote every argument before composing the command.
- License: [GPL-2.0, `COPYING`](https://github.com/git/git/blob/b8242b093d9e941a34460d715e3ce616a34ac3fe/COPYING). Source and license fetched on 2026-11-05.

Applicability is limited to PR108's `claudeExecutable`, `shellQuoteExecutable`, and whole-vector quotation in `ResumeCommand`. The Go adaptation uses `os.LookupEnv` with `CLAUDE_CLI_NAME`/`claude`, immutable strings and `strings.NewReplacer`, and a slice loop plus `strings.Join`; it does not reproduce Git's C buffer/alias handling. This is a prospective source record for extraction onto current main; it does not establish new provenance for the earlier commits, cover unrelated parser or claim logic, or grant general permission to reuse Git. License recording establishes neither incompatibility nor legal clearance.

## Hermes native resume CLI

Source: `NousResearch/hermes-agent` at immutable revision `d8c79e4b6b8c63e6c40167ff95ec28e7b1fee189`; the linked upstream files own this CLI contract.

- [`hermes_cli/_parser.py` lines 179–181](https://github.com/NousResearch/hermes-agent/blob/d8c79e4b6b8c63e6c40167ff95ec28e7b1fee189/hermes_cli/_parser.py#L179-L181): defines `--resume` / `-r` with a session argument.
- [`pyproject.toml` lines 586–587](https://github.com/NousResearch/hermes-agent/blob/d8c79e4b6b8c63e6c40167ff95ec28e7b1fee189/pyproject.toml#L586-L587): declares the `hermes` executable at `hermes_cli.main:main`.
- [`hermes_cli/main.py` lines 3021–3025](https://github.com/NousResearch/hermes-agent/blob/d8c79e4b6b8c63e6c40167ff95ec28e7b1fee189/hermes_cli/main.py#L3021-L3025): promotes top-level resume/continue without a subcommand to chat.
- License: [MIT, `LICENSE`](https://github.com/NousResearch/hermes-agent/blob/d8c79e4b6b8c63e6c40167ff95ec28e7b1fee189/LICENSE), Copyright (c) 2025 Nous Research. Source and license fetched on 2026-11-05.

This records the native `hermes --resume SESSION` interface for prospective adoption in RawClaw's existing resume command table. It does not cover session discovery, ID/prefix resolution, archive source support, shell quotation, executable overrides, or the separate `hermes resume` alias. It does not claim that earlier RawClaw changes were copied from this source, retroactively approve the held candidate, or grant implementation or provenance-gate approval.

## Existing RawClaw resume assertion sources

Source: `MoonCaves/rawclaw` at immutable revision `2e5b6573555d3fc01aa844fe5ecc88e4b90cf334`; the linked immutable files own these existing historical test patterns.

- [`internal/cli/tagrefresh_test.go` lines 121–128](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/cli/tagrefresh_test.go#L121-L128) and [138–141](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/cli/tagrefresh_test.go#L138-L141): authoritative metadata fixture and resume invocation; [145–147](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/cli/tagrefresh_test.go#L145-L147): command-substring assertion.
- [`internal/cli/cmd_root_ux_test.go` lines 117–129](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/cli/cmd_root_ux_test.go#L117-L129): anonymous JSON result, decode and scalar string-field equality.
- [`internal/source/resume_executable_test.go` lines 35–59](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/source/resume_executable_test.go#L35-L59): hostile argv fixtures and command equality; [61–79](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/source/resume_executable_test.go#L61-L79): per-source argv equality.
- [`internal/source/source_test.go` lines 18–42](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/source/source_test.go#L18-L42) and [47–59](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/internal/source/source_test.go#L47-L59): hostile CWD fixtures and per-source command equality.
- License: [MIT, `LICENSE` lines 1–21](https://github.com/MoonCaves/rawclaw/blob/2e5b6573555d3fc01aa844fe5ecc88e4b90cf334/LICENSE#L1-L21), Copyright (c) 2026 MoonCaves. Complete source and license bytes fetched on 2026-11-05.

This records historical assertion patterns for prospective reuse, not independent evidence of native Hermes semantics. A prospective adaptation must identify exact copied blocks and explain source/session/CWD fixture substitutions, JSON options and the decoded `Scope` to `Command` field substitution at each copy site. Use separate text and JSON cases, a complete literal command expectation and a command-substring check without adding text-frame expectations. Do not import the unrelated adapter-Lookup assertion or its registration.

RawClaw's existing generic `ResumeCommand` quotes each source's argv without a Hermes-specific quoting branch. The Hermes native CLI source above covers its executable/option contract, not quotation; the existing shell-quotation source retains its stated scope. Any adoption is limited to fixture/field wiring through existing generic behavior; it must not introduce quoting or runtime rules. These sources establish no native arbitrary-ID acceptance. Exact adaptations still require source-before-edit ACK, three-way review and the ordinary provenance gate. This entry neither establishes provenance for PR131 or its held donor, reverses their HOLD, authorizes implementation, nor grants general same-repository source eligibility.

## Native hook publication boundaries (2026-11-06)

These bounded native hook sources show distinct state and dispatch contracts. None of the inspected chains establishes a complete session-catalog record followed by no-clobber ownership and ownership/error-dependent ingest or fallback.

### Gentle AI Claude review hook

At [`Gentleman-Programming/gentle-ai` revision `3ea08cdfbdce671053c82377a4365915799abe57`](https://github.com/Gentleman-Programming/gentle-ai/tree/3ea08cdfbdce671053c82377a4365915799abe57), [`internal/components/agenthooks/claude.go` lines 46–56](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/internal/components/agenthooks/claude.go) configures a Claude SessionStart/Stop command. The inspected handler at [`internal/cli/review_stop_hook.go` lines 33–48, 117–160, 331–350, 358–384](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/internal/cli/review_stop_hook.go) parses typed hook input but persists review-baseline/reminder identities. It reads and updates the existing reminder record, treats corrupt JSON as missing, and writes through [`internal/components/filemerge/writer.go` lines 29–33, 92–143, 252–304](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/internal/components/filemerge/writer.go), whose publication replaces the destination by `os.Rename`. This is mutable review state, not complete session metadata with no-clobber ownership or dependent ingest.

- [`go.mod` lines 1–3](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/go.mod) declares Go 1.25.10. License: [MIT, `LICENSE`](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/LICENSE), Copyright (c) 2025 Gentleman Programming.

### Engram Claude host-session binding

At [`Gentleman-Programming/engram` revision `2c71ca11bc198eb5cf52a12d6a44032c616d3b54`](https://github.com/Gentleman-Programming/engram/tree/2c71ca11bc198eb5cf52a12d6a44032c616d3b54), [`plugin/claude-code/hooks/hooks.json` lines 29–38](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/plugin/claude-code/hooks/hooks.json) registers SessionStart binding. The handler reads the hook session ID and calls `hostbind.Publish`; the caller discards publish errors ([`cmd/engram/hook_bind.go` lines 33–71](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/cmd/engram/hook_bind.go)). [`internal/hostbind/hostbind.go` lines 33–43, 45–81](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/internal/hostbind/hostbind.go) stores PID/start/session_id/updated_at in a PID-keyed JSON file and publishes by rename replacement. [`internal/hostbind/hostbind_test.go` lines 34–45](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/internal/hostbind/hostbind_test.go) explicitly expects sess-b to replace sess-a for the same PID. This is a mutable host-session locator, not complete catalog metadata with ownership-dependent ingest.

- [`go.mod` lines 1–3](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/go.mod) declares Go 1.26.10. License: [MIT, `LICENSE`](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/LICENSE), Copyright (c) 2026 Alan Buscaglia.

### Engram Codex Windows UserPromptSubmit

At the same Engram revision, [`plugin/codex/hooks/hooks.json` lines 41–49](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/plugin/codex/hooks/hooks.json) defines the UserPromptSubmit hook with a Windows PowerShell dispatcher. Its encoded command resolves to `scripts\run-native-hook.ps1`; [`plugin/codex/scripts/run-native-hook.ps1` lines 8–41](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/plugin/codex/scripts/run-native-hook.ps1) reads the first-line `engram-windows-hook-command-v1` marker from Codex `config.toml`, validates the rooted executable path, and invokes `hook codex-user-prompt-submit`. [`cmd/engram/main.go` lines 920–922](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/cmd/engram/main.go) and [`cmd/engram/hook_claude.go` lines 75–77](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/cmd/engram/hook_claude.go) dispatch to the handler.

In [`cmd/engram/hook_codex.go` lines 24–28, 53–87, 366–380](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/cmd/engram/hook_codex.go), the first-prompt helper creates and closes an empty `O_CREATE|O_EXCL` marker; the result selects ToolSearch fallback. With valid project authority, resolved runtime identity, and nonempty prompt/session ID, the handler POSTs to `/prompts` independently of whether the marker is new or already exists. The marker is not completed catalog JSON and its result does not dispatch catalog ingest. The source test at [`cmd/engram/hook_codex_test.go` lines 547–580](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/cmd/engram/hook_codex_test.go) asserts two prompt posts across two handler calls; this test was inspected, not run.

RawClaw's comparator is its shell hook publication and ownership dispatch in [`internal/cli/setup.go` lines 26–61](https://github.com/MoonCaves/rawclaw/blob/efb62d1687ab409002f14b463a327720735905f4/internal/cli/setup.go#L26-L61): a completed JSON entry is hard-linked into place and the claimed/existing/absent cases select ingest or exit. The generic [`paths.WriteCatalogEntry` in `internal/paths/paths.go` lines 122–162](https://github.com/MoonCaves/rawclaw/blob/efb62d1687ab409002f14b463a327720735905f4/internal/paths/paths.go#L122-L162) also publishes by rename, so the comparison is scoped to the shell-hook ownership contract, not every catalog helper. The Codex finding above is limited to the inspected Windows UserPromptSubmit route; it makes no claim about all Codex paths or the absence of another donor.

The two upstream module declarations do not establish incompatibility of separable standard-library code with Go 1.24. The source record makes no implementation, runtime, approval, or closure claim.

#### Full-file SHA256 ledger

All hashes below are for complete files fetched from the immutable revisions cited above. Retain the linked MIT license notice if a substantial portion is copied.

| Repository | File | SHA256 |
| --- | --- | --- |
| MoonCaves/rawclaw | `internal/cli/setup.go` | `88057095f725f6511837122a955b00af4b49657e1cf77e3953fe73750e3a9a8a` |
| MoonCaves/rawclaw | `internal/paths/paths.go` | `4ec65e2aed2311fa489b28fa3b89b6efb61d29e3a9ae0c2f77511657c772d133` |
| gentle-ai | `internal/components/agenthooks/claude.go` | `d6ac1ca2b667e2d353f85962f37c30da1b20678a9c419caac59f86b58eaf872d` |
| gentle-ai | `internal/cli/review_stop_hook.go` | `d15fd767b349b5683acfe767fb66348f306b4c497c8ce0219ad2185cb9bd7ac3` |
| gentle-ai | `internal/components/filemerge/writer.go` | `7940af9374b8a2bd9ea0d1eca519acafe98fe302cc4f5dbf54e7a8a75d7b02bd` |
| gentle-ai | [`go.mod`](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/go.mod) | `4ec66689d196bf08d2dbbee4c8dcc3b1367b9a96a668ec4b1cfd18099b813574` |
| gentle-ai | [`LICENSE`](https://github.com/Gentleman-Programming/gentle-ai/blob/3ea08cdfbdce671053c82377a4365915799abe57/LICENSE) | `2806e215dd306b614fe3211e24186652c7d56c1a57340537fc8f2f6822bc74f5` |
| engram | `plugin/claude-code/hooks/hooks.json` | `4dd00b7d9f6f841dc0b05ad3411fdb12f7c005a1cc343ce08dc92e2aefdaeb04` |
| engram | `cmd/engram/hook_bind.go` | `02d552d7206fc61f856ca156b0ce2948de7fdc43255e09904617cc2453ce31d4` |
| engram | `internal/hostbind/hostbind.go` | `eb37f4d7858c9bfa468c1c9227145d9bcb378e6b8f6123f3d6779b372c639afd` |
| engram | `internal/hostbind/hostbind_test.go` | `b5f898116022cabfe2a88ca29ed3b99db79fa4bf12f08a1dd9adcce40847890f` |
| engram | `plugin/codex/hooks/hooks.json` | `463cb77fc10111f6fc8ed7955750db3e407c2c26428aaa3daa504fdf5cb132c5` |
| engram | `plugin/codex/scripts/run-native-hook.ps1` | `7504826bae4037230e4c83fa1b25170fe5442adc4d83859c04d4b07cac82517f` |
| engram | `cmd/engram/main.go` | `16882536e73e146a80dae5bcd8f340e15c35300257ea1fccfa4d5d5953a1dc68` |
| engram | `cmd/engram/hook_claude.go` | `0f94f8dbe0c808f21f983d4ead11f23f5ab5b017b1c97e1f94f0bdd059ae7b88` |
| engram | `cmd/engram/hook_codex.go` | `2fe369cc1137f00176dda2424f9bc70918a8a172e9be3f8f8f1e9bfe1d86e5f2` |
| engram | `cmd/engram/hook_codex_test.go` | `2bd02eac0dc7ee4d827b6aa70ecfa5ce19be884d3b0898b9fb4e4fecfeed5c03` |
| engram | [`go.mod`](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/go.mod) | `4a3ad075945ecd6bc1caf89e79b0469eca11707865adb0e714cacbc193949f9c` |
| engram | [`LICENSE`](https://github.com/Gentleman-Programming/engram/blob/2c71ca11bc198eb5cf52a12d6a44032c616d3b54/LICENSE) | `09608597ddda4e5f9033ac407a0d401986d96376c47f6d46789ca38db672dc15` |

## Explicit native Claude session forks

Source: `openclaw/openclaw` at immutable revision `6d7347b2da3f3ea44a85ac6fd7f3c15d9ab2caf8`; the linked upstream files own the decisions below.

- [`extensions/anthropic/cli-backend.ts` lines 254–257](https://github.com/openclaw/openclaw/blob/6d7347b2da3f3ea44a85ac6fd7f3c15d9ab2caf8/extensions/anthropic/cli-backend.ts#L254-L257) configures Claude's resume arguments and `forkArg: "--fork-session"`.
- [`src/agents/cli-runner/helpers.ts` lines 421–425](https://github.com/openclaw/openclaw/blob/6d7347b2da3f3ea44a85ac6fd7f3c15d9ab2caf8/src/agents/cli-runner/helpers.ts#L421-L425) checks explicit resume plus fork intent, rejects a backend without a fork argument, and appends that argument.
- [`src/agents/cli-runner/helpers.system-prompt-resume.test.ts` lines 53–69](https://github.com/openclaw/openclaw/blob/6d7347b2da3f3ea44a85ac6fd7f3c15d9ab2caf8/src/agents/cli-runner/helpers.system-prompt-resume.test.ts#L53-L69) tests marked fork versus subsequent ordinary resume. The adaptation selects session-fork assertions and excludes checkpoint behavior.
- [The same test file, lines 75–77](https://github.com/openclaw/openclaw/blob/6d7347b2da3f3ea44a85ac6fd7f3c15d9ab2caf8/src/agents/cli-runner/helpers.system-prompt-resume.test.ts#L75-L77) asserts the unsupported-fork error; checkpoint-only lines 70–74 are excluded.
- License: [MIT, `LICENSE` lines 1–21](https://github.com/openclaw/openclaw/blob/6d7347b2da3f3ea44a85ac6fd7f3c15d9ab2caf8/LICENSE#L1-L21), Copyright (c) 2026 OpenClaw Foundation. The full notice is retained in `internal/source/NOTICE.openclaw`.

Production source and license were fetched and independently checked on 2026-11-06. Full-file SHA256: backend `82c6719a27aa8fddfbfdccfee4071ca0cdf61c783ee6bdfedc04647e05525f78`; helper `abcfe709bc13adb10aa8fce399c339ef8819ec654fabf566ae11a893ec7aca74`; license `9efd316ecf1c4c60f6fd5d26433142fff2b6794d7d328e9bc6179b29bf9c82a4`.

The Go port specializes `useResume=true` in a resume-only API and keeps RawClaw's existing argv builder and shell renderer. Only a known Claude source receives the configured fork capability; the ordinary unknown-source fallback does not confer it. CLI changes pass the explicit option and errors through existing selected local and foreign matches, preserving ambiguity, metadata guards, source-filter rejection and archive origin guidance. RawClaw renders a command; this source record does not establish native execution or creation of a new session ID. No OpenClaw package, checkpoint feature, transcript copying or new discovery policy is adopted.

## Reading optional session topics

Netronome [compares the full SQLite error string for each optional table](https://github.com/autobrr/netronome/blob/200757072afce58ca0e0442984cff6860fa4360d/internal/database/user.go#L199-L202) and [returns other database errors](https://github.com/autobrr/netronome/blob/200757072afce58ca0e0442984cff6860fa4360d/internal/database/user.go#L34-L38). RawClaw uses the same comparison with its `topic_segment` table. [Netronome license](https://github.com/autobrr/netronome/blob/200757072afce58ca0e0442984cff6860fa4360d/LICENSE).

Grafana [compares the exact missing-table diagnostic](https://github.com/grafana/grafana/blob/71ceb636f6405679f02c5f57c7fe222c801cad3b/pkg/services/sqlstore/migrator/sqlite_dialect.go#L167-L173) when a SQLite table is optional and propagates other failures. RawClaw uses this distinction for the unqualified `topic_segment` query. Its [pinned Go driver formats the SQLite message with the error description and numeric code](https://github.com/modernc-org/sqlite/blob/b8975b7dcf269f7c09929073c1feb64701066f41/conn.go#L626-L640). SQLite's [view regression](https://github.com/sqlite/sqlite/blob/c2aa8e3875907d84540af7624534e326b26b82ee/test/view.test#L89-L99) shows how a missing source table causes a different diagnostic when the view itself exists. [Grafana license](https://github.com/grafana/grafana/blob/71ceb636f6405679f02c5f57c7fe222c801cad3b/LICENSE) · [Driver license](https://github.com/modernc-org/sqlite/blob/b8975b7dcf269f7c09929073c1feb64701066f41/LICENSE) · [SQLite dedication](https://github.com/sqlite/sqlite/blob/c2aa8e3875907d84540af7624534e326b26b82ee/LICENSE.md).

## Crush SQLite reader source candidate (2026-11-06)

Source: `kenn-io/agentsview` at immutable revision `5f877363f3a7b911e73dc391692c66cd835da7be`; the linked files own these patterns.

- [`internal/parser/crush.go` lines 440–504](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/internal/parser/crush.go#L440-L504) selects original message IDs and parts, orders by `created_at, rowid`, scans rows and calls its message builder; [lines 507–521](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/internal/parser/crush.go#L507-L521) retains the row ID as `SourceUUID`.
- [Lines 547–585](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/internal/parser/crush.go#L547-L585) extract nested `data.text` and reasoning into content; [lines 588–637](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/internal/parser/crush.go#L588-L637) decodes nested tool-call and tool-result data into separate structures.
- License: [MIT, `LICENSE` lines 1–21](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/LICENSE#L1-L21), Copyright (c) 2026 Kenn Software LLC. Retain its notice when copying substantial portions.
- Complete-file SHA256: `internal/parser/crush.go` `532bc3cf8414bb961d12fdc248f287af74c438c25c56a22b5e465087283fac17`; `LICENSE` `ffb1006bf3c32ec8da3ad6c5f693d8516eecb355df848a694332fa13174a77d4`.

The source [imports](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/internal/parser/crush.go#L3-L19) `encoding/json/v2`, `gjson` and project-local types/helpers, and [go.mod line 3](https://github.com/kenn-io/agentsview/blob/5f877363f3a7b911e73dc391692c66cd835da7be/go.mod#L3-L3) declares Go 1.27.3. This does not establish Go 1.24 compatibility of an extracted unit; no build was run. Compiled dependencies are not runtime services.

Tool calls/results remain separate from joined text; flattening them into RawClaw's message model is unresolved. This entry records a candidate, not a complete or approved adapter, and does not adopt its discovery, lineage, driver, fallback or unrelated decisions. Any later port requires exact source-before-edit ACK, scoped citations, review and the ordinary gate; no native Crush implementation code is copied here.

## Crush typed registry reader source candidate (2026-11-06)

- Source: `vshulcz/deja-vu@b097f6ed9ad3e2024dadb6980127b1f0d570355e`; [`internal/sources/crush.go` lines 49–68](https://github.com/vshulcz/deja-vu/blob/b097f6ed9ad3e2024dadb6980127b1f0d570355e/internal/sources/crush.go#L49-L68) decodes `projects` into typed `path`/`data_dir` fields with `encoding/json` v1 (import at [line 5](https://github.com/vshulcz/deja-vu/blob/b097f6ed9ad3e2024dadb6980127b1f0d570355e/internal/sources/crush.go#L5-L5)); read/decode errors return `nil`.
- [Lines 70–89](https://github.com/vshulcz/deja-vu/blob/b097f6ed9ad3e2024dadb6980127b1f0d570355e/internal/sources/crush.go#L70-L89) add `<path>/.crush` fallback for an empty `data_dir` and select existing nonempty `crush.db` paths; [`crush_test.go` lines 307–359](https://github.com/vshulcz/deja-vu/blob/b097f6ed9ad3e2024dadb6980127b1f0d570355e/internal/sources/crush_test.go#L307-L359) cover explicit `data_dir`, path fallback, stale paths and absent registry (source inspected; the complete upstream suite was not run).
- License: [MIT, `LICENSE` lines 1–21](https://github.com/vshulcz/deja-vu/blob/b097f6ed9ad3e2024dadb6980127b1f0d570355e/LICENSE#L1-L21), Copyright (c) 2026 Vladislav Shulcz; retain its notice when copying substantial portions.
- Complete-file SHA256: `internal/sources/crush.go` `6cdf24d55cc9519f4f79f829dbfd214274327c883cd318461365265bfe562a88`; `internal/sources/crush_test.go` `33671271e6d68e17c46b3b5cb9c53a61ff82c1c3a5786e780c87576715e6c9e7`; `LICENSE` `afc0c9f8b8ffb4b96c51d38ca1c2e65c99e60b2575e9428efa04e83bfbda7cb4`; `go.mod` `905444a67be2a6279f21f0cd400f4e57a6fd714f19fdfd1bfafc55af40aabd08`.
This is a registry-reader candidate, not a complete or approved adapter or an error/fallback-equivalent replacement for AgentsView. No DEJA environment variables or unrelated policies are adopted. [go.mod line 3](https://github.com/vshulcz/deja-vu/blob/b097f6ed9ad3e2024dadb6980127b1f0d570355e/go.mod#L3-L3) declares Go 1.25; this entry does not establish Go 1.24 compatibility of the complete reader. This v1 decoder exists; no global absence claim is made.


## Goose and Hermes setup help wording (2026-11-06)

Source: published `MoonCaves/rawclaw@ea008640d8e092106965712f683dc1c02f52ce0e`, MIT. The immutable [setup help lines 53–54](https://github.com/MoonCaves/rawclaw/blob/ea008640d8e092106965712f683dc1c02f52ce0e/internal/cli/cmd_setup.go#L53-L54) supply the exact warning: “Known limitation: Goose and Hermes shell hooks can record an empty working directory for paths containing double quotes, backslashes, or newlines.” The matching [changelog line 7](https://github.com/MoonCaves/rawclaw/blob/ea008640d8e092106965712f683dc1c02f52ce0e/CHANGELOG.md#L7-L7) describes the disclosure.

This is a new adoption of published HELP wording only. It supplies no provenance or approval for hook algorithms or the original branch. The existing Claude Code, Codex, and Antigravity warning remains separate. Source and [MIT license](https://github.com/MoonCaves/rawclaw/blob/ea008640d8e092106965712f683dc1c02f52ce0e/LICENSE) were fetched on 2026-11-06; no runtime repair follows from this source record.

## Private Claude/Codex catalog serialization

Source: the immutable upstream files below own the selected patterns; this entry
records prospective adoption, rather than provenance of earlier local candidates.

- `asheshgoplani/agent-deck` at `2e897f2a62f6dd570628d2021a0994a3a7db1f4f`,
  [MIT license](https://github.com/asheshgoplani/agent-deck/blob/2e897f2a62f6dd570628d2021a0994a3a7db1f4f/LICENSE).
  In [`cmd/agent-deck/hook_handler.go`](https://github.com/asheshgoplani/agent-deck/blob/2e897f2a62f6dd570628d2021a0994a3a7db1f4f/cmd/agent-deck/hook_handler.go):
  lines 56–65 declare lenient raw JSON fields; lines 98–106 implement `rawString`;
  lines 370–377 return on read/empty/decode errors; lines 893–910 serialize and
  invoke the writer; lines 968–985 implement `atomicHookWrite`, including its
  temporary-file cleanup, mode 0600, close-error handling and rename.
  [`cmd/agent-deck/codex_hooks_cmd.go` line 192](https://github.com/asheshgoplani/agent-deck/blob/2e897f2a62f6dd570628d2021a0994a3a7db1f4f/cmd/agent-deck/codex_hooks_cmd.go#L192)
  supplies only the full `io.ReadAll` call, without the surrounding event/argv fallbacks.
- `golang/go` at `3901409b5d0fb7c85a3e6730a59943cc93b2835c`,
  [BSD-3-Clause license](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/LICENSE).
  [`src/encoding/json/decode_test.go`](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/src/encoding/json/decode_test.go)
  lines 435–437, 484, 720–722, 2030–2037, 2103–2111 and 2229–2241 supply
  the string, invalid-suffix, invalid-UTF-8, null and wrong-type fixture units.
  [`src/encoding/json/encode_test.go` line 980](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/src/encoding/json/encode_test.go#L980)
  supplies the newline encoding pair; decoding reverses that pair.
  [`src/encoding/json/decode.go` lines 97–108](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/src/encoding/json/decode.go#L97-L108)
  validates the entire input before unmarshalling. Calling `rawString` and
  expecting its empty-on-error result are explicit adaptations of these units.

The selected serializer projects only existing catalog metadata. Applying the donor's
lenient field pattern to `cwd` is a declared schema adaptation: the donor's own
`Cwd` field is a string. The catalog schema, CLI flag bindings and existing shell
claim/ingest order remain separate wiring. These sources do not establish a new
session-ID policy, a complete startup-claim protocol, or Antigravity behavior.
Source registration is not an implementation or a provenance verdict.

## Named-command test-wrapper delegation

- Source: `tarantool/tarantool` at `ee34381e9bf268bf9ae06ee48162137e0702f5bf`,
  [`docker/entrypoint/docker-entrypoint.sh` lines 36–39](https://github.com/tarantool/tarantool/blob/ee34381e9bf268bf9ae06ee48162137e0702f5bf/docker/entrypoint/docker-entrypoint.sh#L36-L39).
- License: [BSD-2-Clause](https://github.com/tarantool/tarantool/blob/ee34381e9bf268bf9ae06ee48162137e0702f5bf/LICENSE).
- Selected pattern: compare the first argument with a named command, consume that
  argument with `shift`, and `exec` its implementation with the remaining arguments.
  The hook fixture adaptation substitutes `hook-catalog` and the real test binary,
  restoring the consumed subcommand as a fixed argument to that binary. Other
  commands retain their existing logging/no-op fixture body.

Only that four-line dispatch unit is selected. No container configuration, privilege
switching or environment fallback from the surrounding entrypoint is adopted.
Registration does not establish provenance for unrelated test-helper scaffolding.

## Published system-role bookend regression fixture (2026-11-11)

- Source: [`MoonCaves/rawclaw`, `internal/store/messages_test.go`, lines 44–88](https://github.com/MoonCaves/rawclaw/blob/767be51bcca2bdbccf2f63c5e95d3edcff147032/internal/store/messages_test.go#L44-L88), immutable revision `767be51bcca2bdbccf2f63c5e95d3edcff147032`, [MIT license](https://github.com/MoonCaves/rawclaw/blob/767be51bcca2bdbccf2f63c5e95d3edcff147032/LICENSE).
- Source Git blob: `7d4aceb89092369040bc10fb304f971f904d568d`; complete source bytes fetched and checked before adoption.
- Adopt only the `strings` import and the existing `system-before` / `system-after` insertions around `TestBookendMessages`; preserve its four existing assertions. The fixture protects system-role exclusion from bookends used by outline and view. It does not test system-anchor rendering, introduce a display cap, or close issue #101.
- This is bounded adoption of an already published same-repository fixture, not general eligibility for unrelated local logic. Runtime code and existing test expectations are unchanged.

## Cobra-native search aliases (2026-11-17)

- Source: [`spf13/cobra`, `command_test.go`, lines 274–282](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/command_test.go#L274-L282), immutable revision `88b30ab89da2d0d0abb153818746c5a2d30eccec` (the existing v1.10.2 dependency), [Apache-2.0 license](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/LICENSE.txt).
- Name source: the [published `MoonCaves/rawclaw` roadmap, lines 136–139](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/ROADMAP.md#L136-L139), immutable revision `e0420b85a30f2b4f562d72e531bcab64f23b6aa9`, explicitly names `find`/`grep`→`search` aliases; [MIT license](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/LICENSE). The fetched complete roadmap is byte-identical to that base, SHA-256 `c6eb93d9a66b455b1005c7f934204d7589a28530ae5cb67db8ce0a3aea6572e3`. This supplies the alias vocabulary; Cobra supplies the field mechanism.
- Adopt only the command literal's `Aliases: []string{...}` field. Alias names `find` and `grep` are the product vocabulary already listed in this roadmap; upstream supplies the alias mechanism, not these names. Existing handlers, flags and query syntax remain the search command's own.
- [`command.go`, lines 66–67](https://github.com/spf13/cobra/blob/88b30ab89da2d0d0abb153818746c5a2d30eccec/command.go#L66-L67) documents the API. This adds command names, so a bare query starting with either word selects the alias; explicit `search` or `--query` preserves a literal leading word. No custom parser or new dependency is adopted.
- Entire upstream source and license bytes were fetched before the source acknowledgment and edit. Source SHA-256: `command_test.go` = `710a689a1512af3ca376a0aaaa2c0b77d10ea174f7e27db85c2f2316a087d0f3`; `command.go` = `f79613721ad04c9b438dfb30fe0ac3deca85c487658b0aa04a1ae6e4395bfd90`; `LICENSE.txt` = `5e3400b93bbb099e83e52bab885e7441750673c21f97988ca3f1240639b63283`.


## Cline legacy history source preflight (2026-11-17)

**PARTIAL; implementation HOLD.** This catalog records inspected sources and compatibility gaps. No reader is shipped, no implementation is adopted, and upstream tests were inspected but not run. The candidate scope is legacy `tasks/<id>/api_conversation_history.json`; current SDK sessions, UI-message conversion and Roo Code require separate evidence.

- Native Cline source: `cline/cline@4cdfb19a5e897b9e75827cbb4f280f322e27e44a`, [Apache-2.0 license](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/LICENSE). [`apps/vscode/src/sdk/legacy-state-reader.ts` lines 22–29](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-state-reader.ts#L22-L29), [53–75](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-state-reader.ts#L53-L75), [187–189](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-state-reader.ts#L187-L189) and [268–285](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-state-reader.ts#L268-L285) supply legacy data-root resolution, task paths, API-array reading and directory enumeration.
- Native content/role evidence: [`apps/vscode/src/sdk/legacy-task-handling.ts` lines 9–46](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-task-handling.ts#L9-L46) handles text, tool use, tool result, thinking and images; [123–151](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-task-handling.ts#L123-L151) validates user/assistant roles. These are migration routines, not an archival-reader specification: [83–120](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/vscode/src/sdk/legacy-task-handling.ts#L83-L120) distinguishes request-context truncation from the full persisted history. Do not import resume-only truncation into archival ingestion.
- Maintained connector comparison: `Dicklesworthstone/franken_agent_detection@f19e7e0018e4650842f45e85a17062e3a3705829`, [MIT license](https://github.com/Dicklesworthstone/franken_agent_detection/blob/f19e7e0018e4650842f45e85a17062e3a3705829/LICENSE). The published `franken-agent-detection=0.2.2` archive SHA-256 is `5f771fad42348fe5089f18d095157056d1e32b0fa20b40e37e2f00900523fd25`, matching its registry checksum. Fresh immutable `src/connectors/cline.rs`, `src/connectors/mod.rs`, `src/connectors/utils.rs` and `LICENSE` bytes match those four archive members. The annotated release tag resolves to this commit; absent `.cargo_vcs_info.json` and this bounded comparison do not establish whole-tree build provenance.
- Connector incompatibilities: [`src/connectors/cline.rs` lines 321–334](https://github.com/Dicklesworthstone/franken_agent_detection/blob/f19e7e0018e4650842f45e85a17062e3a3705829/src/connectors/cline.rs#L321-L334) prefers UI history, [374–379](https://github.com/Dicklesworthstone/franken_agent_detection/blob/f19e7e0018e4650842f45e85a17062e3a3705829/src/connectors/cline.rs#L374-L379) takes `role` or `type` without RawClaw role normalization, and [407–415](https://github.com/Dicklesworthstone/franken_agent_detection/blob/f19e7e0018e4650842f45e85a17062e3a3705829/src/connectors/cline.rs#L407-L415) sorts by timestamp before reindexing. [`src/connectors/utils.rs` lines 214–282](https://github.com/Dicklesworthstone/franken_agent_detection/blob/f19e7e0018e4650842f45e85a17062e3a3705829/src/connectors/utils.rs#L214-L282) flattens selected text/tool-use blocks but omits thinking/tool-result blocks. The ordering concern applies to records with sortable timestamps; legacy API arrays with all timestamps missing retain their array order through stable ties. The generic/UI behaviors and omitted content do not directly satisfy RawClaw's normalization contracts.
- Existing Go reuse requires adaptation: [`internal/parse/parse.go` lines 85–106](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/parse/parse.go#L85-L106) at `MoonCaves/rawclaw@e0420b85a30f2b4f562d72e531bcab64f23b6aa9` ([MIT license](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/LICENSE)) expects nested `message.content` for typed block arrays; a native top-level `{role, content: [...]}` record yields empty text. Top-level string content has a separate labeled fallback. Explicit wrapper wiring would be needed for native block arrays; this is not a drop-in parser.
- Open mapping decisions: legacy versus SDK/root discovery, task-history CWD lookup and refresh, canonical role/content projection, cross-root task identity and stable message references. API history may lack per-message timestamps; RawClaw already permits zero/empty timestamps. An ordinal-derived identifier can preserve an unchanged append-only prefix, but arbitrary rewrite stability is not established. Connector metadata-key guesses are not a substitute for the native producer contract. Implementation needs a separate reviewed mapping before code adoption.
## Cline SDK v1 source mechanisms (2026-11-17)

Source created here. **Source preflight only: no SDK adapter has shipped.**
This entry concerns current row-backed SDK v1 snapshots, separately from the legacy API/UI history entry above.

- Native source pin: `cline/cline@4cdfb19a5e897b9e75827cbb4f280f322e27e44a` ([Apache-2.0 license](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/LICENSE)).
  The [offline reader, lines 45–76](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/runtime/host/runtime-host-support.ts#L45-L76) preserves persisted message-array order; it does not repair missing or duplicate IDs.
- [Native local backend selection, lines 64–97](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/runtime/host/host.ts#L64-L97) tries SQLite first and falls back to the file registry; no custom inactive-registry merge is implied.
  The [effectively unbounded metadata caller, lines 548–563](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/session/services/persistence-service.ts#L548-L563) loads rows without root/status/parent filters before projecting metadata.
  Its [SQLite full-row loader, lines 82–115](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/session/services/session-service.ts#L82-L115) and [file-index reader, lines 70–84](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/session/services/file-session-service.ts#L70-L84) provide row-backed discovery mechanisms including children, unlike capped/root-only history defaults.
- Read-only adaptation must avoid native directory creation and schema migrations; the existing [RawClaw Hermes lifecycle, lines 152–181](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/source/hermes/hermes.go#L152-L181) is a maintained local reuse lead, not Cline schema compatibility proof.
- Common blocks can use RawClaw's existing nested `message.content` extraction wrapper.
  Direct file text has an exact native [formatter branch, lines 799–806](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/shared/src/llms/ai-sdk-format.ts#L799-L806) and [XML text helper, lines 1–3](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/shared/src/prompt/format.ts#L1-L3); it does not read the referenced disk path.
- Structured tool output must first follow [native typed-output/image normalization, lines 544–637](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/shared/src/llms/ai-sdk-format.ts#L544-L637).
  Cline's [lock entry, line 874](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/bun.lock#L874) resolves `@ai-sdk/anthropic@4.0.78`.
  That published package's converter matches [vercel/ai@50203a81019c2117c413b959398443ec7f84f325, lines 648–679](https://github.com/vercel/ai/blob/50203a81019c2117c413b959398443ec7f84f325/packages/anthropic/src/convert-to-anthropic-prompt.ts#L648-L679): typed `json`/`error-json` output values become JSON text ([Apache-2.0 notice](https://github.com/vercel/ai/blob/50203a81019c2117c413b959398443ec7f84f325/LICENSE)).
  This is not authority to stringify raw stored arrays before normalization, index recognized image bytes, or claim Go/JavaScript byte-identical JSON rendering.
- Nonhex native **message IDs** need deterministic reference-compatible mapping: [RawClaw ref parsing, lines 209–221](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/agentproto/types.go#L209-L221) hex-validates only the message component, not the session component.
  Existing `google/uuid v1.6.0` provides [NewSHA1, lines 53–59](https://github.com/google/uuid/blob/0f11ee6918f41a04c201eceeadf612a377bc7fbc/hash.go#L53-L59) ([BSD-3-Clause license](https://github.com/google/uuid/blob/0f11ee6918f41a04c201eceeadf612a377bc7fbc/LICENSE)); [Pomerium's maintained nested-namespace caller, lines 509–517](https://github.com/pomerium/pomerium/blob/281830c45247c964507a705edf532067c8e31151/config/session.go#L509-L517) supplies the pair-mapping mechanism ([Apache-2.0 license](https://github.com/pomerium/pomerium/blob/281830c45247c964507a705edf532067c8e31151/LICENSE)).
  A future RawClaw product/source identity binding must be explicit and frozen; Pomerium's private namespace constant is not RawClaw's domain. No ordinal/random reader IDs or arbitrary upstream rewrite-invariance claim follows.
- Native **session IDs** are a separate contract. The [default producer, lines 1–6](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/shared/src/session/index.ts#L1-L6) emits decimal milliseconds, `_`, and five lowercase alphanumeric characters; the [runtime caller, lines 502–504](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/runtime/host/local-runtime-host.ts#L502-L504) retains a supplied trimmed ID or calls that producer.
  The [child producer, lines 5–25](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/session/models/session-graph.ts#L5-L25) sanitizes tokens and forms root/agent or team-task identities; [child row construction, lines 89–111](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/session/team/team-child-session-manager.ts#L89-L111) records the root parent and subagent flag. Message-reference mapping alone supplies no reason to hash session IDs or discard that lineage.
- The native CLI exposes [executable `cline`, package lines 38–40](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/cli/package.json#L38-L40) and [`--id <session-id>`, program line 48](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/cli/src/commands/program.ts#L48).
  [main.ts lines 727–737](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/cli/src/main.ts#L727-L737) trims/rejects empty input; [the actual resumed-start caller, lines 272–286](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/apps/cli/src/runtime/interactive/session-runtime.ts#L272-L286) passes that ID into `config.sessionId`. This establishes the native command/identity correspondence, not live execution, legacy-task compatibility, or access to every custom config/backend.
- Preserving native session IDs is not drop-in RawClaw resume support: [runResume, lines 533–562](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/cli/cli.go#L533-L562) gates registered exact lookup on the [UUID-shaped check, lines 614–630](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/cli/cli.go#L614-L630), while its non-UUID fallback omits Cline.
  Ref lookup also needs bounded compatibility review: [session display uses first eight runes](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/text/helpers.go#L28-L31), so timestamp/root-child prefixes can collide; [prefix SQL uses unescaped `LIKE`, lines 104–113](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/store/sessions.go#L104-L113), giving `_` wildcard semantics. Colon remains the ref delimiter; unrestricted caller-supplied IDs are not thereby proven compatible.
- Implementation remains on hold pending a selected metadata-refresh scope and source-aware resume integration.
  Registry metadata and message artifacts are separate files, while [the existing watermark skip, lines 346–374](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/index/containers.go#L346-L374) follows one backing path.
  Discovery snapshots/full reindex can take current registry metadata; automatic registry-only refresh is a separate, unresolved scope choice, not an assumed arbitrary-mutation guarantee.
  A DB-only backing path is insufficient too: [persistSessionMessages, lines 204–240](https://github.com/cline/cline/blob/4cdfb19a5e897b9e75827cbb4f280f322e27e44a/sdk/packages/core/src/session/stores/session-manifest-store.ts#L204-L240) can resolve an existing row and write only the JSON message artifact.
  Required/unique IDs need explicit malformed-record errors; native offline reading supplies no repair.
- Local normalized retention uses the existing [durable-vault path, lines 606–633](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/index/containers.go#L606-L633).
  Remote archive transport is separately [hardcoded to three source trees, lines 21–31](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/archive/layout.go#L21-L31); SDK archive transport is not established here.
- Registration currently marks every source [resume-supported, cli.go lines 634–638](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/cli/cli.go#L634-L638).
  The [central unknown-source branch, source.go lines 149–150](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/source/source.go#L149-L150) defaults to Claude; [command construction, cli.go lines 766–769](https://github.com/MoonCaves/rawclaw/blob/e0420b85a30f2b4f562d72e531bcab64f23b6aa9/internal/cli/cli.go#L766-L769) ignores `Container.ResumeArgv`.
  Native argv/ID binding and caller integration remain required before SDK registration; this source-only catalog does not clear a capability guard or promise actual Cline resume support.

## Exact session identity before prefix fallback

Source: `moby/moby@d217a0d97eb468d4d09260889bf78653ad953945`; upstream owns the lookup mechanism below. This catalog records source correspondence only, not a RawClaw implementation decision.

- [GetContainer, lines 30–57](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/container.go#L30-L57) tries exact string ID, then exact name, then prefix lookup; [the exact store, lines 24–35](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/container/memory_store.go#L24-L35) uses a string-keyed map without UUID/hex admission checks.
- [The prefix helper, lines 102–131](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/container/view.go#L102-L131) rejects multiple matches rather than selecting the first; [its indexer, lines 443–474](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/container/view.go#L443-L474) constructs literal string prefixes, not SQL `LIKE` patterns.
- Actual caller: [inspect router, lines 17–24](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/server/router/container/inspect.go#L17-L24) passes the requested name/ID to [ContainerInspect, lines 20–28](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/inspect.go#L20-L28), which calls GetContainer and propagates its error. [Prefix regression cases, lines 224–300](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/daemon/container/view_test.go#L224-L300) were inspected, not run; exact-first precedence is visible in production early returns.
- License: [Apache-2.0](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/LICENSE), with upstream [NOTICE](https://github.com/moby/moby/blob/d217a0d97eb468d4d09260889bf78653ad953945/NOTICE). Complete source, license and notice bytes were fetched and checked before cataloging; any later adaptation must retain applicable attribution.

The correspondence is bounded to exact identity before unique-prefix fallback. Moby's single container namespace and intermediate exact-name stage do not establish RawClaw's cross-source ambiguity rules, complete/incomplete metadata outcomes, retained/foreign/parent guards, or adapter SQL exactness. This entry grants no generic caller-policy approval, native Cline resume support, or implementation ACK; those require separate source review and the canonical gate.

## Hermes nullable session cwd scan (2026-11-28)

- Repository: `NousResearch/hermes-agent` at immutable revision `30bff5e45c389bdc3b6cd42515ab5bb8f2f083d6` ([MIT](https://github.com/NousResearch/hermes-agent/blob/30bff5e45c389bdc3b6cd42515ab5bb8f2f083d6/LICENSE)): [`persistence/conversation/sessions.py` lines 356–363](https://github.com/NousResearch/hermes-agent/blob/30bff5e45c389bdc3b6cd42515ab5bb8f2f083d6/persistence/conversation/sessions.py#L356-L363) and [lines 408–432](https://github.com/NousResearch/hermes-agent/blob/30bff5e45c389bdc3b6cd42515ab5bb8f2f083d6/persistence/conversation/sessions.py#L408-L432) define both `cwd` and `parent_session_id` as `Optional[str]` (`None` / SQL `NULL` allowed).
- Repository: `golang/go` at immutable revision `3901409b5d0fb7c85a3e6730a59943cc93b2835c` ([BSD-3-Clause](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/LICENSE)): [`src/database/sql/sql.go` lines 189–207](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/src/database/sql/sql.go#L189-L207) and [`src/database/sql/sql_test.go` lines 1789–1799](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/src/database/sql/sql_test.go#L1789-L1799) define `sql.NullString` and verify `Scan(nil)` returns empty `String` (`""`) with `Valid: false`.
- Same-repo precedent: `MoonCaves/rawclaw` at immutable revision `2e391b6af9901fb2e260a7552f05b68621437719` ([MIT](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/LICENSE)): [`internal/source/hermes/hermes.go` lines 85–98](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/hermes/hermes.go#L85-L98) and [lines 166–178](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/hermes/hermes.go#L166-L178) scan nullable `parent_session_id` into `sql.NullString`; [`internal/source/hermes/hermes_test.go` lines 18–48](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/hermes/hermes_test.go#L18-L48) and [lines 60–114](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/source/hermes/hermes_test.go#L60-L114) declare `cwd TEXT` nullable and assert `Discover`/`lookup`.

## Joining the detached test helper

The [hook fixture](https://github.com/MoonCaves/rawclaw/blob/eb5d2b938882ee6d9e504ade17a5f9b81c85b90e/internal/cli/catalog_hook_test.go#L73-L79) prepends a shell exit trap to the hook text so its background ingest finishes before teardown. The Antigravity journey takes that text from the installed script and applies the same trap to its second invocation. The first invocation still executes the installed file directly. [MIT license](https://github.com/MoonCaves/rawclaw/blob/eb5d2b938882ee6d9e504ade17a5f9b81c85b90e/LICENSE)
## Published session-topic ordering fixture (2026-11-11)

- Source: [`MoonCaves/rawclaw`, `internal/agentproto/agentproto_test.go`, lines 1253–1326](https://github.com/MoonCaves/rawclaw/blob/767be51bcca2bdbccf2f63c5e95d3edcff147032/internal/agentproto/agentproto_test.go#L1253-L1326), immutable revision `767be51bcca2bdbccf2f63c5e95d3edcff147032`, [MIT license](https://github.com/MoonCaves/rawclaw/blob/767be51bcca2bdbccf2f63c5e95d3edcff147032/LICENSE).
- Complete source-file Git blob: `54e8fa50f4a62f9a74c7f815e29a3e18f5a63586`; SHA256: `4bed0721b7b5283d211d04ff7dba8d0fd13095b3ddd11293e56b5c9614ebb23c`. Immutable source bytes were fetched before adoption.
- Adopt only `TestTopicsSessionFlag`'s published third segment, distinct UUID prefixes, tagged times 3/1/2, ordered topic/ref/summary expectations and repeated-label distinct-ref assertion. Preserve main's existing XDG assignment with its gdu citation, neutral `topic segment(s):` render-header assertion and rendered summary assertion. These retained target differences are not new test semantics.
- This is bounded same-repository published-source reuse, not external independent prior art or authorization for other local logic. The actual final diff still requires provenance-gate review. This protects the existing session-topic listing contract; it does not replace multi-scope lookup, remove indexing cost, or close issue #103. No runtime code or wording is adopted.
## Project freshness for Claude subagent transcripts

The Claude Agent SDK [locates a session's subagents directory](https://github.com/anthropics/claude-agent-sdk-python/blob/69846cdf82aef59add3b14a26b4f16d1ccee26ba/src/claude_agent_sdk/_internal/sessions.py#L1427-L1440) and documents [the direct transcript layout](https://github.com/anthropics/claude-agent-sdk-python/blob/69846cdf82aef59add3b14a26b4f16d1ccee26ba/src/claude_agent_sdk/_internal/sessions.py#L1514-L1524). [SDK license](https://github.com/anthropics/claude-agent-sdk-python/blob/69846cdf82aef59add3b14a26b4f16d1ccee26ba/LICENSE).

RawClaw applies its [direct-directory index membership check and selected-source filter](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/index/consolidated.go#L1662-L1695) to JSONL files directly inside that directory. For file symlinks it uses [the indexer's realpath containment rule](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/internal/paths/paths.go#L300-L321). The answer-first check covers direct children and the workflow-agent layout below. [RawClaw license](https://github.com/MoonCaves/rawclaw/blob/2e391b6af9901fb2e260a7552f05b68621437719/LICENSE).

The Claude implementation in ddarmon/sesh uses the project-relative `*/subagents/*.jsonl` layout. The vLLM Semantic Router's Claude status reader checks `subagents/*.jsonl` directly beside each session, accepts any JSONL basename, and requires a file before opening it. Bounded globbing keeps nested workflow directories outside this scan. RawClaw uses its existing containment test and the resolved path used by its index when checking a file reached through a symlink. [ddarmon/sesh Claude paths, lines 1591–1601](https://github.com/ddarmon/sesh/blob/94c0eb9cb18defcff6529eddb07b113d855176c5/src/sesh/providers/claude.py#L1591-L1601) · [MIT license](https://github.com/ddarmon/sesh/blob/94c0eb9cb18defcff6529eddb07b113d855176c5/LICENSE) · [vllm-project/semantic-router transcript enumeration, lines 393–403](https://github.com/vllm-project/semantic-router/blob/31d5aaf6c97ed0cae1bc96876c57fe1e440fa79e/src/vllm-sr/cli/harness_connect.py#L393-L403) · [Apache 2.0 license](https://github.com/vllm-project/semantic-router/blob/31d5aaf6c97ed0cae1bc96876c57fe1e440fa79e/LICENSE)

The initial direct-child implementation used Go’s standard fixed-pattern filesystem glob. The reader now uses directory entries for both layouts so it can also enforce the indexer's directory-symlink rule on workflow runs. [golang/go glob semantics, lines 21–35](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/src/io/fs/glob.go#L21-L35) · [BSD license](https://github.com/golang/go/blob/3901409b5d0fb7c85a3e6730a59943cc93b2835c/LICENSE)

Two multi-tool readers apply the source filter before looking for Claude child transcripts. Skill Retro selects Claude for its default, all-tools and Claude-only modes, then uses the bounded project/session/subagents glob. Vouch selects its Claude lookup for an unspecified agent or an explicitly selected Claude agent. [alirezarezvani/claude-skills source selection and subagent scan, lines 657–667](https://github.com/alirezarezvani/claude-skills/blob/40b19f35dbeb989f87fae219f700cbc7af635a61/engineering/skill-retro/skills/skill-retro/scripts/collect_sessions.py#L657-L667) · [MIT license](https://github.com/alirezarezvani/claude-skills/blob/40b19f35dbeb989f87fae219f700cbc7af635a61/LICENSE) · [vouchdev/vouch source selection, lines 398–409](https://github.com/vouchdev/vouch/blob/0530942a91bc53858038a53903e6963f5efe758e/src/vouch/transcript.py#L398-L409) · [subagent discovery, lines 36–60](https://github.com/vouchdev/vouch/blob/0530942a91bc53858038a53903e6963f5efe758e/src/vouch/transcript.py#L36-L60) · [MIT license](https://github.com/vouchdev/vouch/blob/0530942a91bc53858038a53903e6963f5efe758e/LICENSE)

Claude also writes Workflow-tool agent transcripts under `subagents/workflows/<run>/agent-*.jsonl`. TMC's Go reader lists only direct files and workflow run directories, propagates directory read errors, and filters workflow files by their agent prefix. Sesh accepts the same bounded workflow glob for any run directory name. RawClaw uses its existing no-directory-symlink traversal rule and physical file membership test for both layouts. [tmc/cc file and workflow enumeration, lines 117–156](https://github.com/tmc/cc/blob/fd0324605fda60fb6b1f65f47446950472f4b9c7/subagents.go#L117-L156) · [MIT license](https://github.com/tmc/cc/blob/fd0324605fda60fb6b1f65f47446950472f4b9c7/LICENSE) · [sesh workflow glob, lines 1591–1601](https://github.com/ddarmon/sesh/blob/94c0eb9cb18defcff6529eddb07b113d855176c5/src/sesh/providers/claude.py#L1591-L1601)

Entire's Go reader lists the workflows directory, skips symlinked runs through `DirEntry.IsDir`, and passes each remaining run name directly to its agent-transcript reader. Sesh counts the same set of run directories with `workflows/*/agent-*.jsonl`. [entireio/cli workflow run enumeration, lines 40–67](https://github.com/entireio/cli/blob/a1966955aaab05af2df4869d429de28570b76038/cmd/entire/cli/paths/subagent_transcript.go#L40-L67) · [MIT license](https://github.com/entireio/cli/blob/a1966955aaab05af2df4869d429de28570b76038/LICENSE) · [ddarmon/sesh workflow count, lines 1382–1395](https://github.com/ddarmon/sesh/blob/94c0eb9cb18defcff6529eddb07b113d855176c5/src/sesh/providers/claude.py#L1382-L1395)

Approach resolves the transcript's canonical path and confirms root containment before requiring a regular file. RawClaw compares that physical path to the single physical key recorded by its indexer. A read error from TMC's subagent enumeration propagates to the caller. RawClaw's existing answer-first search reports failed coverage probes as stale. [brian-bell/approach transcript validation, lines 40–68](https://github.com/brian-bell/approach/blob/b225e0435b20c99bef1167bc9bc3223b361e2ace/sessions/transcript_path.go#L40-L68) · [MIT license](https://github.com/brian-bell/approach/blob/b225e0435b20c99bef1167bc9bc3223b361e2ace/LICENSE) · [tmc/cc call and error propagation, lines 57–66](https://github.com/tmc/cc/blob/fd0324605fda60fb6b1f65f47446950472f4b9c7/subagents.go#L57-L66) · [RawClaw answer-first handling, lines 435–450](https://github.com/MoonCaves/rawclaw/blob/3dfa7a46836c3751db52a840dbadf648bef8fdf6/internal/cli/cli_search.go#L435-L450)

## Topics session fallback contract tests (published PR114 source)

- Source: `MoonCaves/rawclaw` at immutable revision `767be51bcca2bdbccf2f63c5e95d3edcff147032`, [`internal/agentproto/topics_session_fallback_contract_test.go`, lines 1–214](https://github.com/MoonCaves/rawclaw/blob/767be51bcca2bdbccf2f63c5e95d3edcff147032/internal/agentproto/topics_session_fallback_contract_test.go#L1-L214).
- Source Git blob: `318f454b4dff0f9e28877fb5afbd95a1a53adfcc`; complete-file SHA256: `af303d1924d4edc7ce24136200c740f2d52030e608913b4ea9b72a63850d65d3`.
- License: [MIT, `LICENSE`](https://github.com/MoonCaves/rawclaw/blob/767be51bcca2bdbccf2f63c5e95d3edcff147032/LICENSE); the pinned license bytes match this repository's root `LICENSE`.

This is a same-repository published-source adoption record, not external prior art. The source covers session-topic fallback when the consolidated store is absent or contains only an unrelated session, rejection outside an explicit unrelated scope, exact lookup from a retained index, and prefix ambiguity across a live catalog session and retained index. The cited commit is PR114's source revision; PR114 targets the stale `fix/lint-go127-export-format-20261104` branch, and this record does not adopt that branch. Any copy is limited to the cited test file. This source record does not establish same-repository eligibility under the provenance gate, which remains OPEN until the gate evaluates the actual diff. The test contract does not fix or measure issue #103's runtime indexing cost.

### Overlapping cache schema rebuilds (#193)

- Recheck the target migration under the SQLite writer lock and commit the table definitions, indexes and version together. NanoClaw checks for the exact target in its version table inside the transaction. RawClaw uses its existing version key. [NanoClaw migration, lines 208–215](https://github.com/nanocoai/nanoclaw/blob/7189cc58ef24e10c12734b7a466093ebd0bbd22a/src/db/migrations/index.ts#L208-L215) · [MIT license](https://github.com/nanocoai/nanoclaw/blob/7189cc58ef24e10c12734b7a466093ebd0bbd22a/LICENSE) · [zombiezen/go-sqlite migration, lines 305–358](https://github.com/zombiezen/go-sqlite/blob/ca2041ed3dd2d58fd8745170449dd7b61d17e3ee/sqlitemigration/sqlitemigration.go#L305-L358) · [ISC license](https://github.com/zombiezen/go-sqlite/blob/ca2041ed3dd2d58fd8745170449dd7b61d17e3ee/LICENSE)
- A retained failing cache had trigram rows 1 and 2, no messages and all nine search triggers. Another cache had two messages and an empty term index. On the next container update, reconcile the two content-backed search tables once using Comet's SQL for orphan and missing rows. Restore missing word triggers using the same idempotent definitions as the trigram triggers. [Comet FTS repair, lines 163–193](https://github.com/rpamis/comet/blob/af488bb2b49694eb87a980a14fdda13301e54ad3/domains/project-knowledge/index-store.ts#L163-L193) · [MIT license](https://github.com/rpamis/comet/blob/af488bb2b49694eb87a980a14fdda13301e54ad3/LICENSE) · [RawClaw one-time migration, lines 474–495](https://github.com/MoonCaves/rawclaw/blob/ff49973930117723f7f1d881e95333ce60c9463c/internal/index/index.go#L474-L495)

- The displayed rows of the external-content exact index come from the messages table. In 37 captured cache files, SQLite's consistency check found that the stored exact-token postings disagreed with the content. Use the FTS5 rank=1 integrity check and rebuild this derived index on failure. [rahilp/second-brain-cloudflare, lines 277–292](https://github.com/rahilp/second-brain-cloudflare/blob/b40e1a2415296860cacb8172bebd87e73cabdac3/src/db/fts-backfill.ts#L277-L292) · [MIT license](https://github.com/rahilp/second-brain-cloudflare/blob/b40e1a2415296860cacb8172bebd87e73cabdac3/LICENSE) · [RawClaw exact-index rebuild, lines 287–302](https://github.com/MoonCaves/rawclaw/blob/ff49973930117723f7f1d881e95333ce60c9463c/internal/index/index.go#L287-L302)

- A content-backed Porter word index can restore its synchronization triggers by rerunning idempotent table and trigger definitions. Retain the existing RawClaw rowid and content mapping. [openclaw/clickclack word-index migration, lines 64–82](https://github.com/openclaw/clickclack/blob/4023e31a9ad2114f74fb7761839cfd8d2a438763/infra/migrations/sqlite/0001_initial.sql#L64-L82) · [MIT license](https://github.com/openclaw/clickclack/blob/4023e31a9ad2114f74fb7761839cfd8d2a438763/LICENSE)

- Create the version ledger inside the writer transaction before reading it, including on an empty database. Query errors abort before destructive DDL. [WaseemGhanem98/AgentCheck migration, lines 262–292](https://github.com/WaseemGhanem98/AgentCheck/blob/48e1e33a10aba6c9226f8d1b64a50af48a9c6a91/agentcheck/store/sqlite.py#L262-L292) · [Apache 2.0 license](https://github.com/WaseemGhanem98/AgentCheck/blob/48e1e33a10aba6c9226f8d1b64a50af48a9c6a91/LICENSE)

- A locked schema initializer reads the version keyed by `schema_version` a second time and skips DDL when it equals the target. Memex uses the parameterized SQLite `EXISTS` predicate for that same key and target value in a derived index. [claude-real-video migration, lines 149–186](https://github.com/HUANGCHIHHUNGLeo/claude-real-video/blob/25f4bd0c48ad011ae42a6d264da841369bdda92c/src/claude_real_video/memory.py#L149-L186) · [MIT license](https://github.com/HUANGCHIHHUNGLeo/claude-real-video/blob/25f4bd0c48ad011ae42a6d264da841369bdda92c/LICENSE) · [nicosuave/memex version predicate, lines 552–560](https://github.com/nicosuave/memex/blob/e364e0899a66941d5657a4cdb333ff723a3099a1/src/analytics.rs#L552-L560) · [MIT license](https://github.com/nicosuave/memex/blob/e364e0899a66941d5657a4cdb333ff723a3099a1/LICENSE)

- Before accepting a transcript database, apply the idempotent search schema, including the three word triggers, then check the external-content postings against transcript rows with rank=1. A malformed index is rebuilt from its content. Other database errors are returned. [lgy1027/matrix-live-diarizer schema and triggers, lines 120–140](https://github.com/lgy1027/matrix-live-diarizer/blob/d09a0486828c81c259102592798e407981bb6670/app/repositories/database.py#L120-L140) · [schema initialization and repair, lines 178–191](https://github.com/lgy1027/matrix-live-diarizer/blob/d09a0486828c81c259102592798e407981bb6670/app/repositories/database.py#L178-L191) · [integrity check and rebuild, lines 339–375](https://github.com/lgy1027/matrix-live-diarizer/blob/d09a0486828c81c259102592798e407981bb6670/app/repositories/database.py#L339-L375) · [MIT license](https://github.com/lgy1027/matrix-live-diarizer/blob/d09a0486828c81c259102592798e407981bb6670/LICENSE)

- Limmr's SQLite message store reinstalls `messages_fts` and all three synchronization triggers on each schema initialization. It checks the `fts_backfilled_v1` metadata key afterwards and rebuilds the derived search data once per database. RawClaw uses that key with its existing migration runner for the retained container data. [Limmr schema setup, marker and repair, lines 83–117](https://github.com/afknavs/limmr/blob/3c135a64df28f73750964f297590e17b8722641a/engine/internal/wa/store.go#L83-L117) · [MIT license](https://github.com/afknavs/limmr/blob/3c135a64df28f73750964f297590e17b8722641a/LICENSE)

- OpenLede creates the FTS5 table and synchronization trigger, then reads its completion marker, reports errors other than a missing marker and backfills from retained rows before marking success. [jcucci/openlede schema and marker, lines 620–650](https://github.com/jcucci/openlede/blob/ff281bd35067ec098b94eec21a67fe16fc53c9b8/internal/store/store.go#L620-L650) · [completion, lines 668–675](https://github.com/jcucci/openlede/blob/ff281bd35067ec098b94eec21a67fe16fc53c9b8/internal/store/store.go#L668-L675) · [MIT license](https://github.com/jcucci/openlede/blob/ff281bd35067ec098b94eec21a67fe16fc53c9b8/LICENSE)

- Returning a pinned connection to the Go SQL pool is separate from transaction success. Use ADK Go’s deferred cleanup when a SQLite writer takes an immediate transaction. [google/adk-go connection acquisition and cleanup, lines 206–217](https://github.com/google/adk-go/blob/ba8e3db31a9cf81f69c8d8969671a528423eefd9/memory/sqlitememory/store.go#L206-L217) · [Apache 2.0 license](https://github.com/google/adk-go/blob/ba8e3db31a9cf81f69c8d8969671a528423eefd9/LICENSE)

## Installed hook JSON query (#89)

The hidden catalog command adopts GitHub CLI's `--jq` reader/filter/writer path using its published Go library. It compiles into the existing executable. Version 2.12.2 works with RawClaw’s Go 1.24 minimum; newer releases require newer Go. The probe added four packages from three modules and about 1.1 MB to an unstripped 20.8 MB ARM64 binary. [GitHub CLI flag](https://github.com/cli/cli/blob/a2e5290fb623f189fd78b631d755e295a454ee42/pkg/cmd/api/api.go#L307-L313) · [Query execution](https://github.com/cli/cli/blob/a2e5290fb623f189fd78b631d755e295a454ee42/pkg/cmd/api/api.go#L520-L529) · [go-gh jq.Evaluate](https://github.com/cli/go-gh/blob/e1048dfe671b9aee9367a5e3e720831f4d64b33a/pkg/jq/jq.go#L19-L31) · [MIT](https://github.com/cli/go-gh/blob/e1048dfe671b9aee9367a5e3e720831f4d64b33a/LICENSE)

Cctop and Cotask extract fixed, shell-quoted assignments for `session_id` and `hook_event_name` in one jq call. Agentic-framework checks the formatter before evaluating its output and filters optional values by JSON type. Palinode maps Antigravity's conversation, first workspace and first invocation to the shared hook schema, keeping the editor-specific response. [DeanLa/cctop](https://github.com/DeanLa/cctop/blob/6ec6256781f78ebd50e6a662e2a6e9a338b7ac35/plugin/scripts/cctop-hook.sh#L16-L39) · [wbopan/cotask](https://github.com/wbopan/cotask/blob/9507e43a6465407f600ebed79236fdab7c86dab4/hooks/heartbeat.sh#L1-L9) · [tomas-rampas/agentic-framework](https://github.com/tomas-rampas/agentic-framework/blob/b75853a747a3809f65a2f31aaf920fbbe5aa4e12/hooks/telemetry-session-stop.sh#L26-L33) · [typed output](https://github.com/tomas-rampas/agentic-framework/blob/b75853a747a3809f65a2f31aaf920fbbe5aa4e12/hooks/telemetry-session-stop.sh#L67-L75) · [phasespace-labs/palinode](https://github.com/phasespace-labs/palinode/blob/b3bc5baca9cae5fa15795788b16809ce359d1586/examples/hooks/palinode-agy-hook.sh#L59-L83)

The diagnostic comparison used compact, multiline and equivalent Unicode spellings of each editor's Stop event. Main misrouted six of nine events. A separate installed Antigravity startup test found a double quote in the workspace or a backslash in the transcript path did not round-trip. Both cases exercise the installed hook by feeding ordinary JSON.

The MIT-licensed ai-agent-session-center adapter also maps Antigravity's conversation ID and first workspace into session ID and working directory. RawClaw retains its own first-workspace convention. [coding-by-feng/ai-agent-session-center, lines 110–121](https://github.com/coding-by-feng/ai-agent-session-center/blob/70b9ec32f596ff285c1fb3b6acea0b8da00b8fca/hooks/dashboard-hook-agy.sh#L110-L121) · [License](https://github.com/coding-by-feng/ai-agent-session-center/blob/70b9ec32f596ff285c1fb3b6acea0b8da00b8fca/LICENSE)

ZJBar extracts the hook event and session ID with a single jq call. Its fixed output variable names and per-value shell quoting provide a second example of the Cctop method. [imroc/zjbar, lines 33–50](https://github.com/imroc/zjbar/blob/b65a4819d7141011b64d6be14b842e61c388dea4/scripts/zjbar-hook.sh#L33-L50) · [MIT](https://github.com/imroc/zjbar/blob/b65a4819d7141011b64d6be14b842e61c388dea4/LICENSE)

The second review found three closer hook donors. Loom checks that the session ID is a string without NUL. The existing RawClaw hook accepts newlines in argv, so only Loom's NUL predicate applies. Jj-sensei accepts a numeric Antigravity invocation, leaves absent input empty, and skips later invocations with the same two-part string comparison. IronClaw checks a nonnegative integer in jq. Unsolicited-text projects both Antigravity path keys and sends the translated JSON to a shared hook reader. [cosmix/loom, lines 92–108](https://github.com/cosmix/loom/blob/53e4f127c87a0331a43030975892dd945e6d80b4/loom-hooks/subagent-stop.sh#L92-L108) · [msmorgan/jj-sensei, lines 21–35](https://github.com/msmorgan/jj-sensei/blob/4ece849791cc8b2b5596a32061d022499a98b5f6/hooks/session_start.sh#L21-L35) · [nearai/ironclaw, line 29](https://github.com/nearai/ironclaw/blob/b0b999d96781516ee05e6ba961d6f3ead900da96/scripts/ci/reborn-coverage-lane-run.sh#L29) · [justinkek/unsolicited-text, lines 90–106](https://github.com/justinkek/unsolicited-text/blob/4b5b969cf7a9448096e679082e6dd400f631875b/distributions/antigravity/antigravity-hook.sh#L90-L106)

On the matched three-editor fixture, the old shell decoder dispatched three of nine equivalent Stop events correctly. The JSON reader dispatched all nine. With quoted workspace and transcript paths the old Antigravity writer failed to reproduce the input bytes. The native writer reproduced both. Every editor still emitted one startup banner and started one ingest across two repeated starts using the native catalog head and tail. The second private-file staging and link-claim copy in the old Antigravity template consequently had no remaining caller. The old setup warning described the removed shell parser. The existing [native staging and claim](https://github.com/MoonCaves/rawclaw/blob/0d504d97141ec9dbda6a30a422475971522023f6/internal/cli/setup.go#L80-L106) and [native writer call](https://github.com/MoonCaves/rawclaw/blob/0d504d97141ec9dbda6a30a422475971522023f6/internal/cli/setup.go#L155-L162) preserve their order.

The scalar filter in Azure AgentBaker rejects embedded NUL when extracting a string from JSON for a shell variable. OpenMausBot selects a nonnegative integer from a JSON field. CircleCI CLI’s reader returns the filtered result immediately when a user supplies a jq expression, otherwise it takes the unfiltered writer path. [Azure/AgentBaker, lines 202–207](https://github.com/Azure/AgentBaker/blob/05dbc9ce16856286304865f4fc9501ed0964ca68/parts/linux/cloud-init/artifacts/init-aks-cloud.sh#L202-L207) · [milind-soni/OpenMausBot, lines 84–93](https://github.com/milind-soni/OpenMausBot/blob/9105c89f623dd10eae064669ed45fd241f71f60f/deploy/update-npm.sh#L84-L93) · [CircleCI-Public/circleci-cli, lines 808–829](https://github.com/CircleCI-Public/circleci-cli/blob/996bccdc34bb67d38bcd715c60c1181a342554ca/clikit/iostream/streams.go#L808-L829)
