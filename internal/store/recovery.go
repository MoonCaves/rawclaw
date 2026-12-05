// URI construction and the empty-file journal check are adapted from Leafwiki.
// Copyright (c) 2025 perber. MIT license, reproduced in LICENSE.
package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"modernc.org/sqlite"
)

// A clean read-only WAL connection can leave an empty WAL and a rebuildable
// shared-memory index. Only the WAL and rollback journal carry database pages.
func checkOrphanJournals(path string) error {
	for _, journal := range []string{path + "-wal", path + "-journal"} {
		info, err := os.Stat(journal)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() && info.Size() > 0 {
			return fmt.Errorf("cannot create database with nonempty recovery file %s", journal)
		}
	}
	return nil
}

// CheckRecoveryFiles reads an existing main database using SQLite without
// touching its journals. A new database must not overwrite recovery pages.
func CheckRecoveryFiles(path string) error {
	info, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if info == nil || info.Size() == 0 {
		return checkOrphanJournals(path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", sqliteFileURI(abs, "mode=ro&immutable=1"))
	if err != nil {
		return err
	}
	defer db.Close()
	var pages int64
	return db.QueryRow("PRAGMA page_count").Scan(&pages)
}

// Lifted from perber/leafwiki internal/core/shared/sqliteutil/sqlite.go L194-L216
// @e5c7ffae0257e31c0d26f860884036735b08c911. The empty authority preserves UNC paths.
// rawclaw: the caller supplies the absolute filename and its existing SQLite options.
func sqliteFileURI(abs, query string) string {
	if rest, ok := strings.CutPrefix(abs, `\\?\UNC\`); ok {
		abs = `\\` + rest
	} else {
		abs = strings.TrimPrefix(abs, `\\?\`)
	}
	name := filepath.ToSlash(abs)
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	u := url.URL{Scheme: "file", Path: name, RawQuery: query}
	return u.String()
}

// recoveryConnector follows database/sql's dsnConnector. The preflight runs
// when the pool actually opens a connection, including after a reconnect.
type recoveryConnector struct {
	path string
	dsn  string
}

func (c recoveryConnector) Driver() driver.Driver { return &sqlite.Driver{} }

func (c recoveryConnector) Connect(context.Context) (driver.Conn, error) {
	if err := CheckRecoveryFiles(c.path); err != nil {
		return nil, err
	}
	return c.Driver().Open(c.dsn)
}
