package agentproto

import (
	"context"
	"encoding/binary"
	"math"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/index"
	"github.com/MoonCaves/rawclaw/internal/paths"
	"github.com/MoonCaves/rawclaw/internal/store"
	"github.com/MoonCaves/rawclaw/internal/view"
)

// countingEmbedder records how many times a search asked for an embedding, and
// returns a fixed vector so the fusion path is reachable when it IS asked.
type countingEmbedder struct{ calls int }

func (c *countingEmbedder) Embed(context.Context, string) []float64 {
	c.calls++
	return []float64{0.1, 0.2, 0.3}
}

// TestSearchSkipsEmbeddingWhenStoreHasNoVectors pins the reason the query
// vector is resolved by a function instead of computed up front.
//
// Real case: embedding a query is a blocking network round-trip to the
// embedding endpoint — about 750ms, against a local search that finishes in
// about 50ms, so it was roughly nine tenths of what a search cost. It was paid
// before any store was opened, which meant it was paid even when the store held
// no vectors to compare the query against. That is exactly what consolidation
// produced: the one store carries no chunk_vec table, so every search bought a
// 750ms vector leg that could not change a single result. Fusing keyword
// anchors against an empty vector set reduces to keyword order, so the cost was
// pure loss, and nothing reported it.
func TestSearchSkipsEmbeddingWhenStoreHasNoVectors(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	// Lifted from dundee/gdu pkg/remove/trash_error_test.go L116-L116 (MIT) @4361b09ccc5850413bfec35bb2b904d96d2e5cb7.
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	proj := t.TempDir()
	writeSession(t, proj, "5c2ba140-0000-4000-8000-00000000aa01",
		"9f3e1c20-aaaa-bbbb-cccc-00000000aa01", "a conversation about widget calibration")

	db, _, _, err := index.EnsureIndexed(proj, false)
	if err != nil {
		t.Fatalf("EnsureIndexed: %v", err)
	}
	if _, err := index.ConsolidateFrom([]string{db}, true); err != nil {
		t.Fatalf("ConsolidateFrom: %v", err)
	}
	// Indexing never wrote vectors (no embedder was wired), so neither store
	// here has a populated chunk_vec — the live shape after consolidation.

	emb := &countingEmbedder{}
	env := Search("widget calibration", nil, SearchOpts{Limit: 5}, emb)

	if len(env.Results) == 0 {
		t.Fatal("keyword search returned nothing — the fixture never got indexed, so the embed count below proves nothing")
	}
	if env.Complete || !hasCode(env.Warnings, "vector_unavailable") {
		t.Errorf("missing vector index: complete=%v warnings=%v", env.Complete, codes(env.Warnings))
	}
	exact := Search("widget calibration", nil, SearchOpts{Limit: 5, Exact: true}, emb)
	if hasCode(exact.Warnings, "vector_unavailable") {
		t.Errorf("exact query warned about vectors: %v", codes(exact.Warnings))
	}

	if emb.calls != 0 {
		t.Errorf("the query was embedded %d time(s) against a store with no vectors — that is a blocking network round-trip bought for nothing", emb.calls)
	}
}

// TestSearchEmbedsAtMostOncePerSearch is the other half: deferring the
// embedding must not turn into embedding once per database. The fan-out walks
// every project's index, and a per-database embed would multiply the one
// expensive call by the number of projects on the machine.
func TestSearchEmbedsAtMostOncePerSearch(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	// Lifted from dundee/gdu pkg/remove/trash_error_test.go L116-L116 (MIT) @4361b09ccc5850413bfec35bb2b904d96d2e5cb7.
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	scope := []view.Scope{}
	for _, text := range []string{"widget calibration in the ledger", "widget calibration for billing"} {
		proj := t.TempDir()
		writeSession(t, proj, "5c2ba140-0000-4000-8000-00000000aa02",
			"9f3e1c20-aaaa-bbbb-cccc-00000000aa02", text)
		if _, _, _, err := index.EnsureIndexed(proj, false); err != nil {
			t.Fatalf("EnsureIndexed: %v", err)
		}
		scope = append(scope, view.Scope{Project: paths.ProjectLabel(proj), TDir: proj})
	}

	emb := &countingEmbedder{}
	// A non-nil scope takes the per-project fan-out, not the one store.
	Search("widget calibration", scope, SearchOpts{Limit: 5}, emb)

	if emb.calls > 1 {
		t.Errorf("the query was embedded %d times across %d databases — the round-trip must be memoised, not repeated per database", emb.calls, len(scope))
	}
}

func TestSearchSkipsEmbeddingWhenLexicalLimitIsFull(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	// Lifted from dundee/gdu pkg/remove/trash_error_test.go L116-L116 (MIT) @4361b09ccc5850413bfec35bb2b904d96d2e5cb7.
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	proj := t.TempDir()
	sid := "5c2ba140-0000-4000-8000-00000000aa03"
	writeSession(t, proj, sid,
		"9f3e1c20-aaaa-bbbb-cccc-00000000aa03", "lexical gate beacon")
	db, _, _, err := index.EnsureIndexed(proj, false)
	if err != nil {
		t.Fatalf("EnsureIndexed: %v", err)
	}
	con, err := store.ConnectRW(db)
	if err != nil {
		t.Fatalf("ConnectRW: %v", err)
	}
	if err := store.EnsureVecSchema(con); err != nil {
		_ = con.Close()
		t.Fatalf("EnsureVecSchema: %v", err)
	}
	vec := make([]byte, 12)
	for i, v := range []float32{1, 0, 0} {
		binary.LittleEndian.PutUint32(vec[i*4:], math.Float32bits(v))
	}
	if err := store.VecUpsert(con, sid, "beacon", 1, 3, vec); err != nil {
		_ = con.Close()
		t.Fatalf("VecUpsert: %v", err)
	}
	if err := con.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	emb := &countingEmbedder{}
	scope := []view.Scope{{Project: paths.ProjectLabel(proj), TDir: proj}}
	env := Search("lexical", scope, SearchOpts{Limit: 1}, emb)
	if len(env.Results) != 1 {
		t.Fatalf("keyword search returned %d results, want 1", len(env.Results))
	}
	if emb.calls != 0 {
		t.Fatalf("the full lexical window triggered %d embedding calls", emb.calls)
	}
	if env.VectorCoverage.Ran {
		t.Fatal("vector coverage ran despite a full lexical window")
	}

	// A nonmatching exact query must keep the encoder idle even with spare results.
	exact := Search("absent phrase", scope, SearchOpts{Exact: true, Limit: 5}, emb)
	if len(exact.Results) != 0 || emb.calls != 0 {
		t.Fatalf("exact miss returned %d results and made %d embedding calls", len(exact.Results), emb.calls)
	}
	for _, term := range []string{"lexical AND absent", "lexical NOT lexical", "absent OR invisible"} {
		result := Search(term, scope, SearchOpts{Limit: 5}, emb)
		if len(result.Results) != 0 || emb.calls != 0 {
			t.Fatalf("boolean query %q returned %d results and made %d embedding calls", term, len(result.Results), emb.calls)
		}
	}
	Search("absent phrase", scope, SearchOpts{Limit: 5}, emb)
	if emb.calls != 1 {
		t.Fatalf("ordinary miss made %d embedding calls, want 1", emb.calls)
	}
}
