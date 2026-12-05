// Package retrieve holds FTS5 keyword recall: search, the linear-scan fallback,
// cross-project the cross-project search, and the anchor helpers (lineage walk + ranked anchor
// messages) that the view layer composes into bookend windows.
package retrieve

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/MoonCaves/rawclaw/internal/index"
	"github.com/MoonCaves/rawclaw/internal/parse"
	"github.com/MoonCaves/rawclaw/internal/paths"
	"github.com/MoonCaves/rawclaw/internal/provenance"
	"github.com/MoonCaves/rawclaw/internal/query"
	"github.com/MoonCaves/rawclaw/internal/store"
	"github.com/MoonCaves/rawclaw/internal/text"
)

// reBoolOps strips boolean operators (&& || !) down to spaces so the leftover
// terms can drive snippet highlighting for a raw-match query. Go's RE2 has no
// lookbehind, so the lone-'!' arm is handled by a hand-rolled scan below.
var reBoolOps = regexp.MustCompile(`&&|\|\|`)

// reWhitespace collapses runs of whitespace (the include-tools snippet cleanup).
var reWhitespace = regexp.MustCompile(`\s+`)

// stripBoolOps removes &&, ||, and word-boundary '!' (not preceded by a word
// char), each replaced by a single space.
func stripBoolOps(s string) string {
	s = reBoolOps.ReplaceAllString(s, " ")
	// Remove '!' only when not preceded by a word byte (RE2 lookbehind stand-in).
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '!' && (i == 0 || !isWordByte(s[i-1])) {
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func isWordByte(c byte) bool {
	return text.IsWordByte(c)
}

// Hit is one flat search result returned by Search / LinearFallback:
// (iso, sid, role, is_sub, parent, snip).
type Hit struct {
	ISO        string
	SessionID  string
	Role       string
	IsSubagent bool
	Parent     string
	Snippet    string
	Routine    bool
}

// AllHit is one cross-project cross-project result: a Hit plus the project label and
// the per-project hit count.
type AllHit struct {
	Hit
	Project string
	Hits    int
}

// Anchor is one ranked anchor message from MatchAnchors — a candidate the view
// layer expands into a bookend window. Carries (id, session_id, role, iso,
// parent, snip, cov) plus the fields the view/discovery layers attach downstream.
type Anchor struct {
	Expl       *ScoreExplain // scoring detail requested for this message
	IsSubagent bool
	ID         int
	SessionID  string
	UUID       string // source message uuid — the stable external read-ref handle
	Role       string
	ISO        string
	Parent     string
	Snip       string
	Cov        int

	// OnlyCopySince is the session's only_copy_since watermark: >0 when the backing
	// source file was deleted by the CLI but the row is retained (RawClaw is now the only copy).
	// Surfaced so the only-copy state is clear. 0 = present upstream.
	OnlyCopySince float64

	// Attached by the fusion / discovery layers (zero until set):
	Fused   float64 // RRF score (semantic.Fuse)
	Topic   string  // topic-layer label for this anchor's segment (Fuse / TopicForMessage)
	Root    string  // lineage root session id (LineageRoot)
	Project string  // project label
	DBP     string  // db path this anchor came from
	Rank    int     // original keyword rank (tiebreak)
	Routine bool    // true when the session has an effective routine verdict
}

// SearchParams groups the many optional filters shared by Search / MatchAnchors
// (keeps signatures under the 4-param guideline). A zero value = no filters.
type SearchParams struct {
	RequiredPhrase   string // FTS eligibility constraint shared by mixed lexical and semantic queries.
	Explain          bool
	Role             string // "" = any; else "user"/"assistant"
	Sort             string // "" = relevance; "newest"/"oldest"
	IncludeTools     bool
	IncludeSubagents bool
	Since            string // "" = no bound; else YYYY-MM-DD inclusive
	Before           string // "" = no bound; else YYYY-MM-DD inclusive
	Offset           int    // 0 = no offset; else skip N results
	RawMatch         string // "" = plain path; else explicit FTS5 expr (boolean query)
	MinMessages      int    // 0 = no minimum

	// Scope narrowing for the one store, where project and source are columns
	// rather than a choice of which database to open. Both empty searches the
	// whole corpus. Projects is an exact-match list the caller has already
	// resolved (a path pattern is matched in Go, never pushed into SQL).
	Projects      []string
	CWDs          []string
	TranscriptDir string
	SourceTool    string

	// Exact forces queries directly against the exact tokenchars table
	// (messages_fts_exact) without stemmed fallback (Decision D4, calibre-style).
	Exact bool
}

// StoreFilter maps SearchParams onto the shared message filter
// (D5): the WHERE composition and ORDER BY live in store; the mapping is the
// only translation retrieve owns. The date bounds ride into the SQL WHERE so
// they filter BEFORE the LIMIT/rank (a post-filter would pick the top-N first,
// then silently under-return).
func (p SearchParams) StoreFilter() store.Filter {
	return store.Filter{
		RequiredPhrase:   p.RequiredPhrase,
		IncludeSubagents: p.IncludeSubagents,
		Role:             p.Role,
		MinMessages:      p.MinMessages,
		SinceDate:        p.Since,
		BeforeDate:       p.Before,
		Offset:           p.Offset,
		Projects:         p.Projects,
		CWDs:             p.CWDs,
		TranscriptDir:    p.TranscriptDir,
		SourceTool:       p.SourceTool,
	}
}

func storeFilterSort(p SearchParams) (store.Filter, store.Sort) {
	f := p.StoreFilter()
	switch p.Sort {
	case "newest":
		return f, store.SortNewest
	case "oldest":
		return f, store.SortOldest
	default:
		return f, store.SortRelevance
	}
}

// buildMatch resolves the FTS5 MATCH expression and the highlight terms shared
// buildMatch resolves the FTS5 MATCH expressions (AND-first, OR-fallback) and the highlight terms shared
// by Search and MatchAnchors. ok=false means "no searchable token" — the caller
// returns an empty result.
func buildMatch(q string, p SearchParams) (matchAND, matchOR string, terms []string, multi, ok bool) {
	if p.RawMatch != "" {
		// Explicit boolean query: use the pre-built FTS5 expr verbatim — no
		// OR-rewrite, no coverage re-rank (the operators ARE the intent). terms
		// are only for snippet highlighting.
		parsed := query.ParseTerms(stripBoolOps(q))
		return p.RawMatch, p.RawMatch, parsed, false, true
	}
	clean := query.SanitizeFTS5Query(query.StripStopwords(q))
	if clean == "" || !query.HasSearchableToken(clean) {
		return "", "", nil, false, false
	}
	terms = query.ParseTerms(clean)
	multi = len(terms) > 1
	if !multi {
		return clean, clean, terms, false, true
	}
	// Multi-word queries: AND all tokens first. Only if AND yields 0 hits does
	// the caller (relevance mode only; time-sort modes issue a single query) fall back to OR alternation (ddxfish/sapphire plugins/memory/tools/knowledge_tools.py:1163–1182, AGPL-3.0 @a439e660619af7914228e8b9fc64cfd614103aa6, Decision D3/D4).
	quoted := make([]string, 0, len(terms))
	for _, t := range terms {
		quoted = append(quoted, `"`+strings.ReplaceAll(t, `"`, "")+`"`)
	}
	return strings.Join(quoted, " "), strings.Join(quoted, " OR "), terms, true, true
}

// minTrigram is the shortest query the substring index can answer: a trigram
// index stores three-character sequences, so a two-character probe has no
// trigram to match and the query can only ever return nothing.
const minTrigram = 3

// substringFallback decides whether to re-ask a query of the SUBSTRING index,
// and returns the MATCH expression and highlight terms to ask it with.
//
// THE ROUTING RULE, in one sentence: the word index is asked first, and only a
// query it returned NOTHING for is retried as a substring.
//
// That rule is this short because of how a word tokenizer fails. It matches on
// token boundaries, so a query landing mid-token — "ansac" inside
// "transaction" — is not something it ranks badly, it is something it cannot
// answer at all; it returns zero rows rather than wrong ones. "Zero rows from
// the word index" is therefore the whole signal, and a query the word index CAN
// answer never reaches here, so every existing result's ranking, snippet and
// coverage are untouched.
//
// An explicit boolean query (RawMatch) is excluded: its operators are the
// intent, and a literal substring has no operators to honor.
func substringFallback(q string, p SearchParams, wordHits int) (match string, terms []string, ok bool) {
	if wordHits > 0 || p.RawMatch != "" || p.Exact {
		return "", nil, false
	}
	probe := strings.TrimSpace(q)
	if len([]rune(probe)) < minTrigram {
		return "", nil, false
	}
	// The whole query becomes ONE FTS5 phrase (embedded quotes doubled, which is
	// how FTS5 escapes a quote inside a string), and the trigram tokenizer reads a
	// phrase as a literal substring of the content. It doubles as the single
	// highlight term, lowercased because MakeSnippet matches case-insensitively
	// against lowercased text.
	return `"` + strings.ReplaceAll(probe, `"`, `""`) + `"`, []string{strings.ToLower(probe)}, true
}

// lowerSet returns the distinct, non-empty lowercased terms used for coverage
// counting.
func lowerSet(terms []string) []string {
	seen := make(map[string]struct{}, len(terms))
	out := make([]string, 0, len(terms))
	for _, t := range terms {
		if t == "" {
			continue
		}
		l := strings.ToLower(t)
		if _, ok := seen[l]; ok {
			continue
		}
		seen[l] = struct{}{}
		out = append(out, l)
	}
	return out
}

// coverage counts how many distinct query terms appear in the (already
// lowercased) haystack; for single-term queries the count is always 1.
func coverage(lterms []string, hayLower string, multi bool) int {
	if !multi {
		return 1
	}
	cov := 0
	for _, t := range lterms {
		if strings.Contains(hayLower, t) {
			cov++
		}
	}
	return cov
}

// scoredHit is an intermediate Hit carrying its coverage and RRF score for the re-rank.
type scoredHit struct {
	Hit
	cov   int
	fused float64
}

// Ranking-regime labels reported by ScoreExplain.Method — the honest name of
// the rule that decided a hit's position. These mirror the three branches in
// Search/MatchAnchors exactly (no invented blend):
//   - bm25 only: single-term relevance — pure FTS5 bm25 order (rank, m.id).
//   - bm25 + coverage re-rank: multi-term relevance — stable re-sort by the
//     count of distinct query terms matched; bm25 is the tiebreak.
//   - sort overlay (newest/oldest): a recency sort REPLACES relevance entirely;
//     bm25 and coverage do not influence position.
const (
	MethodRRF          = "rrf"
	MethodBM25         = "bm25 only"
	MethodBM25Coverage = "bm25 + coverage re-rank"
	MethodSortOverlay  = "sort overlay (recency)"
)

// ScoreExplain is the LLM-free, honest breakdown of WHY one hit landed at its
// rank. It carries only what the real ranking actually uses — it does NOT
// fabricate a scalar score. Value is supplied by the ranker when it produced one.
//
// Honesty notes (read these before trusting a field):
//   - BM25 is NOT selected as a scalar by the live query (the SQL orders by the
//     opaque FTS5 `rank` and never reads its value). So BM25Rank is the hit's
//     ORDINAL position in bm25 order, not the bm25 number. -1 means "bm25 did
//     not order this result" (a recency sort overlay was in force).
//   - Coverage is the REAL integer the re-rank uses: distinct query terms found
//     in the hit's coverage haystack. Always 1 for a single-term query.
//   - Recency is a BOOL-as-float flag, not a weight: 1 when a sort overlay set
//     the order, 0 otherwise. There is no recency term blended into relevance.
//   - Final is the hit's 0-based ordinal in the returned slice (its actual
//     position), NOT a computed score. Method names the rule that produced it.
type ScoreExplain struct {
	BM25Rank int      `json:"bm25_rank"`       // ordinal in bm25 order; -1 when a sort overlay ordered the hit
	Coverage int      `json:"coverage"`        // distinct query terms matched (the real re-rank key)
	Recency  float64  `json:"recency"`         // 1 = a recency sort overlay set the order, else 0
	Final    int      `json:"final"`           // 0-based ordinal position in the returned results
	Method   string   `json:"method"`          // ranking regime: one of the Method* constants
	Terms    []string `json:"terms"`           // the lowercased distinct query terms scored against
	Value    float64  `json:"value,omitempty"` // measured fusion score
	Tier     string   `json:"tier"`            // sort tier: "normal" or "routine"
}

// ExplainInputs are the real ranking inputs an explainer needs, captured at the
// same point Search/MatchAnchors compute them. A caller that already ran the
// search passes the ordered Cov values it observed.
type ExplainInputs struct {
	Fused    bool     // the ranker produced a reciprocal-rank score for this result set
	Terms    []string // distinct lowercased query terms (from lowerSet)
	Multi    bool     // true when the query OR-expanded (>1 term) — gates coverage re-rank
	Sort     string   // p.Sort: "" relevance, else "newest"/"oldest" overlay
	Routines []bool   // routine flag per hit, parallel to covs
}

// rankMethod returns the ranking-regime label for the given inputs — the exact
// branch Search/MatchAnchors took.
func rankMethod(in ExplainInputs) string {
	if in.Sort != "" {
		return MethodSortOverlay
	}
	if in.Multi {
		return MethodBM25Coverage
	}
	return MethodBM25
}

// Explain builds one honest ScoreExplain per (already-ordered) coverage value,
// in result order. `covs[i]` is the coverage the ranker computed for the hit at
// position i (Anchor.Cov, or scoredHit.cov). The returned breakdowns describe
// the REAL regime — no invented blend, no fake BM25 scalar.
//
// Under a sort overlay, bm25 did not order the hits, so BM25Rank is -1 and
// Recency is 1. Under relevance, BM25Rank is the hit's bm25 ordinal: for the
// single-term (bm25-only) regime it equals the result position; for the
// multi-term regime it is unknown after the stable coverage re-sort, so it is
// reported as -1 (honest: we cannot recover the pre-resort bm25 ordinal here).
func Explain(covs []int, in ExplainInputs) []ScoreExplain {
	out := make([]ScoreExplain, 0, len(covs))
	for i, cov := range covs {
		out = append(out, in.explainAt(i, cov, i < len(in.Routines) && in.Routines[i]))
	}
	return out
}

func (in ExplainInputs) explainAt(rank, cov int, routine bool) ScoreExplain {
	e := ScoreExplain{
		Coverage: cov,
		Method:   rankMethod(in),
		Terms:    append([]string(nil), in.Terms...),
	}
	e.SetPosition(rank, routine)
	switch e.Method {
	case MethodSortOverlay:
		e.BM25Rank = -1
		e.Recency = 1
	case MethodBM25:
		e.BM25Rank = rank
	default:
		e.BM25Rank = -1
	}
	return e
}

// SetPosition records where the selected hit appears and its routine tier.
func (e *ScoreExplain) SetPosition(rank int, routine bool) {
	e.Final = rank
	e.Tier = "normal"
	if routine {
		e.Tier = "routine"
	}
}

// SetFusion records the ranker's returned score. Each input has its own BM25 rank.
func (e *ScoreExplain) SetFusion(value float64) {
	e.Method = MethodRRF
	e.Value = value
	e.BM25Rank = -1
}

// Search runs the FTS5 keyword query against one project's db and returns up to
// `limit` ranked Hits (OR/coverage re-rank for multi-term plain queries; a
// single-term query is byte-identical to a plain FTS5 MATCH).
func Search(dbp, q string, limit int, p SearchParams) []Hit {
	scored, _ := searchScored(dbp, q, limit, p)
	n := min(len(scored), max(0, limit))
	out := make([]Hit, 0, n)
	for i := range n {
		out = append(out, scored[i].Hit)
	}
	return out
}

// SearchExplained runs the same ranking as Search and returns the top-`limit`
// Hits alongside a parallel, honest ScoreExplain per hit (explains[i] explains
// out[i]). It is the clean entrypoint the cli calls behind --debug-search; no
// extra query, no behavior change — the order is byte-identical to Search.
func SearchExplained(dbp, q string, limit int, p SearchParams) (out []Hit, explains []ScoreExplain) {
	scored, in := searchScored(dbp, q, limit, p)
	if limit < 0 {
		limit = 0
	}
	n := len(scored)
	if n > limit {
		n = limit
	}
	out = make([]Hit, 0, n)
	covs := make([]int, 0, n)
	routines := make([]bool, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, scored[i].Hit)
		covs = append(covs, scored[i].cov)
		routines = append(routines, scored[i].Routine)
	}
	in.Routines = routines
	explains = Explain(covs, in)
	if in.Fused {
		for i := range explains {
			explains[i].SetFusion(scored[i].fused)
		}
	}
	return out, explains
}

// rrfAnchors fuses multiple lists of SearchAnchor using RRF with parameter k=60.
// Lifted from paradedb/paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L49-L60 (AGPL-3.0)
// and yoanbernabeu/grepai search/hybrid.go#L57-L89 (MIT).
// Rank computation consumes SQL DENSE_RANK() OVER (ORDER BY bm25) directly from store.SearchAnchor.Rank,
// so equal-relevance hits produce equal Fused scores.
//
//nolint:dupl // Preserve the cited RRF port for this native result type without a shared runtime adapter.
func rrfAnchors(k float64, limit int, lists ...[]store.SearchAnchor) ([]store.SearchAnchor, map[int]float64) {
	// Lifted from paradedb/paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L49-L60 (AGPL-3.0) @c9395676e2299d2b156ae827161efdd15f08486a:
	// sum(1.0 / (60 + rank)) grouped by entity id, consuming SQL RANK() OVER (ORDER BY bm25) directly.
	// Chunk accumulator with last-wins retention keyed by native integer row ID a.ID lifted from yoanbernabeu/grepai search/hybrid.go#L61-L68 (MIT) @b355512615aafbea65baeaa6a478fbd1c70f3e24.
	scores := make(map[int]float64)
	anchorMap := make(map[int]store.SearchAnchor)
	for _, list := range lists {
		for _, a := range list {
			id := a.ID
			scores[id] += 1.0 / (k + float64(a.Rank))
			anchorMap[id] = a
		}
	}
	// Lifted from yoanbernabeu/grepai search/hybrid.go#L70-L75 (MIT) @b355512615aafbea65baeaa6a478fbd1c70f3e24:
	// materialize slice directly from scores map.
	results := make([]store.SearchAnchor, 0, len(scores))
	for id := range scores {
		results = append(results, anchorMap[id])
	}
	// Lifted from paradedb/paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L67 (AGPL-3.0) @c9395676e2299d2b156ae827161efdd15f08486a:
	// ORDER BY score DESC, o.order_id (secondary tie-break by ID).
	sort.Slice(results, func(i, j int) bool {
		si := scores[results[i].ID]
		sj := scores[results[j].ID]
		if si != sj {
			return si > sj
		}
		return results[i].ID < results[j].ID
	})
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results, scores
}

// rrfHits fuses multiple lists of SearchHit using RRF with parameter k=60.
// Lifted from paradedb/paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L49-L60 (AGPL-3.0)
// and yoanbernabeu/grepai search/hybrid.go#L57-L89 (MIT).
// Rank computation consumes SQL DENSE_RANK() OVER (ORDER BY bm25) directly from store.SearchHit.Rank,
// so equal-relevance hits produce equal Fused scores.
//
//nolint:dupl // Preserve the cited RRF port for this native result type without a shared runtime adapter.
func rrfHits(k float64, limit int, lists ...[]store.SearchHit) ([]store.SearchHit, map[int]float64) {
	// Lifted from paradedb/paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L49-L60 (AGPL-3.0) @c9395676e2299d2b156ae827161efdd15f08486a:
	// sum(1.0 / (60 + rank)) grouped by entity id, consuming SQL RANK() OVER (ORDER BY bm25) directly.
	// Chunk accumulator with last-wins retention keyed by native integer row ID h.ID lifted from yoanbernabeu/grepai search/hybrid.go#L61-L68 (MIT) @b355512615aafbea65baeaa6a478fbd1c70f3e24.
	scores := make(map[int]float64)
	hitMap := make(map[int]store.SearchHit)
	for _, list := range lists {
		for _, h := range list {
			id := h.ID
			scores[id] += 1.0 / (k + float64(h.Rank))
			hitMap[id] = h
		}
	}
	// Lifted from yoanbernabeu/grepai search/hybrid.go#L70-L75 (MIT) @b355512615aafbea65baeaa6a478fbd1c70f3e24:
	// materialize slice directly from scores map.
	results := make([]store.SearchHit, 0, len(scores))
	for id := range scores {
		results = append(results, hitMap[id])
	}
	// Lifted from paradedb/paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L67 (AGPL-3.0) @c9395676e2299d2b156ae827161efdd15f08486a:
	// ORDER BY score DESC, o.order_id (secondary tie-break by ID).
	sort.Slice(results, func(i, j int) bool {
		si := scores[results[i].ID]
		sj := scores[results[j].ID]
		if si != sj {
			return si > sj
		}
		return results[i].ID < results[j].ID
	})
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results, scores
}

// searchScored is the shared engine for Search/SearchExplained: it runs the FTS5
// query, applies the coverage re-rank, and returns the FULLY ORDERED scoredHit
// slice (pre-limit) plus the ExplainInputs that describe the regime used. The
// returned slice carries the real cov values the ranking consumed.
func searchScored(dbp, q string, limit int, p SearchParams) ([]scoredHit, ExplainInputs) {
	con, err := store.ConnectRO(dbp)
	if err != nil {
		return nil, ExplainInputs{}
	}
	defer con.Close()

	matchAND, matchOR, terms, multi, ok := buildMatch(q, p)
	if !ok {
		return nil, ExplainInputs{}
	}

	// Overfetch so tool-only filtering + coverage re-rank still reach `limit`;
	// wider for multi-term OR (base 8 vs 4, scaled per the cases below).
	base := 4
	if multi {
		base = 8
	}
	var fetch int
	switch {
	case !p.IncludeTools:
		fetch = limit * base
	case multi:
		fetch = limit * 2
	default:
		fetch = limit
	}

	filt, srt := storeFilterSort(p)
	var hits []store.SearchHit
	var hitScores map[int]float64

	//nolint:dupl,gocritic // Keep native hit and anchor dispatch shape without callbacks or style-only switch rewrites.
	if p.Exact {
		// Calibre-style --exact flag (calibre src/calibre/db/fts/connect.py:164–165, Decision D4)
		hits, _ = store.SearchHitsExact(con, matchAND, filt, srt, fetch)
		if len(hits) == 0 && multi {
			if orHits, orErr := store.SearchHitsExact(con, matchOR, filt, srt, fetch); orErr == nil && len(orHits) > 0 {
				hits = orHits
			}
		}
	} else if p.Sort == "newest" || p.Sort == "oldest" {
		// Time-order mode bypasses rank expressions and score fusion entirely, ordering purely by SQL timestamp
		// (lifted from openclaw/clickclack apps/api/internal/store/sqlite/search_pages.go#L81-L84, MIT @fa52084a04bf72e926eb593db02775043b3271fc).
		// rawclaw: clickclack shows only SearchSortNewest; "oldest" is the same comparator with ASC, language scaffolding.
		// rawclaw: no AND->OR retry on this path by design; the retry is cited for relevance mode only (buildMatch, sapphire).
		// policy: 2026-09-07 single stemmed query; messages_fts (porter) is a measured superset of messages_fts_exact, 0 exact-only rows on 4 queries see docs/design/exact-tier-notes.md
		hits, _ = store.SearchHits(con, matchAND, filt, srt, fetch)
	} else {
		// Default mode: grepai ReciprocalRankFusion k=60 over exact + stemmed lists (grepai search/hybrid.go:57–89, Decision D4, D5, D6)
		exactHits, _ := store.SearchHitsExact(con, matchAND, filt, srt, fetch)
		if len(exactHits) == 0 && multi {
			if orHits, orErr := store.SearchHitsExact(con, matchOR, filt, srt, fetch); orErr == nil && len(orHits) > 0 {
				exactHits = orHits
			}
		}
		stemmedHits, _ := store.SearchHits(con, matchAND, filt, srt, fetch)
		if len(stemmedHits) == 0 && multi {
			if orHits, orErr := store.SearchHits(con, matchOR, filt, srt, fetch); orErr == nil && len(orHits) > 0 {
				stemmedHits = orHits
			}
		}
		if len(exactHits) > 0 || len(stemmedHits) > 0 {
			hits, hitScores = rrfHits(60.0, fetch, exactHits, stemmedHits)
		}
	}

	if subMatch, subTerms, route := substringFallback(q, p, len(hits)); route {
		if sub, sErr := store.SearchHitsSubstring(con, subMatch, filt, srt, fetch); sErr == nil && len(sub) > 0 {
			// One literal substring is one term, so the multi-term OR/coverage
			// re-rank does not apply to what comes back.
			hits, terms, multi = sub, subTerms, false
		}
	}

	routines, _ := store.RoutineSet(con)
	lterms := lowerSet(terms)
	scored := make([]scoredHit, 0, len(hits))
	for _, h := range hits {
		disp, ok := resolveSnippet(h.Snippet, h.Content, terms, p.IncludeTools)
		if !ok {
			continue
		}
		cov := coverage(lterms, strings.ToLower(haystackFor(p.IncludeTools, h.Content)), multi)
		// Lifted from yoanbernabeu/grepai search/hybrid.go#L70-L75 (MIT) @b355512615aafbea65baeaa6a478fbd1c70f3e24:
		// direct integer chunk score lookup.
		var fused float64
		if hitScores != nil {
			fused = hitScores[h.ID]
		}
		scored = append(scored, scoredHit{
			Hit: Hit{
				ISO:        h.ISO,
				SessionID:  h.SessionID,
				Role:       h.Role,
				IsSubagent: h.IsSubagent,
				Parent:     h.Parent,
				Snippet:    disp,
				Routine:    routines[h.SessionID],
			},
			cov:   cov,
			fused: fused,
		})
	}

	// Relevance mode re-rank:
	// Lifted from yoanbernabeu/grepai search/hybrid.go#L81-L83 (fused RRF score takes precedence)
	if p.Sort == "" {
		sort.SliceStable(scored, func(i, j int) bool {
			return scored[i].fused > scored[j].fused
		})
	}

	return scored, ExplainInputs{Terms: lterms, Multi: multi, Sort: p.Sort, Fused: hitScores != nil}
}

// haystackFor returns the coverage haystack: raw content when tools are
// included, else the tool-stripped form (content for include-tools,
// StripTools(content) otherwise).
func haystackFor(includeTools bool, content string) string {
	if includeTools {
		return content
	}
	return parse.StripGenerated(content)
}

// resolveSnippet returns the display snippet and whether the record matched.
// With includeTools, it normalizes whitespace; otherwise, it removes generated
// material (tool runs and envelopes) and builds a highlighted snippet.
func resolveSnippet(snippet, content string, terms []string, includeTools bool) (string, bool) {
	if includeTools {
		return strings.TrimSpace(reWhitespace.ReplaceAllString(snippet, " ")), true
	}
	return query.MakeSnippet(parse.StripGenerated(content), terms)
}

// LinearFallback is the FTS5-absent linear scan over a project's JSONL, honoring
// the same flags + phrase (substring/adjacency) semantics.
//
// NOTE: modernc.org/sqlite always has FTS5, so this path is dead in practice —
// kept for parity with the FTS5 path.
func LinearFallback(transcriptDir, q string, limit int, p SearchParams) []Hit {
	clean := query.SanitizeFTS5Query(query.StripStopwords(q))
	terms := query.ParseTerms(clean)
	if len(terms) == 0 {
		return []Hit{}
	}

	type linHit struct {
		epoch float64
		Hit
	}
	var hits []linHit

	for _, f := range paths.ContainedJSONL(transcriptDir) {
		sid, isSub, parent := provenance.SessionIDFor(f, transcriptDir)
		if isSub != 0 && !p.IncludeSubagents {
			continue
		}
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(fh)
		scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
		for scanner.Scan() {
			var obj map[string]any
			if err := json.Unmarshal(scanner.Bytes(), &obj); err != nil {
				continue
			}
			typ, _ := obj["type"].(string)
			if !isIndexableType(typ) {
				continue
			}
			rolev := parse.MsgRole(obj)
			if p.Role != "" && rolev != p.Role {
				continue
			}
			text := parse.ExtractText(obj)
			var hay string
			if p.IncludeTools {
				hay = strings.ToLower(text)
			} else {
				hay = strings.ToLower(parse.StripGenerated(text))
			}
			if !containsAll(hay, terms) { // AND; phrases as substrings (adjacency)
				continue
			}
			iso, _ := obj["timestamp"].(string)
			iso10 := first10(iso)
			if (p.Since != "" && iso10 < p.Since) || (p.Before != "" && iso10 > p.Before) {
				continue
			}
			base := text
			if !p.IncludeTools {
				base = parse.StripGenerated(text)
			}
			snip, present := query.MakeSnippet(base, terms)
			if !present { // tool-only match — excluded by default
				continue
			}
			hits = append(hits, linHit{
				epoch: parse.ISOToEpoch(iso),
				Hit: Hit{
					ISO:        iso,
					SessionID:  sid,
					Role:       rolev,
					IsSubagent: isSub != 0,
					Parent:     parent,
					Snippet:    snip,
				},
			})
		}
		fh.Close()
	}

	// Sort by epoch; reverse (newest first) unless the sort mode is "oldest".
	reverse := p.Sort != "oldest"
	sort.SliceStable(hits, func(i, j int) bool {
		if reverse {
			return hits[i].epoch > hits[j].epoch
		}
		return hits[i].epoch < hits[j].epoch
	})

	if limit < 0 {
		limit = 0
	}
	out := make([]Hit, 0, limit)
	for i := 0; i < len(hits) && i < limit; i++ {
		out = append(out, hits[i].Hit)
	}
	return out
}

// SearchAll is cross-project discovery: search every project, surface each matching
// project's most-recent hit, ordered by recency. `pathPred` (may be nil) filters
// which projects are touched.
func SearchAll(q string, limit int, p SearchParams, pathPred func(cwd string) bool) []AllHit {
	best := map[string]AllHit{}

	for _, d := range paths.AllProjectDirs() {
		if pathPred != nil && !pathPred(paths.ProjectCWD(d)) {
			continue
		}
		dbp, _, _, err := index.EnsureIndexed(d, false)
		if err != nil {
			continue
		}
		res := Search(dbp, q, limit, p)
		if len(res) == 0 {
			continue
		}
		label := paths.ProjectLabel(d)
		// Most-recent matching message in this project (max by ISO, "" coerced).
		row := res[0]
		for _, r := range res[1:] {
			if r.ISO > row.ISO {
				row = r
			}
		}
		best[label] = AllHit{Hit: row, Project: label, Hits: len(res)}
	}

	out := make([]AllHit, 0, len(best))
	for _, v := range best {
		out = append(out, v)
	}
	// Sort by ISO; reverse (newest first) unless the sort mode is "oldest".
	// Stable so equal keys keep their discovery order.
	reverse := p.Sort != "oldest"
	sort.SliceStable(out, func(i, j int) bool {
		if reverse {
			return out[i].ISO > out[j].ISO
		}
		return out[i].ISO < out[j].ISO
	})

	if limit < 0 {
		limit = 0
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// LineageRoot walks parent_id to the conversation root (capped at 64 hops).
func LineageRoot(con *sql.DB, sid string) string {
	const cap = 64
	seen := map[string]struct{}{}
	cur := sid
	for cur != "" {
		if _, ok := seen[cur]; ok {
			break
		}
		if len(seen) >= cap {
			break
		}
		seen[cur] = struct{}{}
		parent := store.ParentOf(con, cur)
		if parent == "" {
			break
		}
		cur = parent
	}
	return cur
}

// MatchAnchors runs FTS5 recall and returns ranked Anchor messages (the
// OR/coverage logic of Search, returning message ids for the view layer).
// `fetch` is the overfetch ceiling.
func MatchAnchors(con *sql.DB, q string, fetch int, p SearchParams) []Anchor {
	matchAND, matchOR, terms, multi, ok := buildMatch(q, p)
	if !ok {
		return []Anchor{}
	}
	filt, srt := storeFilterSort(p)
	var anchors []store.SearchAnchor
	var anchorScores map[int]float64

	//nolint:dupl,gocritic // Keep native hit and anchor dispatch shape without callbacks or style-only switch rewrites.
	if p.Exact {
		// Calibre-style --exact flag (calibre src/calibre/db/fts/connect.py:164–165, Decision D4)
		anchors, _ = store.SearchAnchorsExact(con, matchAND, filt, srt, fetch)
		if len(anchors) == 0 && multi {
			if orAnchors, orErr := store.SearchAnchorsExact(con, matchOR, filt, srt, fetch); orErr == nil && len(orAnchors) > 0 {
				anchors = orAnchors
			}
		}
	} else if p.Sort == "newest" || p.Sort == "oldest" {
		// Time-order mode bypasses rank expressions and score fusion entirely, ordering purely by SQL timestamp
		// (lifted from openclaw/clickclack apps/api/internal/store/sqlite/search_pages.go#L81-L84, MIT @fa52084a04bf72e926eb593db02775043b3271fc).
		// rawclaw: clickclack shows only SearchSortNewest; "oldest" is the same comparator with ASC, language scaffolding.
		// rawclaw: no AND->OR retry on this path by design; the retry is cited for relevance mode only (buildMatch, sapphire).
		// policy: 2026-09-07 single stemmed query; messages_fts (porter) is a measured superset of messages_fts_exact, 0 exact-only rows on 4 queries see docs/design/exact-tier-notes.md
		anchors, _ = store.SearchAnchors(con, matchAND, filt, srt, fetch)
	} else {
		// Default mode: grepai ReciprocalRankFusion k=60 over exact + stemmed lists (grepai search/hybrid.go:57–89, Decision D4, D5, D6)
		exactAnchors, _ := store.SearchAnchorsExact(con, matchAND, filt, srt, fetch)
		if len(exactAnchors) == 0 && multi {
			if orAnchors, orErr := store.SearchAnchorsExact(con, matchOR, filt, srt, fetch); orErr == nil && len(orAnchors) > 0 {
				exactAnchors = orAnchors
			}
		}
		stemmedAnchors, _ := store.SearchAnchors(con, matchAND, filt, srt, fetch)
		if len(stemmedAnchors) == 0 && multi {
			if orAnchors, orErr := store.SearchAnchors(con, matchOR, filt, srt, fetch); orErr == nil && len(orAnchors) > 0 {
				stemmedAnchors = orAnchors
			}
		}
		if len(exactAnchors) > 0 || len(stemmedAnchors) > 0 {
			anchors, anchorScores = rrfAnchors(60.0, fetch, exactAnchors, stemmedAnchors)
		}
	}

	// Same substring routing as searchScored — the rule is documented once, on
	// substringFallback.
	if subMatch, subTerms, route := substringFallback(q, p, len(anchors)); route {
		if sub, sErr := store.SearchAnchorsSubstring(con, subMatch, filt, srt, fetch); sErr == nil && len(sub) > 0 {
			anchors, terms, multi = sub, subTerms, false
		}
	}

	routines, _ := store.RoutineSet(con)
	lterms := lowerSet(terms)
	in := ExplainInputs{Terms: lterms, Multi: multi, Sort: p.Sort, Fused: anchorScores != nil}
	out := []Anchor{}
	for rank, a := range anchors {
		disp, ok := resolveSnippet(a.Snippet, a.Content, terms, p.IncludeTools)
		if !ok {
			continue
		}
		cov := coverage(lterms, strings.ToLower(haystackFor(p.IncludeTools, a.Content)), multi)
		// Lifted from yoanbernabeu/grepai search/hybrid.go#L70-L75 (MIT) @b355512615aafbea65baeaa6a478fbd1c70f3e24:
		// direct lookup by native integer ID a.ID.
		var fused float64
		if anchorScores != nil {
			fused = anchorScores[a.ID]
		}
		var explanation *ScoreExplain
		if p.Explain {
			score := in.explainAt(rank, cov, routines[a.SessionID])
			if in.Fused {
				score.SetFusion(fused)
			}
			explanation = &score
		}
		out = append(out, Anchor{
			IsSubagent:    a.IsSubagent,
			Expl:          explanation,
			ID:            a.ID,
			SessionID:     a.SessionID,
			UUID:          a.UUID,
			Role:          a.Role,
			ISO:           a.ISO,
			Parent:        a.Parent,
			Snip:          disp,
			Cov:           cov,
			Fused:         fused,
			OnlyCopySince: a.OnlyCopySince, // 0 when NULL (present)
			Project:       a.Project,       // "" from a database that predates the scope columns
			Routine:       routines[a.SessionID],
		})
	}

	// Relevance mode re-rank:
	// Lifted from yoanbernabeu/grepai search/hybrid.go#L81-L83 (fused RRF score takes precedence)
	if p.Sort == "" {
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].Fused > out[j].Fused
		})
	}
	return out
}

// isIndexableType reports whether a JSONL record type is one RawClaw indexes.
func isIndexableType(typ string) bool {
	return slices.Contains(parse.IndexableTypes, typ)
}

// containsAll reports whether every term is a substring of hay.
func containsAll(hay string, terms []string) bool {
	for _, t := range terms {
		if !strings.Contains(hay, t) {
			return false
		}
	}
	return true
}

// first10 delegates to text.First10.
func first10(iso string) string {
	return text.First10(iso)
}
