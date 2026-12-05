package store_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/store"
	"github.com/MoonCaves/rawclaw/internal/store/storetest"
)

// Lifted from perber/leafwiki internal/core/shared/sqliteutil/sqlite_test.go L1112-L1161.
// rawclaw: seed a marker using an ordinary name, then rename the closed database
// so the fixture does not depend on the URI construction being tested.
func TestConnectROLiteralPath(t *testing.T) {
	names := []string{"ordinary.db", "with space.db", "hash#name.db", "pct%41name.db", "pct%name.db"}
	if runtime.GOOS != "windows" {
		names = append(names, "q?mark.db")
	}
	t.Chdir(t.TempDir())
	for _, name := range names {
		rw, original := storetest.NewDB(t)
		storetest.InsertSession(t, rw, storetest.Session{ID: name})
		if err := rw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(original, name); err != nil {
			t.Fatal(err)
		}
		t.Run(name, func(t *testing.T) {
			ro, err := store.ConnectRO(name)
			if err != nil {
				t.Fatal(err)
			}
			defer ro.Close()
			var id string
			if err := ro.QueryRow("SELECT id FROM sessions").Scan(&id); err != nil {
				t.Fatal(err)
			}
			if id != name {
				t.Fatalf("read session %q, want %q", id, name)
			}
		})
	}
}
