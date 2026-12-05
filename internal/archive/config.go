package archive

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MoonCaves/rawclaw/internal/paths"
	"github.com/MoonCaves/rawclaw/internal/store"
)

// Config is the archive configuration persisted in the state dir by
// `archive init` and read back by Load.
type Config struct {
	Remote string `json:"remote"` // git remote URL of the archive repository
	Name   string `json:"name"`   // this machine's top-level dir name in the repo

	// SSH optionally maps a machine name to the ssh destination `rawclaw live`
	// dials (e.g. "box-a": "user@10.0.0.5"). Unmapped names default to the
	// name itself, so an ~/.ssh/config Host alias needs no entry here.
	SSH map[string]string `json:"ssh,omitempty"`
}

// configPath is <state-dir>/archive-config.json — beside the machine-id file,
// so one dir holds every piece of cross-session archive state.
func configPath() string {
	return filepath.Join(store.CacheDir(), "archive-config.json")
}

// cloneDir is <state-dir>/archive/clone — the managed local clone. It is a
// rebuildable artifact: deleting it only forces a re-clone on the next verb.
func cloneDir() string {
	return filepath.Join(store.CacheDir(), "archive", "clone")
}

// IsCloneBacking reports whether a physical backing file belongs to the managed
// clone, which can survive disabling or removing the archive configuration.
func IsCloneBacking(path string) bool {
	return paths.ContainedRealpath(paths.Realpath(cloneDir()), path) != ""
}

// readConfig loads and validates the persisted config. A missing file surfaces
// as fs.ErrNotExist (Load's "feature off" signal); anything else is an error.
func readConfig() (Config, error) {
	b, err := os.ReadFile(configPath())
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", configPath(), err)
	}
	if cfg.Remote == "" || cfg.Name == "" {
		return Config{}, fmt.Errorf("invalid archive config %s: remote and name are required", configPath())
	}
	return cfg, nil
}

// writeConfig persists cfg atomically: the bytes land in a unique scratch file
// beside the config, then rename swaps it in — same-directory rename is
// atomic, so a process killed at any point leaves either the old config or the
// new one, never a torn file that Load would reject on every later run. The
// unique scratch name keeps two concurrent writers from tearing each other's
// bytes; a scratch stranded by a kill in the window is inert (nothing reads
// it) and is cleaned up opportunistically on failure paths here.
func writeConfig(cfg Config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode archive config: %w", err)
	}
	p := configPath()
	f, err := os.CreateTemp(filepath.Dir(p), "archive-config-*.tmp")
	if err != nil {
		return fmt.Errorf("write %s: %w", p, err)
	}
	tmp := f.Name()
	defer func() { _ = os.Remove(tmp) }() // no-op once the rename has landed
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	// CreateTemp opens 0600; the config is not a secret — match the state
	// dir's conventional 0644.
	if err := os.Chmod(tmp, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, p); err != nil {
		return fmt.Errorf("replace %s: %w", p, err)
	}
	return nil
}
