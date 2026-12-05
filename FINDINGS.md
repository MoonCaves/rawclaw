# Codex append-tail metadata parity (2026-11-06)

Source created here: a public-safe source and reproduction record.

- `shrink:` `internal/index/tail.go` rejects valid Codex metadata and empty
  normalized messages, forcing full reindexing. The full reader skips both.
- Donor: [MoonCaves/rawclaw, immutable 38a52389987296ba5ca6ca76813fe515534c382b,
  codex.go L245-L248](https://github.com/MoonCaves/rawclaw/blob/38a52389987296ba5ca6ca76813fe515534c382b/internal/source/codex/codex.go#L245-L248), MIT.
  Fresh HTTPS bytes have SHA256
  `8942c05bb123eee3a4bcb18fee72647d66d9522689154aa114ecc1a8533104a7`.
  Copy its `!ok || text == ""` skip guard; adapt loop `continue` to callback
  `return nil`. Leave the other source branches and strict legacy helper alone.
- Regression method: synthetic JSONL only. Compare ordered append results with
  the full Codex reader, including UUIDs; assert metadata-only watermark advance,
  incomplete-record no-op/completion, and complete invalid-JSON fallback.
- Test scaffolding and count origins: same pinned commit,
  `tail_edge_test.go` L205-L255 (Codex incomplete fixture, zero/one ingest counts),
  `incremental_test.go` L173-L243 (append indexing, count/ordered UUID assertions).
  Derive message and byte totals from the fixture/full reader rather than thresholds.
- Disagreement: a reproducible metadata fallback does not establish the cause or
  duration of an earlier live timeout. That historical attribution remains open.

The existing adapter owns normalization and UUID ordinals; this change only
aligns the incremental callback with its full-reader acceptance behavior.

## Parity test source mapping

The original citations above describe partial-line and append fixtures. They do
not provide the entire staged loop, every expected offset, or the comparator.
The [published regression](https://github.com/MoonCaves/rawclaw/blob/085edfb83e564b427030b4e5a103cce181fc7627/internal/index/tail_edge_test.go#L929-L968)
already contains the six append cases, the `pending` field and the query of the
previous offset. Those existing assertions remain in place. The behavior they
check is visible in the earlier MIT-licensed [RawClaw source](https://github.com/MoonCaves/rawclaw/tree/38a52389987296ba5ca6ca76813fe515534c382b).

- An append containing only an unfinished record must preserve the previous
  offset. `internal/parse/parse.go:23–39` counts complete records, and
  `internal/index/tail.go:200–209,223–231` accepts a pending append with zero
  completed bytes without updating the persisted watermark.
- The final malformed fixture ends in a newline. At
  `internal/index/tail.go:157–164,200–202,223–226`, failed Codex decoding
  abandons incremental parsing. The full reader skips the malformed record
  (`internal/source/codex/codex.go:235–248,258–262`), and successful replacement
  writes the full source size to `file_index.byte_offset`
  (`internal/index/containers.go:366–385,494–498`).
- `internal/paths/paths_test.go:389–394` compares complete ordered slices
  with `slices.Equal`. The test uses that call for comparable `model.Message`
  rows from the index and the full reader.
