package catalog

import (
	"slices"
	"testing"
)

func TestUsageIndexPathsFromOriginsProjectionsAndSoleRuleBlocks(t *testing.T) {
	c := openTest(t)
	a, b, solo := putRule(t, c, "RULES.md#a", "# A\n"), putRule(t, c, "RULES.md#b", "# B\n"), putRule(t, c, "RULES.md#solo", "# Solo\n")
	global, _ := c.GlobalWorkspace()
	block := func(target, key string, active bool) RuleBlock {
		return RuleBlock{Tools: []string{"Codex"}, Target: target, Key: key, Block: "<!-- myelin:item " + key + " -->\nx\n<!-- /myelin:item -->\n", Created: "eol", Active: active}
	}
	save := func(ref Ref, ch PlacementChange) {
		t.Helper()
		ch.Placement = Placement{ItemID: ref.ItemID, WorkspaceID: global, State: "active", VersionID: ref.VersionID}
		if _, err := c.SavePlacement(ch); err != nil {
			t.Fatal(err)
		}
	}
	save(a, PlacementChange{Blocks: []RuleBlock{block("/shared/AGENTS.md", "rule:RULES.md#a", true)},
		Projections: []Projection{{Path: "/home/u/.claude/rules/a.md", Root: "/home/u/.claude/rules", Location: "rules", Type: "file"}}})
	save(b, PlacementChange{Blocks: []RuleBlock{block("/shared/AGENTS.md", "rule:RULES.md#b", true), block("/solo/AGENTS.md", "rule:RULES.md#b", false)}})
	save(solo, PlacementChange{Blocks: []RuleBlock{block("/solo/AGENTS.md", "rule:RULES.md#solo", true), block("/gone/AGENTS.md", "rule:RULES.md#solo", false)}})

	idx, err := c.UsageIndex()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]int64{
		"/fixture/RULES.md":          {a.ItemID, b.ItemID, solo.ItemID},
		"/home/u/.claude/rules/a.md": {a.ItemID},
		"/solo/AGENTS.md":            {solo.ItemID},
	}
	for path, ids := range want {
		got := slices.Clone(idx.Paths[path])
		slices.Sort(got)
		if !slices.Equal(got, ids) {
			t.Errorf("Paths[%s] = %v, want %v", path, got, ids)
		}
	}
	if ids, ok := idx.Paths["/shared/AGENTS.md"]; ok {
		t.Errorf("a target holding two blocks cannot name one item: %v", ids)
	}
	if ids, ok := idx.Paths["/gone/AGENTS.md"]; ok {
		t.Errorf("an inactive block placed nothing: %v", ids)
	}
	if len(idx.Items) != 3 {
		t.Errorf("Items = %+v", idx.Items)
	}
}
