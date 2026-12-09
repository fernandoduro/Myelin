package usage

import (
	"testing"
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/model"
)

var (
	workspaces = []api.Workspace{
		{ID: 1, Key: "global", Global: true},
		{ID: 2, Key: "github.com/acme/api", Paths: []string{"/w/api"}},
		{ID: 3, Key: "github.com/acme/site", Paths: []string{"/w/site"}},
	}
	index = catalog.UsageIndex{
		Items: []catalog.IndexItem{
			{ID: 10, Key: "skill:code-review", Kind: "skill", Name: "code-review"},
			{ID: 11, Key: "repo:github.com/acme/api:skills/code-review/SKILL.md", Kind: "skill", Name: "code-review"},
			{ID: 12, Key: "repo:github.com/acme/site:skills/code-review/SKILL.md", Kind: "skill", Name: "code-review"},
			{ID: 13, Key: "plugin:superpowers@market", Kind: "plugin", Name: "superpowers@market"},
			{ID: 14, Key: "rule:RULES.md#git", Kind: "rule", Name: "RULES.md#git"},
			{ID: 15, Key: "repo:github.com/acme/api:CLAUDE.md", Kind: "rule", Name: "CLAUDE.md"},
			{ID: 16, Key: "repo:github.com/acme/api:skills/lint/SKILL.md", Kind: "skill", Name: "lint"},
			{ID: 17, Key: "repo:github.com/acme/site:skills/lint/SKILL.md", Kind: "skill", Name: "lint"},
		},
		Paths: map[string][]int64{"/w/api/CLAUDE.md": {15}, "/home/u/.claude/rules/rules-git.md": {14}},
		Workspaces: map[int64][]string{
			10: {"global"}, 11: {"github.com/acme/api"}, 12: {"github.com/acme/site"},
			16: {"github.com/acme/api"}, 17: {"github.com/acme/site"},
		},
	}
)

func session(id, cwd string, tokens, calls int64, ended time.Time, loads ...model.Load) (model.Session, []model.Load) {
	return model.Session{ID: id, Cwd: cwd, StartedAt: ended.Add(-time.Hour), EndedAt: ended,
		Usage: []model.Usage{{Model: "m", Input: tokens, Calls: calls}}}, loads
}

func compute(since time.Time) api.LoadUsage {
	day := func(d int) time.Time { return time.Date(2026, 11, d, 12, 0, 0, 0, time.UTC) }
	s1, l1 := session("s1", "/w/api/sub", 1000, 3, day(10),
		model.Load{Kind: model.LoadSkill, Name: "code-review", Chars: 40, Uses: 1},
		model.Load{Kind: model.LoadSkill, Name: "superpowers:brainstorming", Chars: 8},
		model.Load{Kind: model.LoadRule, Name: "rule:RULES.md#git", Chars: 100},
		model.Load{Kind: model.LoadRule, Name: "/home/u/.claude/rules/rules-git.md", Chars: 40},
		model.Load{Kind: model.LoadRule, Name: "/w/api/CLAUDE.md", Chars: 20})
	s2, l2 := session("s2", "/tmp", 500, 1, day(20),
		model.Load{Kind: model.LoadSkill, Name: "code-review", Chars: 40},
		model.Load{Kind: model.LoadSkill, Name: "lint", Chars: 10, Uses: 1})
	s3, l3 := session("s3", "/w/site", 200, 0, day(1).AddDate(0, -1, 0),
		model.Load{Kind: model.LoadSkill, Name: "code-review", Chars: 40})
	loads := map[string][]model.Load{"s1": l1, "s2": l2, "s3": l3}
	return Compute([]model.Session{s1, s2, s3}, loads, workspaces, index, since)
}

func items(u api.LoadUsage) map[int64]api.ItemUsage {
	out := map[int64]api.ItemUsage{}
	for _, it := range u.Items {
		out[it.ItemID] = it
	}
	return out
}

func TestComputeMatchesEachLoadToOneItem(t *testing.T) {
	u := compute(time.Time{})
	got := items(u)
	want := map[int64]api.UsageCounts{
		11: {ListedSessions: 1, ContextTokens: 10 * 3, UsedSessions: 1, Uses: 1, UsedTokens: 1000, LastUsed: time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)},
		10: {ListedSessions: 1, ContextTokens: 10},
		12: {ListedSessions: 1, ContextTokens: 10},
		13: {ListedSessions: 1, ContextTokens: 2 * 3},
		14: {ListedSessions: 1, ContextTokens: 35 * 3},
		15: {ListedSessions: 1, ContextTokens: 5 * 3},
	}
	if len(got) != len(want) {
		t.Fatalf("items = %+v; the two repo-only lint skills must not match a session outside both repos", got)
	}
	for id, w := range want {
		if got[id].UsageCounts != w {
			t.Errorf("item %d = %+v, want %+v", id, got[id].UsageCounts, w)
		}
	}
	if bw := got[11].ByWorkspace; len(bw) != 1 || bw[0].WorkspaceID != 2 || bw[0].UsageCounts != want[11] {
		t.Errorf("item 11 by workspace = %+v", bw)
	}
	if bw := got[10].ByWorkspace; len(bw) != 1 || bw[0].WorkspaceID != 1 {
		t.Errorf("a session outside every project counts toward Global: %+v", bw)
	}
	wantWS := []api.WorkspaceUsage{{WorkspaceID: 1, Sessions: 3, Tokens: 1700}, {WorkspaceID: 2, Sessions: 1, Tokens: 1000}, {WorkspaceID: 3, Sessions: 1, Tokens: 200}}
	if len(u.Workspaces) != len(wantWS) {
		t.Fatalf("workspaces = %+v", u.Workspaces)
	}
	for i, w := range wantWS {
		if u.Workspaces[i] != w {
			t.Errorf("workspace %d = %+v, want %+v", i, u.Workspaces[i], w)
		}
	}
}

func TestComputeSkipsSessionsBeforeTheWindow(t *testing.T) {
	u := compute(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if _, ok := items(u)[12]; ok {
		t.Error("the October session still counts")
	}
	for _, w := range u.Workspaces {
		if w.WorkspaceID == 3 || w.WorkspaceID == 1 && w.Sessions != 2 {
			t.Errorf("workspace totals = %+v", u.Workspaces)
		}
	}
}
