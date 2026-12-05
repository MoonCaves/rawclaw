// FTS read surface: the two keyword-recall queries (flat hits and anchor rows)
// over messages_fts + messages + sessions, with dynamic filter composition.
// MATCH-expression building (OR-rewrite, sanitizing) stays in the retrieve
// layer — store receives the finished FTS5 expression and owns only the SQL.
package store

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
)

// Filter is the shared WHERE composition for SearchHits / SearchAnchors (D5).
// The zero value applies only the top-level-sessions filter (IncludeSubagents
// false = s.is_subagent=0, matching the consumers' default).
type Filter struct {
	RequiredPhrase   string // When set, the message must satisfy this FTS phrase expression.
	IncludeSubagents bool   // false = top-level sessions only (s.is_subagent=0)
	Role             string // "" = any; else m.role=Role
	MinMessages      int    // 0 = no minimum; else s.message_count >= MinMessages
	SinceDate        string // "" = no bound; else substr(m.ts_iso,1,10) >= SinceDate (YYYY-MM-DD inclusive)
	BeforeDate       string // "" = no bound; else substr(m.ts_iso,1,10) <= BeforeDate (YYYY-MM-DD inclusive)
	Offset           int    // 0 = no offset; else SQL OFFSET Offset

	// Scope, for the one store that holds every project. Which project a
	// session belongs to is a column here, so narrowing to a project is a WHERE
	// clause rather than a choice of which file to open. Both are empty by
	// default, which searches everything.
	//
	// Projects is an exact-match list, not a pattern: a caller with a regex
	// (--include-path) resolves it against DistinctProjects first and passes
	// the projects that matched. Keeping the pattern out of SQL means the
	// regex keeps Go's semantics instead of SQLite's.
	Projects      []string // empty = every project; else s.project IN (...)
	CWDs          []string // recorded working directories selected by the path patterns
	TranscriptDir string   // Physical folder containing the selected transcript files.
	SourceTool    string   // "" = every source; else s.source_tool = SourceTool
}

// Sort selects the ORDER BY for SearchHits / SearchAnchors (D5).
type Sort int

const (
	// SortRelevance orders by FTS5 bm25 rank, then m.id (the default).
	SortRelevance Sort = iota
	// SortNewest orders by m.ts DESC, m.id DESC (a recency overlay — replaces
	// relevance entirely).
	SortNewest
	// SortOldest orders by m.ts ASC, m.id ASC.
	SortOldest
)

// orderClause maps a Sort onto its SQL ORDER BY — byte-identical to the
// retrieve layer's clauses.
func orderClause(s Sort) string {
	switch s {
	case SortNewest:
		return "ORDER BY m.ts DESC, m.id DESC"
	case SortOldest:
		return "ORDER BY m.ts ASC, m.id ASC"
	default:
		return "ORDER BY rank, m.id"
	}
}

// ftsTable names which of the two FTS5 indexes a query reads. Both cover the
// same content of the same message rows and differ only in tokenizer, so
// choosing between them is a table name and nothing more. Every value is a
// constant defined here — a table name cannot be a bound parameter in SQL, and
// none of these ever comes from a caller's input.
type ftsTable string

const (
	// wordTable is the unified word-tokenized index: the default, and the one whose
	// bm25 ranking every existing result order is built on.
	wordTable ftsTable = "messages_fts"
	// exactTable is the unstemmed exact index (Decision D1, D2).
	exactTable ftsTable = "messages_fts_exact"
	// trigramTable is the substring index, for the queries wordTable cannot
	// answer because they do not fall on token boundaries.
	trigramTable ftsTable = "messages_fts_trigram"
)

// ftsWhere composes the shared WHERE clause list + args for an FTS query:
// MATCH first, then the optional filters in the consumers' exact order
// (subagent, role, min-messages, since, before).
func ftsWhere(tbl ftsTable, match string, f Filter) (where []string, args []any) {
	return f.appendWhere([]string{string(tbl) + " MATCH ?"}, []any{match})
}

