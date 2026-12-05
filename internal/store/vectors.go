// Vectors surface (D4): the chunk_vec table's DDL and row-level SQL. The
// semantic package keeps hashing, embedding, cosine KNN, and RRF fusion — store
// owns only the SQL so table/column names live in one package. Vectors are
// keyed by (session_id, content_hash) so msg-id churn on reindex is harmless;
// the table sits under its OWN schema gate and is NEVER in the keyword
// Rebuild() drop list, so a keyword reindex can't nuke vectors.
package store

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

// VecSchemaVersion gates the chunk_vec table separately from the keyword schema.
const VecSchemaVersion = 1

// EnsureVecSchema creates the chunk_vec table (its own gate, separate from the
// keyword schema) and stamps the vec_schema_version meta key. Idempotent.
func EnsureVecSchema(con *sql.DB) error {
	if _, err := con.Exec(`CREATE TABLE IF NOT EXISTS chunk_vec (
        session_id TEXT, content_hash TEXT, msg_id INTEGER, dim INTEGER, vec BLOB,
        PRIMARY KEY (session_id, content_hash))`); err != nil {
		return fmt.Errorf("create chunk_vec: %w", err)
	}
	if _, err := con.Exec(
		"INSERT OR REPLACE INTO meta(key,value) VALUES('vec_schema_version',?)",
		strconv.Itoa(VecSchemaVersion),
	); err != nil {
		return fmt.Errorf("stamp vec_schema_version: %w", err)
	}
	return nil
}

// HasVectors reports whether chunk_vec holds any rows. A missing table or read
// error reads as false. [semantic.HasVectors]
func HasVectors(con *sql.DB) bool {
	var one int
	err := con.QueryRow("SELECT 1 FROM chunk_vec LIMIT 1").Scan(&one)
	return err == nil
}

// VecRow is one stored vector row: the composite key, the live message rowid,
// and the packed little-endian float32 blob. (The dim column is not surfaced —
// no consumer reads it; unpacking infers the dimension from the blob length.)
type VecRow struct {
	SessionID   string
	ContentHash string
	MsgID       int
	Vec         []byte
}

// VecAll loads the indexer’s existing vector keys and message IDs.
func VecAll(con *sql.DB) ([]VecRow, error) {
	return readVecRows(con.Query("SELECT session_id, content_hash, msg_id, vec FROM chunk_vec"))
}

// SearchVectors selects live, addressable messages in scope before the cosine top-k.
func SearchVectors(tx *sql.Tx, f Filter) ([]VecRow, error) {
	sqlText := `SELECT v.session_id, v.content_hash, v.msg_id, v.vec FROM chunk_vec v
		JOIN messages m ON m.session_id=v.session_id AND m.id=v.msg_id
		JOIN sessions s ON s.id=m.session_id`
	where, args := f.appendWhere(nil, nil)
	if len(where) > 0 {
		sqlText += " WHERE " + strings.Join(where, " AND ")
	}
	return readVecRows(tx.Query(sqlText, args...))
}

func readVecRows(rows *sql.Rows, err error) ([]VecRow, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VecRow
	for rows.Next() {
		var r VecRow
		if err := rows.Scan(&r.SessionID, &r.ContentHash, &r.MsgID, &r.Vec); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// VecUpsert inserts or replaces one vector row, keyed by
// (session_id, content_hash). vec is the packed little-endian float32 blob;
// dim is its element count. Callers should persist unit-length vectors for
// new embeddings. Existing unnormalized rows remain valid: KNN normalizes
// each row when calculating cosine similarity. [semantic.VecIndex]
func VecUpsert(con *sql.DB, sid, contentHash string, msgID, dim int, vec []byte) error {
	_, err := con.Exec(
		"INSERT OR REPLACE INTO chunk_vec(session_id,content_hash,msg_id,dim,vec) VALUES(?,?,?,?,?)",
		sid, contentHash, msgID, dim, vec)
	return err
}

// VecPrune deletes the vector row keyed by (session_id, content_hash) — the
// stale-vector prune when the source text no longer exists. [semantic.VecIndex]
func VecPrune(con *sql.DB, sid, contentHash string) error {
	_, err := con.Exec(
		"DELETE FROM chunk_vec WHERE session_id=? AND content_hash=?", sid, contentHash)
	return err
}

// VecRefreshMsgID re-points a stored vector at a churned message rowid without
// re-embedding (id churn on reindex is expected; the content hash is the stable
// key). [semantic.VecIndex]
func VecRefreshMsgID(con *sql.DB, sid, contentHash string, msgID int) error {
	_, err := con.Exec(
		"UPDATE chunk_vec SET msg_id=? WHERE session_id=? AND content_hash=?",
		msgID, sid, contentHash)
	return err
}

// VecKey is the composite primary key (session_id, content_hash) for a vector row.
type VecKey struct {
	SessionID   string
	ContentHash string
}

// VecKeys returns every (session_id, content_hash) key in chunk_vec without
// loading the dense vector blobs. The rows are fully drained before returning.
// [semantic.MeasureCoverage]
func VecKeys(con *sql.DB) ([]VecKey, error) {
	rows, err := con.Query("SELECT session_id, content_hash FROM chunk_vec")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VecKey
	for rows.Next() {
		var k VecKey
		if err := rows.Scan(&k.SessionID, &k.ContentHash); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
