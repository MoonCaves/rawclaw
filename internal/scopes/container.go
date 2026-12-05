package scopes

import (
	"crypto/sha1"
	"encoding/hex"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MoonCaves/rawclaw/internal/index"
	"github.com/MoonCaves/rawclaw/internal/source"
	"github.com/MoonCaves/rawclaw/internal/store"
	"github.com/MoonCaves/rawclaw/internal/view"
)

// CatalogFailures records unreadable catalog paths observed during one search.
// Lifted from google/pprof internal/report/source.go L963-L989.
type CatalogFailures map[string]error

func (failed CatalogFailures) discover(adapter source.Source) (source.Discovery, error) {
	if detailed, ok := adapter.(source.CatalogDiscoverer); ok {
		containers, problems := detailed.DiscoverCatalog()
		if failed != nil {
			for _, problem := range problems {
				failed[problem.Path] = problem
			}
		}
		return source.Discovery{Containers: containers, Complete: len(problems) == 0}, nil
	}
	containers, err := adapter.Discover()
	return source.Discovery{Containers: containers, Complete: err == nil}, err
}

// containerScopes discovers sessions from a ContainerAdapter, groups them by
// recorded cwd, ingests each group into its own db (namespaced with "<sourceID>-"),
// and returns eager scopes carrying that db + cwd — unioned with orphanContainerScopes
// for retained history after transcript purge. An optional path predicate drops
// nonmatching live CWDs before any per-CWD index is ensured; orphan discovery is
// deliberately unchanged.
func containerScopes(sourceID string, adapter source.Source, labelFn func(string) string, reindex bool, pathPreds ...func(string) bool) []view.Scope {
	return CatalogFailures(nil).containerScopes(sourceID, adapter, labelFn, reindex, pathPreds...)
}

func (failed CatalogFailures) containerScopes(sourceID string, adapter source.Source, labelFn func(string) string, reindex bool, pathPreds ...func(string) bool) []view.Scope {
	var pathPred func(string) bool
	if len(pathPreds) > 0 {
		pathPred = pathPreds[0]
	}
	scan, err := failed.discover(adapter)
	if err != nil {
		slog.Warn("scopes: "+sourceID+" discover failed", "err", err)
	}

	byCWD := map[string][]source.Container{}
	for _, c := range scan.Containers {
		byCWD[c.CWD] = append(byCWD[c.CWD], c)
	}
	cwds := make([]string, 0, len(byCWD))
	for k := range byCWD {
		cwds = append(cwds, k)
	}
	sort.Strings(cwds)

	out := make([]view.Scope, 0, len(cwds))
	liveDBs := make(map[string]struct{}, len(cwds))
	for _, cwd := range cwds {
		dbp := containerDBPath(sourceID, cwd)
		// Lifted from ProphetSe7en/qui-sync internal/core/export.go L181-L197
		// and camunda/camunda-platform-helm scripts/ci-result-cache/cmd/invalidate.go L92-L105.
		// Excluded projects still count as present during orphan reconciliation.
		liveDBs[dbp] = struct{}{}
		if pathPred != nil && !pathPred(cwd) {
			continue
		}
		project := source.Discovery{Containers: byCWD[cwd], Complete: scan.Complete}
		_, istatus, ierr := index.EnsureDiscoveredContainers(dbp, reindex, project, adapter.Messages, sourceID, "")
		if ierr != nil {
			slog.Warn("scopes: "+sourceID+" index failed", "cwd", cwd, "err", ierr)
		}
		out = append(out, view.Scope{
			Project: labelFn(cwd),
			DBP:     dbp,
			CWD:     cwd,
			Source:  sourceID,
			Stale:   istatus == index.IndexStale || ierr != nil,
		})
	}
	out = append(out, cachedContainerScopes(sourceID, liveDBs, scan.Complete)...)
	return out
}

// RefreshCWD refreshes the index db for a given working dir and Source.
func RefreshCWD(sourceID string, adapter source.Source, cwd string) {
	refreshContainerCWD(sourceID, adapter, cwd)
}

// refreshContainerCWD refreshes the index db for a given working dir and Source.
func refreshContainerCWD(sourceID string, adapter source.Source, cwd string) {
	CatalogFailures(nil).RefreshCWD(sourceID, adapter, cwd)
}

