package catalog

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/refs"
)

var (
	ErrBadVerdict = errors.New("verdict must be drop, add or empty")
	pluginSkillRe = regexp.MustCompile(`^skills/([^/]+)/SKILL\.md$`)
	pluginAgentRe = regexp.MustCompile(`^agents/([^/]+)\.md$`)
	skillPathRe   = regexp.MustCompile(`(?:^|/)skills/([^/]+)/`)
)

type refItem struct {
	ID                         int64
	Key, Name, Kind, Workspace string
	Tools                      []string
	keys                       map[string]bool
}

type refIndex struct {
	items map[int64]*refItem
	byKey map[string][]int64
}

type mentionRow struct {
	Form, Text string
	Agent      bool
	File       string
	Line       int
}

func (idx refIndex) add(key string, id int64) {
	key = strings.ToLower(key)
	if key == "" || idx.items[id].keys[key] {
		return
	}
	idx.items[id].keys[key] = true
	idx.byKey[key] = append(idx.byKey[key], id)
}

func (c *Catalog) refIndex() (refIndex, error) {
	idx := refIndex{items: map[int64]*refItem{}, byKey: map[string][]int64{}}
	type itemRow struct {
		id                                        int64
		key, name, kind, tools, origin, workspace string
	}
	rows, err := c.db.Query(`SELECT i.id, i.key, i.name, i.kind, i.tools, COALESCE(o.path,''), COALESCE(o.workspace,'')
		FROM catalog_items i LEFT JOIN catalog_origins o ON o.version_id=(SELECT MAX(id) FROM catalog_versions WHERE item_id=i.id)
		ORDER BY i.id`)
	if err != nil {
		return idx, err
	}
	var items []itemRow
	for rows.Next() {
		var r itemRow
		if err := rows.Scan(&r.id, &r.key, &r.name, &r.kind, &r.tools, &r.origin, &r.workspace); err != nil {
			rows.Close()
			return idx, err
		}
		items = append(items, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return idx, err
	}
	for _, r := range items {
		if idx.items[r.id] == nil {
			tools, err := decodeTools(r.tools)
			if err != nil {
				return idx, err
			}
			idx.items[r.id] = &refItem{ID: r.id, Key: r.key, Name: r.name, Kind: r.kind, Workspace: r.workspace, Tools: tools, keys: map[string]bool{}}
			idx.add(r.name, r.id)
		}
		if p := filepath.ToSlash(r.origin); r.kind == "skill" && path.Base(p) == "SKILL.md" {
			idx.add(path.Base(path.Dir(p)), r.id)
		}
	}
	type fileRow struct {
		id         int64
		name, file string
	}
	frows, err := c.db.Query(`SELECT i.id, i.name, f.path FROM catalog_items i
		JOIN catalog_version_files f ON f.version_id=(SELECT MAX(id) FROM catalog_versions WHERE item_id=i.id)
		WHERE i.kind='plugin' ORDER BY i.id, f.path`)
	if err != nil {
		return idx, err
	}
	var files []fileRow
	for frows.Next() {
		var r fileRow
		if err := frows.Scan(&r.id, &r.name, &r.file); err != nil {
			frows.Close()
			return idx, err
		}
		files = append(files, r)
	}
	frows.Close()
	if err := frows.Err(); err != nil {
		return idx, err
	}
	for _, r := range files {
		short, _, _ := strings.Cut(r.name, "@")
		idx.add(short, r.id)
		for _, re := range []*regexp.Regexp{pluginSkillRe, pluginAgentRe} {
			if m := re.FindStringSubmatch(r.file); m != nil {
				idx.add(m[1], r.id)
				idx.add(short+":"+m[1], r.id)
			}
		}
	}
	return idx, nil
}

func (idx refIndex) resolve(m mentionRow, from *refItem) (int64, bool) {
	key := m.Text
	if m.Form == refs.FormPath {
		sm := skillPathRe.FindStringSubmatch(m.Text)
		if sm == nil {
			return 0, false
		}
		key = sm[1]
	}
	key = strings.ToLower(key)
	if from.keys[key] {
		return 0, false
	}
	var best *refItem
	for _, id := range idx.byKey[key] {
		cand := idx.items[id]
		if best == nil || (cand.Workspace == from.Workspace && best.Workspace != from.Workspace) {
			best = cand
		}
	}
	if best == nil {
		return 0, false
	}
	return best.ID, true
}

func edgeOf(it *refItem) api.RefEdge {
	return api.RefEdge{ItemID: it.ID, Key: it.Key, Name: it.Name, Kind: it.Kind, Tools: it.Tools, Forms: []string{}}
}

func (idx refIndex) edges(from *refItem, ms []mentionRow) (map[int64]*api.RefEdge, []api.ExternalRef) {
	uses := map[int64]*api.RefEdge{}
	external := []api.ExternalRef{}
	for _, m := range ms {
		evidence := m.File + ":" + strconv.Itoa(m.Line)
		if id, ok := idx.resolve(m, from); ok {
			e := uses[id]
			if e == nil {
				edge := edgeOf(idx.items[id])
				edge.Evidence = evidence
				e = &edge
				uses[id] = e
			}
			if !slices.Contains(e.Forms, m.Form) {
				e.Forms = append(e.Forms, m.Form)
			}
			continue
		}
		switch {
		case m.Form == refs.FormPath:
			external = append(external, api.ExternalRef{Text: m.Text, Kind: "path", Evidence: evidence})
		case m.Form == refs.FormNamed && m.Agent:
			external = append(external, api.ExternalRef{Text: m.Text, Kind: "agent", Evidence: evidence})
		}
	}
	return uses, external
}

func (c *Catalog) latestMentions() (map[int64][]mentionRow, error) {
	rows, err := c.db.Query(`SELECT v.item_id, m.form, m.text, m.agent, m.file, m.line FROM catalog_mentions m
		JOIN catalog_versions v ON v.id=m.version_id
		WHERE v.id=(SELECT MAX(id) FROM catalog_versions WHERE item_id=v.item_id)
		ORDER BY v.item_id, m.form, m.text`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]mentionRow{}
	for rows.Next() {
		var id int64
		var m mentionRow
		if err := rows.Scan(&id, &m.Form, &m.Text, &m.Agent, &m.File, &m.Line); err != nil {
			return nil, err
		}
		out[id] = append(out[id], m)
	}
	return out, rows.Err()
}

func (c *Catalog) refOverrides() (map[int64]map[string]string, error) {
	rows, err := c.db.Query(`SELECT item_id, target_key, verdict FROM catalog_ref_overrides`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]map[string]string{}
	for rows.Next() {
		var id int64
		var key, verdict string
		if err := rows.Scan(&id, &key, &verdict); err != nil {
			return nil, err
		}
		if out[id] == nil {
			out[id] = map[string]string{}
		}
		out[id][key] = verdict
	}
	return out, rows.Err()
}

func (c *Catalog) Refs(itemID, workspaceID int64) (api.ItemRefs, error) {
	out := api.ItemRefs{Uses: []api.RefEdge{}, UsedBy: []api.RefEdge{}, Dropped: []api.RefEdge{}, External: []api.ExternalRef{}}
	idx, err := c.refIndex()
	if err != nil {
		return out, err
	}
	self := idx.items[itemID]
	if self == nil {
		return out, ErrNotFound
	}
	mentions, err := c.latestMentions()
	if err != nil {
		return out, err
	}
	overrides, err := c.refOverrides()
	if err != nil {
		return out, err
	}
	byKey := map[string]*refItem{}
	for _, it := range idx.items {
		byKey[it.Key] = it
	}
	uses, external := idx.edges(self, mentions[itemID])
	for key, verdict := range overrides[itemID] {
		target := byKey[key]
		if target == nil {
			continue
		}
		switch verdict {
		case "drop":
			if e := uses[target.ID]; e != nil {
				out.Dropped = append(out.Dropped, *e)
				delete(uses, target.ID)
			}
		case "add":
			if uses[target.ID] == nil {
				e := edgeOf(target)
				e.Forms, e.Manual = []string{"manual"}, true
				uses[target.ID] = &e
			}
		}
	}
	for _, e := range uses {
		out.Uses = append(out.Uses, *e)
	}
	for src, ms := range mentions {
		if src == itemID || overrides[src][self.Key] == "drop" {
			continue
		}
		es, _ := idx.edges(idx.items[src], ms)
		if e, ok := es[itemID]; ok {
			back := edgeOf(idx.items[src])
			back.Forms, back.Evidence = e.Forms, e.Evidence
			out.UsedBy = append(out.UsedBy, back)
		}
	}
	for src, keys := range overrides {
		if keys[self.Key] == "add" && idx.items[src] != nil && !slices.ContainsFunc(out.UsedBy, func(e api.RefEdge) bool { return e.ItemID == src }) {
			back := edgeOf(idx.items[src])
			back.Forms, back.Manual = []string{"manual"}, true
			out.UsedBy = append(out.UsedBy, back)
		}
	}
	if workspaceID > 0 {
		if err := c.markPlaced(out.Uses, workspaceID); err != nil {
			return out, err
		}
		if err := c.markPresent(external, workspaceID); err != nil {
			return out, err
		}
	}
	out.External = append(out.External, external...)
	for _, list := range [][]api.RefEdge{out.Uses, out.UsedBy, out.Dropped} {
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	}
	return out, nil
}

func (c *Catalog) markPlaced(edges []api.RefEdge, workspaceID int64) error {
	for i := range edges {
		var n int
		if err := c.db.QueryRow(`SELECT COUNT(*) FROM catalog_placements WHERE item_id=? AND workspace_id=? AND state='active'`, edges[i].ItemID, workspaceID).Scan(&n); err != nil {
			return err
		}
		edges[i].Placed = n > 0
	}
	return nil
}

func (c *Catalog) markPresent(external []api.ExternalRef, workspaceID int64) error {
	info, err := c.WorkspaceInfo(workspaceID)
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	root := home
	if !info.Global {
		if len(info.Paths) == 0 {
			return nil
		}
		root = info.Paths[0]
	}
	for i := range external {
		ok := present(external[i], root, home)
		external[i].Present = &ok
	}
	return nil
}

func present(e api.ExternalRef, root, home string) bool {
	var candidates []string
	switch rest, tilde := strings.CutPrefix(e.Text, "~/"); {
	case e.Kind == "agent":
		for _, dir := range []string{root, home} {
			candidates = append(candidates, filepath.Join(dir, ".claude", "agents", e.Text+".md"))
		}
	case tilde:
		candidates = []string{filepath.Join(home, filepath.FromSlash(rest))}
	default:
		candidates = []string{filepath.Join(root, filepath.FromSlash(e.Text))}
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func (c *Catalog) SetRefOverride(itemID int64, targetKey, verdict string) error {
	if _, err := c.ItemInfo(itemID); err != nil {
		return err
	}
	if _, err := c.ItemIDByKey(targetKey); err != nil {
		return err
	}
	switch verdict {
	case "":
		_, err := c.db.Exec(`DELETE FROM catalog_ref_overrides WHERE item_id=? AND target_key=?`, itemID, targetKey)
		return err
	case "drop", "add":
		_, err := c.db.Exec(`INSERT INTO catalog_ref_overrides(item_id, target_key, verdict, set_at) VALUES(?,?,?,?)
			ON CONFLICT(item_id, target_key) DO UPDATE SET verdict=excluded.verdict, set_at=excluded.set_at`, itemID, targetKey, verdict, time.Now().Unix())
		return err
	}
	return ErrBadVerdict
}
