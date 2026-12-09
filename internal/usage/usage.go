// Package usage ties session tokens to workspaces and to the catalog items sessions carried or used.
package usage

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/model"
	"github.com/fernandoduro/myelin/internal/store"
)

// charsPerToken is the estimate used for an item's size; transcripts carry text, not per-item token counts.
const charsPerToken = 4

// WorkspaceOf returns the project workspace whose path holds cwd most closely.
func WorkspaceOf(cwd string, workspaces []api.Workspace) (api.Workspace, bool) {
	if cwd == "" {
		return api.Workspace{}, false
	}
	cwd = filepath.Clean(cwd)
	var best api.Workspace
	longest := -1
	for _, w := range workspaces {
		if w.Global {
			continue
		}
		for _, p := range w.Paths {
			root := filepath.Clean(p)
			rel, err := filepath.Rel(root, cwd)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			if len(root) > longest || len(root) == longest && w.ID < best.ID {
				best, longest = w, len(root)
			}
		}
	}
	return best, longest >= 0
}

type matcher struct {
	idx     catalog.UsageIndex
	byKey   map[string]int64
	skills  map[string][]int64
	plugins map[string]int64
	inWS    map[int64]map[string]bool
}

func newMatcher(idx catalog.UsageIndex) *matcher {
	m := &matcher{idx: idx, byKey: map[string]int64{}, skills: map[string][]int64{}, plugins: map[string]int64{}, inWS: map[int64]map[string]bool{}}
	for _, it := range idx.Items {
		m.byKey[it.Key] = it.ID
		switch it.Kind {
		case "skill":
			m.skills[it.Name] = append(m.skills[it.Name], it.ID)
		case "plugin":
			name, _, _ := strings.Cut(it.Name, "@")
			if _, dup := m.plugins[name]; !dup {
				m.plugins[name] = it.ID
			}
		}
	}
	for id, keys := range idx.Workspaces {
		m.inWS[id] = map[string]bool{}
		for _, k := range keys {
			m.inWS[id][k] = true
		}
	}
	return m
}

// item returns the catalog item a load stands for in a session of workspace wsKey.
func (m *matcher) item(l model.Load, wsKey string) (int64, bool) {
	switch l.Kind {
	case model.LoadSkill:
		if plugin, _, ok := strings.Cut(l.Name, ":"); ok {
			id, found := m.plugins[plugin]
			return id, found
		}
		return m.pick(m.skills[l.Name], wsKey, "skill:"+l.Name)
	case model.LoadRule:
		if id, ok := m.byKey[l.Name]; ok {
			return id, true
		}
		if filepath.IsAbs(l.Name) {
			return m.pick(m.idx.Paths[filepath.Clean(l.Name)], wsKey, "")
		}
	}
	return 0, false
}

// pick prefers the candidate found in the session's workspace, then the global one; an ambiguous match is dropped.
func (m *matcher) pick(ids []int64, wsKey, globalItemKey string) (int64, bool) {
	for _, id := range ids {
		if m.inWS[id][wsKey] {
			return id, true
		}
	}
	if id, ok := m.byKey[globalItemKey]; ok && slices.Contains(ids, id) {
		return id, true
	}
	if len(ids) == 1 {
		return ids[0], true
	}
	return 0, false
}

type tally struct {
	api.UsageCounts
	byWS map[int64]*api.UsageCounts
}