// RefreshCWD records catalog failures while refreshing this project.
func (failed CatalogFailures) RefreshCWD(sourceID string, adapter source.Source, cwd string) {
	scan := source.Discovery{Complete: true}
	var err error
	if cd, ok := adapter.(source.CWDDiscoverer); ok {
		scan.Containers, err = cd.DiscoverCWD(cwd)
	} else {
		scan, err = failed.discover(adapter)
	}
	if err != nil || len(scan.Containers) == 0 {
		return
	}
	cleanCWD := filepath.Clean(cwd)
	var matched []source.Container
	for _, c := range scan.Containers {
		if c.CWD == cwd || (cwd != "" && filepath.Clean(c.CWD) == cleanCWD) {
			matched = append(matched, c)
		}
	}
	if len(matched) == 0 {
		return
	}
	dbp := containerDBPath(sourceID, cwd)
	project := source.Discovery{Containers: matched, Complete: scan.Complete}
	if _, _, ierr := index.EnsureDiscoveredContainers(dbp, false, project, adapter.Messages, sourceID, ""); ierr != nil {
		slog.Debug("scopes: "+sourceID+" current-cwd refresh failed", "cwd", cwd, "err", ierr)
	}
}

// orphanContainerScopes discovers index dbs in the cache dir for a given container
// source whose live cwd group has vanished and surfaces each as an eager read-only scope.
func orphanContainerScopes(sourceID string, liveDBs map[string]struct{}) []view.Scope {
	return cachedContainerScopes(sourceID, liveDBs, true)
}

func cachedContainerScopes(sourceID string, liveDBs map[string]struct{}, complete bool) []view.Scope {
	entries, _ := filepath.Glob(filepath.Join(store.CacheDir(), sourceID+"-*.db"))

	var out []view.Scope
	for _, dbp := range entries {
		if _, covered := liveDBs[dbp]; covered {
			continue
		}
		n, err := index.EnsureCachedReconciled(dbp, complete)
		if err != nil {
			slog.Warn("scopes: "+sourceID+" orphan reconcile failed", "db", dbp, "err", err)
			continue
		}
		if n <= 0 {
			continue
		}
		// Attach the directory lookup to the emitted record just as the Claude
		// adapter does with CWD: paths.ProjectCWD(dir) in internal/source/claude/claude.go
		// L62-L66 @293bdeeb8e40941b1f4594fca46077ddcb6e009e (MIT).
		out = append(out, view.Scope{
			Project: containerOrphanLabel(sourceID, filepath.Base(dbp)),
			DBP:     dbp,
			CWD:     retainedProjectCWD(dbp),
			Source:  sourceID,
		})
	}
	return out
}

// retainedProjectCWD reads the recorded directory of a single-project index.
// Adapted from RidgetopAi/backstory internal/store/projects.go L151-L166
// @08ff4b58461cc0987be029991e25734253c04345 (MIT) and RawClaw
// internal/store/stats.go L31-L42 @ee32e412d8c6113253b784de48439b6d87b16582 (MIT).
func retainedProjectCWD(dbp string) string {
	con, err := store.ConnectRO(dbp)
	if err != nil {
		return ""
	}
	defer con.Close()
	var cwd string
	if err := con.QueryRow("SELECT cwd FROM sessions WHERE cwd != '' ORDER BY started_at DESC LIMIT 1").Scan(&cwd); err != nil {
		return ""
	}
	return cwd
}

// containerDBPath returns a cache db path for a container source cwd group.
func containerDBPath(sourceID, cwd string) string {
	key := sourceID + "-" + encodeCWD(cwd) + "-" + cwdHash(cwd)
	return index.DBPath(key)
}

// defaultContainerLabel returns a friendly label for a container cwd group.
func defaultContainerLabel(sourceID, cwd string) string {
	if cwd == "" {
		return sourceID
	}
	return filepath.Base(strings.TrimRight(cwd, "/"))
}

// containerOrphanLabel derives a friendly label from a container db filename.
func containerOrphanLabel(sourceID, dbFileName string) string {
	enc := strings.TrimSuffix(dbFileName, ".db")
	enc = strings.TrimPrefix(enc, sourceID+"-")
	if i := strings.LastIndex(enc, "-"); i >= 0 && isHex8(enc[i+1:]) {
		enc = enc[:i]
	}
	return orphanLabel(enc)
}

// cwdHash is a short, stable, collision-resistant tag of the full cwd.
func cwdHash(cwd string) string {
	sum := sha1.Sum([]byte(cwd))
	return hex.EncodeToString(sum[:])[:8]
}

// encodeCWD flattens a cwd into a slash-free db-name segment.
func encodeCWD(cwd string) string {
	if cwd == "" {
		return "unknown"
	}
	return strings.NewReplacer("/", "-", ".", "-").Replace(cwd)
}

// isHex8 reports whether s is exactly 8 lowercase-hex characters.
func isHex8(s string) bool {
	if len(s) != 8 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
