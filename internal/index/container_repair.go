package index

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MoonCaves/rawclaw/internal/source"
	"github.com/MoonCaves/rawclaw/internal/store"
)

// repairContainerIndex builds a complete replacement for a physically corrupt,
// closed cache. The caller holds the store fence.
func repairContainerIndex(dbp string, cs []source.Container, msgs MessagesFunc, sourceID, origin string) (int, IndexStatus, error) {
	tmp, err := os.MkdirTemp(filepath.Dir(dbp), ".rawclaw-rebuild-*")
	if err != nil {
		return 0, IndexStatusUnknown, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	staged := filepath.Join(tmp, filepath.Base(dbp))
	next, err := store.ConnectRW(staged)
	if err != nil {
		return 0, IndexStatusUnknown, err
	}
	n, err := buildContainerReplacement(next, cs, msgs, sourceID, origin)
	if err != nil {
		return 0, IndexStatusUnknown, errors.Join(err, next.Close())
	}
	if _, err := next.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		return 0, IndexStatusUnknown, errors.Join(err, next.Close())
	}
	if err := next.Close(); err != nil {
		return 0, IndexStatusUnknown, err
	}
	if err := requireNoRepairSidecars(dbp); err != nil {
		return 0, IndexStatusUnknown, err
	}
	if err := os.Rename(staged, dbp); err != nil {
		return 0, IndexStatusUnknown, err
	}
	return n, IndexFresh, nil
}

// The same strict reader populates replacements during schema migration.
// A replacement has no previous rows to fall back to. Validate every selected
// source and message payload, and stop on the first input failure.
func buildContainerReplacement(con *sql.DB, cs []source.Container, msgs MessagesFunc, sourceID, origin string) (int, error) {
	if err := EnsureSchema(con, sourceID); err != nil {
		return 0, err
	}
	if err := readReplacementContainers(cs, msgs, sourceID, origin, func(p reindexContainerParams) error {
		return reindexContainer(con, p)
	}); err != nil {
		return 0, err
	}
	if err := StampIngestWatermark(con); err != nil {
		return 0, err
	}
	var n int
	err := con.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&n)
	return n, err
}

// requireNoRepairSidecars checks that an automatic replacement will not
// separate a damaged database from its WAL or rollback journal.
func requireNoRepairSidecars(path string) error {
	for _, candidate := range []string{path + "-wal", path + "-shm", path + "-journal"} {
		_, err := os.Lstat(candidate)
		switch {
		case errors.Is(err, os.ErrNotExist):
			continue
		case err != nil:
			return err
		default:
			return fmt.Errorf("cannot replace index with SQLite recovery file %s", candidate)
		}
	}
	return nil
}
