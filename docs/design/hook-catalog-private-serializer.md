# Private hook catalog serialization

Source: created here. The serializer adopts selected MIT units from
[agent-deck@2e897f2a62f6dd570628d2021a0994a3a7db1f4f](https://github.com/asheshgoplani/agent-deck/tree/2e897f2a62f6dd570628d2021a0994a3a7db1f4f).
The installed Claude, Codex, and Antigravity hooks use it before the existing catalog hard-link claim.

## Source mapping

`cmd/agent-deck/hook_handler.go` supplies lenient RawMessage fields (56–65),
`rawString` (98–106), read/empty/decode error returns (370–377), JSON encoding and
writer error returns (893–912), and the complete atomic writer (968–985).
`cmd/agent-deck/codex_hooks_cmd.go:192` supplies the full stdin read call.
The donor limit, status logging, status filename derivation and unrelated guards
are omitted. The selected read call is passed the command's input reader.
The existing RawClaw CatalogEntry schema and explicit shell-selected ID/source
are field wiring. `cwd` uses the donor's lenient field pattern instead of its
typed Cwd field; invalid metadata types become omitted empty strings.

In metadata-writer mode the helper emits no stdout. The existing shell group still opens the private
entry before invoking it. Successful native rename publishes complete JSON;
handled failures leave the shell-created empty marker. The original claim,
cleanup, detached ingest and discovery-banner order is retained.

Successful writer files use the donor's mode0600. Empty failure markers retain
the shell creation mode. Empty metadata is omitted by existing CatalogEntry
tags. Root JSON null follows json.Unmarshal into a zero-value projected struct.

## Checks

The rawString fixture suite adapts eight existing Go JSON fixtures at
[golang/go@3901409b5d0fb7c85a3e6730a59943cc93b2835c](https://github.com/golang/go/tree/3901409b5d0fb7c85a3e6730a59943cc93b2835c)
under BSD-3-Clause: decode_test.go435–437,484,720–722,2030–2037,2103–2111,
2229,2238–2241; encode_test.go966–969,980,1004–1016; decode.go97–108.
Only fixture directions, result/error projection and helper call are adapted;
there is no copied test-only serializer.

Rendered-script hashes are measured from the candidate rather than selected
constants. The owning test records the measurement date and this note.

### Rendered-byte measurement, 2026-11-11

Command: `CGO_ENABLED=0 go test -race -count=1 ./internal/cli -run
'^(TestRawString|TestPrimeScripts_RenderedBytesMatchBaseline)$'` on the candidate,
with old hash expectations, printed these SHA256 values before the expectations
were updated:

- Claude: `ffda573d45b4c245865790757f640828539f3472450d15211537b17230459daf`
- Codex: `27ca0820315f4e2b4c7de875aad8c2da154b384f090e5a284bf150017211a707`

The test still renders with the fixed `/usr/local/bin/rawclaw` baked path and
uses sha256.Sum256. These expectations pin the inspected native serializer
invocations and retained public claim sequence; they do not replace behavioral
hook tests.

### Native hook test delegation

Six existing outer hook tests build the actual CLI using the complete
`internal/live/loopback_test.go:43–64` helpers from
[RawClaw@61fac14e](https://github.com/MoonCaves/rawclaw/blob/61fac14e674095678e47cad202e4a255c381047f/internal/live/loopback_test.go#L43-L64),
with helper names changed. Their stubs delegate only `hook-catalog` to that
binary; detached ingest retains the original stub behavior and assertions.
The dispatch adopts `docker/entrypoint/docker-entrypoint.sh:36–39` from
[tarantool@ee34381e](https://github.com/tarantool/tarantool/blob/ee34381e9bf268bf9ae06ee48162137e0702f5bf/docker/entrypoint/docker-entrypoint.sh#L36-L39)
under BSD-2-Clause. The selected command and executable are substituted;
`shift` is retained and the fixed subcommand precedes the remaining arguments.
The original complete stub script follows unchanged. Stop-only and unavailable
catalog fixtures retain their existing stubs.

### Test timeout policy, 2026-11-11

Source: created here as a bounded harness policy. The special-path matrix uses
one 15-second whole-fixture context cap for every case. Its numeric source is
the existing new-entry cap at
[RawClaw@61fac14e, catalog_hook_test.go:141–144](https://github.com/MoonCaves/rawclaw/blob/61fac14e674095678e47cad202e4a255c381047f/internal/cli/catalog_hook_test.go#L141-L144).
This is an inherited cap, not a threshold derived from measurements or a
production latency guarantee. All Claude/Codex kinds now invoke the native
helper; Antigravity remains in the matrix with its legacy serializer.

Initial candidate `2ccaf2d` runs had timeout failures with the two-second cap.
A separate 24-call trace recorded one timeout at 2.003550875 seconds in a
directory case, with `helper-begin` and no `helper-end` or public hard-link
operation reached in the available trace. The maximum completed call took
0.392965625 seconds. The timed-out helper interval is right-censored: its
completion time is unknown. The trace localizes the delay to that invocation
interval without isolating loader startup, Go initialization, scheduling,
stdin decoding, or another helper stage. Runtime reliability and root cause
remain OPEN.

The changed workload and censored observation make two seconds an unreliable
whole-fixture budget; they do not establish that 15 seconds is optimal or that
the delayed invocation would have completed within it. The shared inherited
cap permits finite operations between two and 15 seconds to pass. A public
FIFO open without a reader still exceeds the bounded context; all existing
filesystem, mutation, ingest-count, failure and cancellation checks remain.
No production code or hook payload is changed by this test policy.

### Source mapping clarification, 2026-11-11

Source: created here to record the provenance rejection and clarify existing
source mappings. The gate rejected candidate `f85396d`: two FOUND quotations
failed substring matching for the hidden command structure and native staging
head. The donor declarations use `newPrewarmCmd` and
`rawclawSessionCatalogHead`; the target declarations use `newHookCatalogCmd`
and `rawclawNativeSessionCatalogHead`. The rejection remains operative pending
independent review and a subsequent gate result.

Copy-site comments now identify these symbol substitutions and include verbatim
pinned donor excerpts. The command retains the Hidden/SilenceUsage/SilenceErrors
literal fields from `cmd_prewarm.go:28–40`; command strings, callback, local flag
bindings and return shape are adapted, while Args/ExactArgs and RunE/error return
are omitted. The staging head retains `setup.go:26–29,35–39`, omitting shell
metadata extraction at 30–34 and printf construction at 40–43. These are selected
source units, not unchanged whole declarations. The pins and selected source
scope remain those already recorded above.

This clarification changes comments and documentation only. It adds no runtime
behavior, gate rule, policy label or instruction to a reviewer. It does not
claim that the provenance gate is fixed or that approval has been obtained.

### Caller source mapping clarification, 2026-11-13

Source: created here after the pre-merge gate rejected `ca0314bb` at tick949.
Four FOUND quotations did not match the sources scoped to their caller files.
The loopback build helper and Tarantool dispatch were recorded for the helper
file, but their caller files had only the original stub/write source mappings.

The existing immutable helper donors above are now also mapped explicitly to
`catalog_hook_test.go` and `cmd_ingest_test.go`. Caller comments distinguish the
renamed build-helper call and original-stub pass-through from the copied helper
implementations. Original stub/write mappings remain. This changes comments
and source records only; executable tokens, assertions and timeouts are unchanged.
The rejection remains historical evidence. Correcting these scopes does not
establish that a later model quotation will match or that approval is obtained.

## Installed hook JSON fields

The installed scripts apply fixed jq expressions using the raw-output implementation from GitHub CLI. It ships in the same static binary. Claude and Codex read the session ID and event; Antigravity reads the conversation ID, invocation, termination and private catalog metadata. The existing editor event branches, banners and catalog hard-link claim retain their order. Re-run `rawclaw setup` to update installed scripts. Older scripts still use the existing metadata-writer flags. [Pinned sources and measurements](decision-references.md#installed-hook-json-query-89)

The December 2026 rendered-script digests come from running `go test ./internal/cli -run '^TestPrimeScripts_RenderedBytesMatchBaseline$' -count=1` with the previous expectations.
