package index

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/model"
	"github.com/MoonCaves/rawclaw/internal/source"
	"github.com/MoonCaves/rawclaw/internal/store"
)

func TestObsoleteContainerSchemaRollsBackOnUnreadablePayload(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	dbp := filepath.Join(dir, "cache.db")
	var sessions []source.Container
	for _, id := range []string{"first", "second"} {
		path := filepath.Join(dir, id)
		if err := os.WriteFile(path, []byte(id), 0600); err != nil {
			t.Fatal(err)
		}
		sessions = append(sessions, source.Container{ID: id, Path: path})
	}
	ok := func(c source.Container) ([]model.Message, error) {
		return []model.Message{{Role: "user", Text: c.ID}}, nil
	}
	if _, _, err := EnsureIndexedContainers(dbp, true, sessions, ok, "hermes", ""); err != nil {
		t.Fatal(err)
	}
	db, err := store.ConnectRW(dbp)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// This cache predates the trigram completion marker. Abort a second
	// fill so the test catches a reset of the already published search index.
	if _, err := db.Exec(`UPDATE meta SET value='0' WHERE key='schema_version';
        DELETE FROM meta WHERE key IN ('trigram_backfill_at','trigram_backfill_done','exact_backfill_done');
        CREATE TRIGGER detect_refill BEFORE INSERT ON meta WHEN NEW.key='trigram_backfill_at'
        BEGIN SELECT RAISE(ABORT,'unexpected second fill'); END;`); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("unavailable payload")
	read := func(c source.Container) ([]model.Message, error) {
		if c.ID == "second" {
			return nil, failed
		}
		return []model.Message{{Role: "user", Text: "uncommitted"}}, nil
	}
	if _, _, err := EnsureIndexedContainers(dbp, true, sessions, read, "hermes", ""); !errors.Is(err, failed) {
		t.Fatalf("got %v, want the source payload error", err)
	}
	var version string
	var count int
	if err := db.QueryRow("SELECT value,(SELECT count(*) FROM sessions) FROM meta WHERE key='schema_version'").Scan(&version, &count); err != nil || version != "0" || count != 2 {
		t.Fatalf("previous schema and both rows must survive: version %q, count %d, error %v", version, count, err)
	}
	var text string
	if err := db.QueryRow("SELECT content FROM messages WHERE session_id='first'").Scan(&text); err != nil || text != "first" {
		t.Fatalf("first write escaped rollback: %q, %v", text, err)
	}
	reads := 0
	retry := func(c source.Container) ([]model.Message, error) {
		reads++
		return ok(c)
	}
	if n, status, err := EnsureIndexedContainers(dbp, false, sessions, retry, "hermes", ""); err != nil || status != IndexFresh || n != 2 {
		t.Fatalf("complete input must migrate both sessions: count %d, status %v, error %v", n, status, err)
	}
	if reads != len(sessions) {
		t.Fatalf("read %d payloads during retry, want %d", reads, len(sessions))
	}
	if err := db.QueryRow("SELECT count(*) FROM messages_fts_trigram WHERE messages_fts_trigram MATCH 'irs'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("substring matches after migration: %d, %v", count, err)
	}
}