// appendWhere applies the same eligibility predicates before keyword or vector ranking.
func (f Filter) appendWhere(where []string, args []any) ([]string, []any) {
	if !f.IncludeSubagents {
		where = append(where, "s.is_subagent=0")
	}
	if f.Role != "" {
		where = append(where, "m.role=?")
		args = append(args, f.Role)
	}
	if f.MinMessages != 0 {
		where = append(where, "s.message_count >= ?")
		args = append(args, f.MinMessages)
	}
	if f.SinceDate != "" {
		where = append(where, "m.ts_iso >= ?")
		args = append(args, f.SinceDate)
	}
	if f.BeforeDate != "" {
		where = append(where, "m.ts_iso <= ?")
		args = append(args, f.BeforeDate+"T23:59:59.999999999Z")
	}
	where, args = appendProjectFilters(where, args, f.Projects, f.CWDs)
	if f.TranscriptDir != "" {
		prefix := strings.TrimRight(f.TranscriptDir, string(filepath.Separator)) + string(filepath.Separator)
		where = append(where, "substr(s.source_path, 1, length(?)) = ?")
		args = append(args, prefix, prefix)
	}
	if f.SourceTool != "" {
		where = append(where, "s.source_tool=?")
		args = append(args, f.SourceTool)
	}
	if f.RequiredPhrase != "" {
		where = append(where, "m.id IN (SELECT rowid FROM messages_fts WHERE messages_fts MATCH ?)")
		args = append(args, f.RequiredPhrase)
	}
	return where, args
}

func appendProjectFilters(where []string, args []any, projects, directories []string) ([]string, []any) {
	if len(projects) > 0 {
		where = append(where, "s.project IN ("+placeholders(len(projects))+")")
		for _, p := range projects {
			args = append(args, p)
		}
	}
	if directories != nil {
		if len(directories) == 0 {
			where = append(where, "1 = 0")
		} else {
			// A single binding leaves room for every directory in the ranked query.
			encoded, _ := json.Marshal(directories)
			where = append(where, "COALESCE(s.cwd,'') IN (SELECT value FROM json_each(?))")
			args = append(args, string(encoded))
		}
	}
	return where, args
}