// Compute totals sessions that ended at or after since (zero: all) per workspace and per catalog item.
// Sessions outside every project count toward Global.
func Compute(sessions []model.Session, loads map[string][]model.Load, workspaces []api.Workspace, idx catalog.UsageIndex, since time.Time) api.LoadUsage {
	var global api.Workspace
	for _, w := range workspaces {
		if w.Global {
			global = w
		}
	}
	m := newMatcher(idx)
	wsTotals := map[int64]*api.WorkspaceUsage{}
	items := map[int64]*tally{}
	for _, s := range sessions {
		at := lastRan(s)
		if !since.IsZero() && at.Before(since) {
			continue
		}
		ws, ok := WorkspaceOf(s.Cwd, workspaces)
		wsKey := ws.Key
		if !ok {
			ws, wsKey = global, global.Key
		}
		tokens := s.TotalTokens()
		for _, id := range uniq(global.ID, ws.ID) {
			t := wsTotals[id]
			if t == nil {
				t = &api.WorkspaceUsage{WorkspaceID: id}
				wsTotals[id] = t
			}
			t.Sessions++
			t.Tokens += tokens
		}
		perItem := map[int64]*model.Load{}
		for _, l := range loads[s.ID] {
			id, ok := m.item(l, wsKey)
			if !ok {
				continue
			}
			if p := perItem[id]; p != nil {
				p.Chars += l.Chars
				p.Uses += l.Uses
			} else {
				l := l
				perItem[id] = &l
			}
		}
		requests := s.Requests()
		for id, l := range perItem {
			t := items[id]
			if t == nil {
				t = &tally{byWS: map[int64]*api.UsageCounts{}}
				items[id] = t
			}
			c := t.byWS[ws.ID]
			if c == nil {
				c = &api.UsageCounts{}
				t.byWS[ws.ID] = c
			}
			for _, c := range []*api.UsageCounts{&t.UsageCounts, c} {
				if l.Chars > 0 {
					c.ListedSessions++
					c.ContextTokens += int64((l.Chars+charsPerToken-1)/charsPerToken) * requests
				}
				if l.Uses > 0 {
					c.UsedSessions++
					c.Uses += l.Uses
					c.UsedTokens += tokens
					if at.After(c.LastUsed) {
						c.LastUsed = at
					}
				}
			}
		}
	}
	out := api.LoadUsage{Since: since, Workspaces: []api.WorkspaceUsage{}, Items: []api.ItemUsage{}}
	for _, w := range workspaces {
		if t := wsTotals[w.ID]; t != nil {
			out.Workspaces = append(out.Workspaces, *t)
		}
	}
	for _, it := range idx.Items {
		t := items[it.ID]
		if t == nil {
			continue
		}
		u := api.ItemUsage{ItemID: it.ID, UsageCounts: t.UsageCounts, ByWorkspace: []api.ItemWorkspaceUsage{}}
		for _, w := range workspaces {
			if c := t.byWS[w.ID]; c != nil {
				u.ByWorkspace = append(u.ByWorkspace, api.ItemWorkspaceUsage{WorkspaceID: w.ID, UsageCounts: *c})
			}
		}
		out.Items = append(out.Items, u)
	}
	return out
}

func lastRan(s model.Session) time.Time {
	if s.EndedAt.Before(s.StartedAt) {
		return s.StartedAt
	}
	return s.EndedAt
}

// Filter narrows usage to requests on one model and/or one effort; an empty field matches everything.
type Filter struct{ Model, Effort string }

func (f Filter) keep(u model.Usage) bool {
	return (f.Model == "" || u.Model == f.Model) && (f.Effort == "" || u.EffortOrUnknown() == f.Effort)
}

// Apply returns copies of the sessions holding only matching usage, dropping sessions with none.
func (f Filter) Apply(sessions []model.Session) []model.Session {
	if f == (Filter{}) {
		return sessions
	}
	var out []model.Session
	for _, s := range sessions {
		var kept []model.Usage
		for _, u := range s.Usage {
			if f.keep(u) {
				kept = append(kept, u)
			}
		}
		if len(kept) > 0 {
			s.Usage = kept
			out = append(out, s)
		}
	}
	return out
}

// Options lists the models and efforts of sessions that ran at or after since, most requests first.
func Options(sessions []model.Session, since time.Time) (models, efforts []string) {
	var usage []model.Usage
	for _, s := range sessions {
		if since.IsZero() || !lastRan(s).Before(since) {
			usage = append(usage, s.Usage...)
		}
	}
	byModel, byEffort := map[string]int64{}, map[string]int64{}
	for _, p := range model.Pairs(usage) {
		byModel[p.Model] += p.Calls
		byEffort[p.Effort] += p.Calls
	}
	return ranked(byModel), ranked(byEffort)
}

func ranked(calls map[string]int64) []string {
	out := make([]string, 0, len(calls))
	for k := range calls {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Or(cmp.Compare(calls[b], calls[a]), strings.Compare(a, b)) })
	return out
}

func uniq(a, b int64) []int64 {
	if a == b {
		return []int64{a}
	}
	return []int64{a, b}
}

// Load reads sessions, their loads and the catalog, then computes usage of the requests f keeps since the given time (zero: all).
func Load(st *store.Store, c *catalog.Catalog, since time.Time, f Filter) (api.LoadUsage, error) {
	sessions, err := st.Sessions()
	if err != nil {
		return api.LoadUsage{}, err
	}
	loads, err := st.Loads()
	if err != nil {
		return api.LoadUsage{}, err
	}
	workspaces, err := c.Workspaces()
	if err != nil {
		return api.LoadUsage{}, err
	}
	idx, err := c.UsageIndex()
	if err != nil {
		return api.LoadUsage{}, err
	}
	out := Compute(f.Apply(sessions), loads, workspaces, idx, since)
	out.Models, out.Efforts = Options(sessions, since)
	return out, nil
}
