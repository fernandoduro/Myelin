package loads

import (
	"testing"

	"github.com/fernandoduro/myelin/internal/model"
)

func load(s model.Session, kind, name string) (model.Load, bool) {
	for _, l := range s.Loads {
		if l.Kind == kind && l.Name == name {
			return l, true
		}
	}
	return model.Load{}, false
}

func TestListingSizesEachEntryToTheNextEntryOrHeading(t *testing.T) {
	text := "- code-review: Review a diff\n- superpowers:brainstorming: Use before creative work\n  and keep going\n- ship-local (ship): Ship it\n\n### How to use skills\nRead the file.\n"
	got := Listing(text)
	want := map[string]int{
		"code-review":               len("- code-review: Review a diff"),
		"superpowers:brainstorming": len("- superpowers:brainstorming: Use before creative work\n  and keep going"),
		"ship-local":                len("- ship-local (ship): Ship it"),
	}
	if len(got) != len(want) {
		t.Fatalf("Listing = %v", got)
	}
	for name, n := range want {
		if got[name] != n {
			t.Errorf("%s = %d, want %d", name, got[name], n)
		}
	}
}

func TestOfferRulesSplitsBlocksSectionsAndRest(t *testing.T) {
	var s model.Session
	blocks := "# Notes\n<!-- myelin:item rule:RULES.md#git -->\nSmall commits.\n<!-- /myelin:item -->\n"
	OfferRules(&s, "/home/u/.codex/AGENTS.md", blocks)
	if l, ok := load(s, model.LoadRule, "rule:RULES.md#git"); !ok || l.Chars != len(blocks)-len("# Notes\n") {
		t.Errorf("block load = %+v %v", l, ok)
	}
	if l, ok := load(s, model.LoadRule, "/home/u/.codex/AGENTS.md"); !ok || l.Chars != len("# Notes\n") {
		t.Errorf("text outside blocks = %+v %v", l, ok)
	}

	s = model.Session{}
	OfferRules(&s, "/home/u/.agents/RULES.md", "# Git\nSmall commits.\n# Testing\nFailing test first.\n")
	if l, ok := load(s, model.LoadRule, "rule:RULES.md#git"); !ok || l.Chars != len("# Git\nSmall commits.\n") {
		t.Errorf("RULES.md section = %+v %v", l, ok)
	}
	if _, ok := load(s, model.LoadRule, "/home/u/.agents/RULES.md"); ok {
		t.Error("a RULES.md with no preamble also counted as a file")
	}

	s = model.Session{}
	OfferRules(&s, "/work/app/CLAUDE.md", "Run make test.\n")
	if l, ok := load(s, model.LoadRule, "/work/app/CLAUDE.md"); !ok || l.Chars != 15 {
		t.Errorf("plain file = %+v %v", l, ok)
	}
}

func TestSkillReadsFindsSkillFolders(t *testing.T) {
	got := SkillReads(`exec_command({cmd:"cat /home/u/.agents/skills/handoff-tiers/SKILL.md && cat skills/../SKILL.md"})`)
	if len(got) != 1 || got[0] != "handoff-tiers" {
		t.Fatalf("SkillReads = %v", got)
	}
}

func TestSkillReadsCountsOnlyReadCommands(t *testing.T) {
	got := SkillReads(`{"cmd":"ls /a/skills/listed/SKILL.md; rg -n foo /a/skills/searched/SKILL.md; cat > /a/skills/written/SKILL.md; sed -n '1,80p' /a/skills/paged/SKILL.md"}`)
	if len(got) != 1 || got[0] != "paged" {
		t.Fatalf("SkillReads = %v", got)
	}
}

func TestListingFoldersMapsSkillFolderToListedName(t *testing.T) {
	got := ListingFolders("- plugin-management:plugin-management: Manage plugins (file: r2/cache/pm/skills/plugin-management/SKILL.md)\n- api-design: Design endpoints (file: r0/api-design/SKILL.md)\n- bare: No file\n")
	if got["plugin-management"] != "plugin-management:plugin-management" || got["api-design"] != "api-design" || len(got) != 2 {
		t.Fatalf("ListingFolders = %v", got)
	}
}