// placeholders builds the "?,?,?" list for an IN clause of n values. n is a
// count the caller already holds, never user text, so nothing here is
// interpolated from input.
func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// DistinctProjects returns every project label present in the store, sorted.
// A caller holding a path pattern resolves it here — matching in Go — and
// passes the winners as Filter.Projects. Rows with no project (indexed before
// the scope columns existed) are left out, because there is no label to match
// a pattern against.
func DistinctProjects(con *sql.DB) ([]string, error) {
	rows, err := con.Query("SELECT DISTINCT project FROM sessions WHERE project IS NOT NULL AND project<>'' ORDER BY project")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ProjectScope pairs a project label with the working directory it was
// recorded under. A pattern over paths (--include-path) needs the directory,
// while the filter that follows keys on the label, so both have to travel
// together.
type ProjectScope struct {
	Project string
	CWD     string // "" when the session predates the scope columns
}

// DistinctScopes returns every (project, working directory) pair in the store,
// sorted by label. This is the one store's answer to "which projects exist and
// where do they live" — the question that used to require walking the
// transcript directories on disk. A project indexed from more than one
// directory appears once per directory, so a pattern matching any of them
// selects the label.
func DistinctScopes(con *sql.DB) ([]ProjectScope, error) {
	rows, err := con.Query(`SELECT DISTINCT project, COALESCE(cwd,'') FROM sessions
	                        WHERE project IS NOT NULL AND project<>'' ORDER BY project, 2`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProjectScope
	for rows.Next() {
		var ps ProjectScope
		if err := rows.Scan(&ps.Project, &ps.CWD); err != nil {
			return nil, err
		}
		out = append(out, ps)
	}
	return out, rows.Err()
}

// SearchHit is one flat keyword-recall row: the session/message columns plus
// the raw content (for the tool-stripped snippet rebuild + coverage count) and
// the FTS5-built snippet.
type SearchHit struct {
	ID         int
	SessionID  string
	Role       string
	ISO        string
	IsSubagent bool
	Parent     string
	Content    string
	Snippet    string
	BM25       float64
	Rank       int
}

// SearchHits runs the flat FTS5 keyword query and returns up to `limit` rows in
// the requested order. `match` is a finished FTS5 MATCH expression. The snippet
// format — snippet(messages_fts,0,'>>>','<<<','…',16) — is part of the output
// contract and stays byte-identical. [retrieve.searchScored]
func SearchHits(con *sql.DB, match string, f Filter, s Sort, limit int) ([]SearchHit, error) {
	return searchHits(con, wordTable, match, f, s, limit)
}

// SearchHitsExact runs SearchHits against the unstemmed exact index
// (Decision D1, D4).
func SearchHitsExact(con *sql.DB, match string, f Filter, s Sort, limit int) ([]SearchHit, error) {
	return searchHits(con, exactTable, match, f, s, limit)
}

// SearchHitsSubstring is SearchHits against the trigram index instead of the
// word index: same filters, same order, same row shape. `match` is an FTS5
// phrase, which the trigram tokenizer answers as a literal substring of the
// content — so this reaches the hits a word-boundary tokenizer cannot.
func SearchHitsSubstring(con *sql.DB, match string, f Filter, s Sort, limit int) ([]SearchHit, error) {
	return searchHits(con, trigramTable, match, f, s, limit)
}

// searchHits is the shared body: identical SQL for both indexes, with the FTS
// table it joins and snippets from selected by tbl.
// Lifted from paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L32-L60 (DENSE_RANK window query over BM25).
func searchHits(con *sql.DB, tbl ftsTable, match string, f Filter, s Sort, limit int) ([]SearchHit, error) {
	where, args := ftsWhere(tbl, match, f)
	offsetClause := ""
	innerArgs := append([]any{}, args...)
	innerArgs = append(innerArgs, limit)
	if f.Offset > 0 {
		offsetClause = " OFFSET ?"
		innerArgs = append(innerArgs, f.Offset)
	}

	// SQLite FTS5 bm25() returns negative values where lower is better (sqlite.org/fts5.html#bm25), so ascending order puts the best hits first (matching ParadeDB score DESC).
	sqlText := `SELECT id, session_id, role, ts_iso, is_subagent, parent_id, content, snip, bm25_score,
	                   RANK() OVER (ORDER BY bm25_score) AS rank
	            FROM (
	                SELECT m.id, m.ts, m.session_id, m.role, m.ts_iso, s.is_subagent, s.parent_id, m.content,
	                       snippet(` + string(tbl) + `,0,'>>>','<<<','…',16) AS snip,
	                       bm25(` + string(tbl) + `) AS bm25_score
	                FROM ` + string(tbl) + ` JOIN messages m ON m.id=` + string(tbl) + `.rowid
	                JOIN sessions s ON s.id=m.session_id
	                WHERE ` + strings.Join(where, " AND ") + " " + orderClause(s) + ` LIMIT ?` + offsetClause + `
	            ) m ` + orderClause(s)

	rows, err := con.Query(sqlText, innerArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SearchHit
	for rows.Next() {
		var (
			id        int
			sid       string
			role      sql.NullString
			iso       sql.NullString
			isSub     int
			parent    sql.NullString
			content   sql.NullString
			snip      sql.NullString
			bm25Score sql.NullFloat64
			denseRank int
		)
		if err := rows.Scan(&id, &sid, &role, &iso, &isSub, &parent, &content, &snip, &bm25Score, &denseRank); err != nil {
			return nil, err
		}
		out = append(out, SearchHit{
			ID:         id,
			SessionID:  sid,
			Role:       role.String,
			ISO:        iso.String,
			IsSubagent: isSub != 0,
			Parent:     parent.String,
			Content:    content.String,
			Snippet:    snip.String,
			BM25:       bm25Score.Float64,
			Rank:       denseRank,
		})
	}
	return out, rows.Err()
}

// SearchAnchor is one anchor-recall row: a SearchHit shape keyed by message id,
// plus the source uuid (the stable read-ref handle) and the session's
// only_copy_since watermark (>0 = source file deleted by CLI, RawClaw is only copy).
type SearchAnchor struct {
	ID            int
	SessionID     string
	UUID          string
	Role          string
	ISO           string
	IsSubagent    bool
	Parent        string
	Content       string
	OnlyCopySince float64
	Snippet       string
	// Project is the label the session was indexed under. In a per-project
	// database every row carries the same value and the caller already knows
	// it; in the one store it is the only thing that says where a hit came
	// from, so it has to ride along with the row.
	Project string
	BM25    float64
	Rank    int
}

// SearchAnchors runs the anchor-recall FTS5 query — the same filters and order
// as SearchHits, returning message ids + uuid + only_copy_since for the view
// layer to expand into bookend windows. [retrieve.MatchAnchors]
func SearchAnchors(con *sql.DB, match string, f Filter, s Sort, limit int) ([]SearchAnchor, error) {
	return searchAnchors(con, wordTable, match, f, s, limit)
}

// SearchAnchorsExact runs SearchAnchors against the unstemmed exact index
// (Decision D1, D4).
func SearchAnchorsExact(con *sql.DB, match string, f Filter, s Sort, limit int) ([]SearchAnchor, error) {
	return searchAnchors(con, exactTable, match, f, s, limit)
}

// SearchAnchorsSubstring is SearchAnchors against the trigram index — the
// anchor-recall half of SearchHitsSubstring.
func SearchAnchorsSubstring(con *sql.DB, match string, f Filter, s Sort, limit int) ([]SearchAnchor, error) {
	return searchAnchors(con, trigramTable, match, f, s, limit)
}

// searchAnchors is the shared body for both indexes; see searchHits.
// Lifted from paradedb pg_search/tests/pg_regress/sql/reciprocal_rank_fusion.sql#L32-L60 (DENSE_RANK window query over BM25).
func searchAnchors(con *sql.DB, tbl ftsTable, match string, f Filter, s Sort, limit int) ([]SearchAnchor, error) {
	where, args := ftsWhere(tbl, match, f)
	offsetClause := ""
	innerArgs := append([]any{}, args...)
	innerArgs = append(innerArgs, limit)
	if f.Offset > 0 {
		offsetClause = " OFFSET ?"
		innerArgs = append(innerArgs, f.Offset)
	}

	// SQLite FTS5 bm25() returns negative values where lower is better (sqlite.org/fts5.html#bm25), so ascending order puts the best hits first (matching ParadeDB score DESC).
	sqlText := `SELECT mid, sid, uuid, role, iso, is_subagent, parent, content, onlyCopy, project, snip, bm25_score,
	                   RANK() OVER (ORDER BY bm25_score) AS rank
	            FROM (
	                SELECT m.id, m.ts, m.id AS mid, m.session_id AS sid, m.uuid, m.role, m.ts_iso AS iso, s.is_subagent, s.parent_id AS parent, m.content, s.only_copy_since AS onlyCopy,
	                       COALESCE(s.project,'') AS project,
	                       snippet(` + string(tbl) + `,0,'>>>','<<<','…',16) AS snip,
	                       bm25(` + string(tbl) + `) AS bm25_score
	                FROM ` + string(tbl) + ` JOIN messages m ON m.id=` + string(tbl) + `.rowid
	                JOIN sessions s ON s.id=m.session_id
	                WHERE ` + strings.Join(where, " AND ") + " " + orderClause(s) + ` LIMIT ?` + offsetClause + `
	            ) m ` + orderClause(s)

	rows, err := con.Query(sqlText, innerArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SearchAnchor
	for rows.Next() {
		var (
			mid       int
			sid       string
			uuid      sql.NullString
			role      sql.NullString
			iso       sql.NullString
			isSub     int
			parent    sql.NullString
			content   sql.NullString
			onlyCopy  sql.NullFloat64
			project   string
			snip      sql.NullString
			bm25Score sql.NullFloat64
			denseRank int
		)
		if err := rows.Scan(&mid, &sid, &uuid, &role, &iso, &isSub, &parent, &content, &onlyCopy, &project, &snip, &bm25Score, &denseRank); err != nil {
			return nil, err
		}
		out = append(out, SearchAnchor{
			ID:            mid,
			SessionID:     sid,
			UUID:          uuid.String,
			Role:          role.String,
			ISO:           iso.String,
			Parent:        parent.String,
			IsSubagent:    isSub != 0,
			Content:       content.String,
			OnlyCopySince: onlyCopy.Float64, // 0 when NULL (present)
			Snippet:       snip.String,
			Project:       project,
			BM25:          bm25Score.Float64,
			Rank:          denseRank,
		})
	}
	return out, rows.Err()
}

// TopicRowsExist reports whether the topic_segment table holds any row — used
// to distinguish "query matched nothing" from "nothing is tagged yet". A
// missing table / read error reads as false. [agentproto.topicRowsExist]
func TopicRowsExist(con *sql.DB) bool {
	var one int
	err := con.QueryRow("SELECT 1 FROM topic_segment LIMIT 1").Scan(&one)
	return err == nil
}
