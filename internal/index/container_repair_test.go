package index

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/MoonCaves/rawclaw/internal/model"
	"github.com/MoonCaves/rawclaw/internal/source"
)

// A failed payload read must return before forced repair replaces the previous index.
func TestCorruptIndexRecoveryWaitsForPayloads(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	dbp := filepath.Join(dir, "cache.db")
	damaged := []byte("damaged index fixture")
	if err := os.WriteFile(dbp, damaged, 0600); err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(dir, "source")
	if err := os.WriteFile(sourcePath, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	session := source.Container{ID: "one", Path: sourcePath}
	payloadErr := errors.New("unavailable session payload")
	read := func(source.Container) ([]model.Message, error) { return nil, payloadErr }
	if _, _, err := EnsureIndexedContainers(dbp, true, []source.Container{session}, read, "hermes", ""); !errors.Is(err, payloadErr) {
		t.Fatalf("got %v, want the source payload error", err)
	}
	got, err := os.ReadFile(dbp)
	if err != nil || !bytes.Equal(got, damaged) {
		t.Fatalf("lost the original index after a source payload error: %v", err)
	}
	if _, status, err := EnsureIndexedContainers(dbp, true, nil, nil, "hermes", ""); err != nil || status != IndexFresh {
		t.Fatalf("failed to rebuild after a complete listing: %v, %v", status, err)
	}
}

func TestCorruptIndexRecoveryLeavesExistingSidecars(t *testing.T) {
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		t.Run(suffix, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			target := filepath.Join(dir, "index.db")
			for _, name := range []string{target, target + suffix} {
				if err := os.WriteFile(name, []byte("damaged fixture"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if _, _, err := EnsureIndexedContainers(target, true, nil, nil, "hermes", ""); err == nil {
				t.Fatal("repair replaced an index with an existing SQLite sidecar")
			}
			for _, name := range []string{target, target + suffix} {
				got, err := os.ReadFile(name)
				if err != nil || string(got) != "damaged fixture" {
					t.Fatalf("recovery data changed at %s: %q, %v", name, got, err)
				}
			}
		})
	}
}
