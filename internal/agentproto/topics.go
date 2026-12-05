package agentproto

import (
	"database/sql"
	"fmt"
	"io"
	"slices"
	"sort"

	"github.com/MoonCaves/rawclaw/internal/index"
	"github.com/MoonCaves/rawclaw/internal/paths"
	"github.com/MoonCaves/rawclaw/internal/query"
	"github.com/MoonCaves/rawclaw/internal/retrieve"
	"github.com/MoonCaves/rawclaw/internal/scopes"
	"github.com/MoonCaves/rawclaw/internal/store"
	"github.com/MoonCaves/rawclaw/internal/view"
)

type TopicHit struct {
	Topic   string `json:"topic"`
	Project string `json:"project"`
	ReadRef string `json:"read_ref"`
	Routine bool   `json:"routine,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type TopicsResult struct {
	Query string     `json:"query"`
	Hits  []TopicHit `json:"hits"`
	Note  string     `json:"note,omitempty"`
}

const topicsEmptyNote = "no topics tagged yet — a session is tagged via the rawclaw-topic-tagger subagent"

type TopicsOpts struct {
	Limit         int
	Project       string
	Projects      []string
	ProjectDir    string
	IncludePath   string
	ScopeFallback ScopeFn
	Session       string
}

func Topics(query string, scope []view.Scope, opts TopicsOpts) (TopicsResult, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultSearchLimit
	}

	if opts.Session != "" {
		return topicsFromSession(query, scope, limit, opts)
	}

	if con, _, err := index.OpenConsolidated(); err == nil {
		defer con.Close()
		if res, ok := topicsFromStore(con, query, limit, opts); ok {
			return res, nil
		}
	}
	return topicsByFanOut(query, scope, limit, opts)
}

// Lifted from cli/cli pkg/cmd/issue/list/list.go L48-L95
func topicsFromSession(q string, scope []view.Scope, limit int, opts TopicsOpts) (TopicsResult, error) {
	session8 := normalizeSessionArg(opts.Session)
	dbp, fullSID, proj, locErr := locateSession(scope, opts.ScopeFallback, session8)
	if locErr != nil {
		return TopicsResult{}, locErr
	}

	con, err := store.ConnectRO(dbp)
	if err != nil {
		return TopicsResult{}, fmt.Errorf("open %q: %w", dbp, err)
	}
	defer con.Close()

	segs, err := store.TopicsForSession(con, fullSID)
	if err != nil {
		return TopicsResult{}, fmt.Errorf("topics for %q: %w", opts.Session, err)
	}

	hits := make([]TopicHit, 0, len(segs))
	for _, sg := range segs {
		if sg.Topic == "" {
			continue
		}
		hits = append(hits, TopicHit{
			Topic:   sg.Topic,
			Project: proj,
			ReadRef: fmtRef(fullSID, sg.StartUUID),
			Summary: sg.Summary,
		})
	}
	res := TopicsResult{Query: q, Hits: hits}
	if len(hits) == 0 {
		res.Note = fmt.Sprintf("no topics tagged for session %s", sid8(fullSID))
	}
	return res, nil
}

func topicsFromStore(con *sql.DB, query string, limit int, opts TopicsOpts) (TopicsResult, bool) {
	if !store.TopicRowsExist(con) {
		return TopicsResult{}, false
	}
	projects, directories, narrowed, _, err := resolveStoreProjects(con, opts.Project, opts.Projects, opts.ProjectDir, opts.IncludePath, "")
	if err != nil || (narrowed && len(projects) == 0) {
		return TopicsResult{}, false
	}

	thits, err := store.MatchTopics(con, query, limit, projects, directories...)
	if err != nil {
		return TopicsResult{}, false
	}
	routines, _ := store.RoutineVerdictSet(con)
	hits := []TopicHit{}
	for _, h := range thits {
		uuid := store.MessageUUID(con, h.MsgID)
		if uuid == "" {
			continue
		}
		hits = append(hits, TopicHit{
			Topic:   h.Topic,
			Project: h.Project,
			ReadRef: fmtRef(h.SessionID, uuid),
			Routine: routines[h.SessionID],
		})
	}

	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Routine != hits[j].Routine {
			return !hits[i].Routine && hits[j].Routine
		}
		return false
	})
	if len(hits) == 0 {
		return TopicsResult{}, false
	}
	return TopicsResult{Query: query, Hits: hits}, true
}

func topicsByFanOut(query string, scope []view.Scope, limit int, opts TopicsOpts) (TopicsResult, error) {
	if scope == nil {
		scope = resolveScope(opts.ScopeFallback)
	}
	if opts.IncludePath != "" {
		scope = scopes.FilterByPath(scope, opts.IncludePath, "")
	}

	hits := []TopicHit{}
	anyTopics := false
	for _, sc := range scope {
		if opts.Project != "" && sc.Project != opts.Project {
			continue
		}
		dbp, _, err := scopes.Resolve(sc, false)
		if err != nil {
			continue
		}
		con, openErr := store.ConnectRO(dbp)
		if openErr != nil {
			continue
		}
		if err := store.EnsureTopicSchema(con); err != nil {
			_ = con.Close()
			continue
		}
		if store.TopicRowsExist(con) {
			anyTopics = true
		}
		topicLimit := max(limit*8, 30)
		thits, _ := store.MatchTopics(con, query, topicLimit, nil)

		routines, _ := store.RoutineVerdictSet(con)
		seenTopic := map[string]struct{}{}
		kept := 0
		for _, h := range thits {
			uuid := store.MessageUUID(con, h.MsgID)
			if uuid == "" {
				continue
			}
			root := retrieve.LineageRoot(con, h.SessionID)
			if root == "" {
				root = h.SessionID
			}
			key := root + "\x00" + h.Topic
			if _, dup := seenTopic[key]; dup {
				continue
			}
			seenTopic[key] = struct{}{}
			hits = append(hits, TopicHit{
				Topic:   h.Topic,
				Project: sc.Project,
				ReadRef: fmtRef(h.SessionID, uuid),
				Routine: routines[h.SessionID],
			})
			kept++
			if kept == limit {
				break
			}
		}
		_ = con.Close()
	}

	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Routine != hits[j].Routine {
			return !hits[i].Routine && hits[j].Routine
		}
		return false
	})

	res := TopicsResult{Query: query, Hits: hits}
	if len(hits) == 0 && !anyTopics {
		res.Note = topicsEmptyNote
	}
	return res, nil
}

func resolveStoreProjects(con *sql.DB, project string, projectsFilter []string, projectDir, includePath, excludePath string) (projects, directories []string, narrowed, knownProject bool, err error) {
	if project == "" && len(projectsFilter) == 0 && projectDir == "" && includePath == "" && excludePath == "" {
		return nil, nil, false, false, nil
	}
	scopeRows, err := store.DistinctScopes(con)
	if err != nil {
		return nil, nil, true, false, err
	}

	keep := map[string]bool{}
	for _, sr := range scopeRows {
		keep[sr.Project] = true
	}
	if includePath != "" || excludePath != "" {
		directories = make([]string, 0, len(scopeRows))
		pred := query.PathPredicate(includePath, excludePath)
		matching := map[string]bool{}
		for _, sr := range scopeRows {
			if pred(sr.CWD) {
				matching[sr.Project] = true
				directories = append(directories, sr.CWD)
			}
		}
		for k := range keep {
			if !matching[k] {
				keep[k] = false
			}
		}
	}
	if projectDir != "" {
		targetDir := paths.Realpath(paths.ExpandHome(projectDir))
		match := scopes.ProjectDirPredicate(targetDir)
		dirMatching := map[string]bool{}
		matchingCWDs := map[string]bool{}
		allowedDirectories := make([]string, 0, len(scopeRows))
		for _, sr := range scopeRows {
			if match(sr.CWD) {
				dirMatching[sr.Project] = true
				matchingCWDs[sr.CWD] = true
				allowedDirectories = append(allowedDirectories, sr.CWD)
			}
		}
		knownProject = len(dirMatching) > 0
		if !knownProject {
			lbl := paths.ProjectLabel(targetDir)
			dirMatching[lbl] = true
			if project != "" {
				dirMatching[project] = true
			}
		}
		if directories == nil {
			directories = allowedDirectories
		} else {
			directories = slices.DeleteFunc(directories, func(cwd string) bool { return !matchingCWDs[cwd] })
		}
		for k := range keep {
			if !dirMatching[k] {
				keep[k] = false
			}
		}
	}
	if len(projectsFilter) > 0 {
		projSet := make(map[string]bool, len(projectsFilter))
		for _, p := range projectsFilter {
			projSet[p] = true
		}
		for k := range keep {
			if !projSet[k] {
				keep[k] = false
			}
		}
	} else if project != "" && projectDir == "" {
		for k := range keep {
			if k != project {
				keep[k] = false
			}
		}
	}

	for _, sr := range scopeRows {
		if keep[sr.Project] {
			keep[sr.Project] = false
			projects = append(projects, sr.Project)
		}
	}
	sort.Strings(projects)
	return projects, directories, true, knownProject, nil
}

func TopicsAndRender(w io.Writer, query string, scope []view.Scope, opts TopicsOpts, wantJSON bool) error {
	result, err := Topics(query, scope, opts)
	if err != nil {
		return err
	}
	if wantJSON {
		return emit(w, result)
	}
	renderTopics(w, result)
	return nil
}

func renderTopics(w io.Writer, r TopicsResult) {
	if len(r.Hits) == 0 {
		if r.Note != "" {
			fmt.Fprintf(w, "%s\n", r.Note)
			return
		}
		fmt.Fprintf(w, "No topics matching '%s'. Try a different concept word, or widen scope.\n", r.Query)
		return
	}
	if r.Query == "" {
		fmt.Fprintf(w, "%d topic segment(s):\n\n", len(r.Hits))
	} else {
		fmt.Fprintf(w, "Returned %d topic(s) (query input: '%s'):\n\n", len(r.Hits), r.Query)
	}
	for _, h := range r.Hits {
		routine := ""
		if h.Routine {
			routine = " · routine"
		}
		summary := ""
		if h.Summary != "" {
			summary = fmt.Sprintf(" — %s", h.Summary)
		}
		fmt.Fprintf(w, "  %s  ·  %s%s  ·  read ref=%s%s\n", h.Topic, h.Project, routine, h.ReadRef, summary)
	}
}
