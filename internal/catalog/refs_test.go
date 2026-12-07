package catalog

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/fernandoduro/myelin/internal/api"
)

func edgeNames(es []api.RefEdge) []string {
	out := []string{}
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

func TestRefsResolveByFolderName(t *testing.T) {
	c := open(t)
	review := putRefSkill(t, c, "monorepo-review-pr", "review-pr", "repo", "# review-pr\nRun /triage-findings and `other-thing`, then bin/monorepo/x.sh. Dispatch the scanner-x agent.")
	triage := putRefSkill(t, c, "monorepo-triage-findings", "triage-findings", "repo", "# triage")
	r, err := c.Refs(review.ItemID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Uses) != 1 || r.Uses[0].ItemID != triage.ItemID || r.Uses[0].Evidence != "SKILL.md:2" {
		t.Fatalf("uses = %+v", r.Uses)
	}
	if len(r.External) != 2 || r.External[0].Kind != "agent" || r.External[0].Text != "scanner-x" || r.External[1].Text != "bin/monorepo/x.sh" || r.External[1].Present != nil {
		t.Fatalf("external = %+v", r.External)
	}
	back, err := c.Refs(triage.ItemID, 0)
	if err != nil || len(back.UsedBy) != 1 || back.UsedBy[0].ItemID != review.ItemID {
		t.Fatalf("used by = %+v, %v", back.UsedBy, err)
	}
}

func TestRefsSelfReferenceMakesNoEdge(t *testing.T) {
	c := open(t)
	a := putRefSkill(t, c, "repo1-review-pr", "review-pr", "repo1", "Use /review-pr carefully")
	putRefSkill(t, c, "repo2-review-pr", "review-pr", "repo2", "x")
	r, err := c.Refs(a.ItemID, 0)
	if err != nil || len(r.Uses) != 0 {
		t.Fatalf("uses = %+v, %v", r.Uses, err)
	}
}

func TestRefsPreferSameWorkspace(t *testing.T) {
	c := open(t)
	putRefSkill(t, c, "other-triage", "triage-findings", "other", "x")
	mine := putRefSkill(t, c, "mine-triage", "triage-findings", "repo", "x")
	a := putRefSkill(t, c, "a", "a", "repo", "/triage-findings")
	r, err := c.Refs(a.ItemID, 0)
	if err != nil || len(r.Uses) != 1 || r.Uses[0].ItemID != mine.ItemID {
		t.Fatalf("uses = %+v, %v", r.Uses, err)
	}
}

func TestRefsPluginAgent(t *testing.T) {
	c := open(t)
	src, err := c.AddSource(Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	plugin, err := c.PutVersion(NewVersion{Key: "plugin:kit@market", Kind: "plugin", Name: "kit@market", Tools: []string{"Claude"},
		Files:  []File{{Path: "agents/scanner-x.md", Mode: 0o644, Content: []byte("x")}, {Path: "skills/helper/SKILL.md", Mode: 0o644, Content: []byte("x")}},
		Origin: Origin{SourceID: src, Path: "/p"}})
	if err != nil {
		t.Fatal(err)
	}
	a := putRefSkill(t, c, "a", "a", "", "Dispatch the scanner-x agent and `kit:helper`")
	r, err := c.Refs(a.ItemID, 0)
	if err != nil || len(r.Uses) != 1 || r.Uses[0].ItemID != plugin.ItemID || len(r.External) != 0 {
		t.Fatalf("refs = %+v, %v", r, err)
	}
}

func TestRefOverrides(t *testing.T) {
	c := open(t)
	a := putRefSkill(t, c, "a", "a", "", "/b-skill")
	putRefSkill(t, c, "b-skill", "b-skill", "", "x")
	cSkill := putRefSkill(t, c, "c-skill", "c-skill", "", "x")
	if err := c.SetRefOverride(a.ItemID, "skill:b-skill", "drop"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetRefOverride(a.ItemID, "skill:c-skill", "add"); err != nil {
		t.Fatal(err)
	}
	r, err := c.Refs(a.ItemID, 0)
	if got := edgeNames(r.Uses); err != nil || len(got) != 1 || got[0] != "c-skill" || !r.Uses[0].Manual || len(r.Dropped) != 1 {
		t.Fatalf("refs = %+v, %v", r, err)
	}
	if back, err := c.Refs(cSkill.ItemID, 0); err != nil || len(back.UsedBy) != 1 || !back.UsedBy[0].Manual {
		t.Fatalf("manual used by = %+v, %v", back.UsedBy, err)
	}
	if err := c.SetRefOverride(a.ItemID, "skill:b-skill", ""); err != nil {
		t.Fatal(err)
	}
	if r, _ = c.Refs(a.ItemID, 0); len(r.Uses) != 2 {
		t.Fatalf("after restore uses = %+v", r.Uses)
	}
	if err := c.SetRefOverride(a.ItemID, "skill:b-skill", "maybe"); !errors.Is(err, ErrBadVerdict) {
		t.Fatalf("bad verdict err = %v", err)
	}
	if err := c.SetRefOverride(a.ItemID, "skill:nope", "add"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown target err = %v", err)
	}
}

func TestRefsPlacedAndPresent(t *testing.T) {
	c := open(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil || os.WriteFile(filepath.Join(root, "bin", "here.sh"), nil, 0o755) != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".claude", "agents"), 0o755); err != nil || os.WriteFile(filepath.Join(home, ".claude", "agents", "scanner-x.md"), nil, 0o644) != nil {
		t.Fatal(err)
	}
	project, err := c.PutWorkspace(Workspace{Path: root, Name: "p"})
	if err != nil {
		t.Fatal(err)
	}
	a := putRefSkill(t, c, "a", "a", "", "/b-skill bin/here.sh bin/gone.sh, the scanner-x agent")
	b := putRefSkill(t, c, "b-skill", "b-skill", "", "x")
	if _, err := c.SavePlacement(PlacementChange{Placement: Placement{ItemID: b.ItemID, WorkspaceID: project, VersionID: b.VersionID, State: "active", Tools: []string{"Claude"}}}); err != nil {
		t.Fatal(err)
	}
	r, err := c.Refs(a.ItemID, project)
	if err != nil || len(r.Uses) != 1 || !r.Uses[0].Placed {
		t.Fatalf("uses = %+v, %v", r.Uses, err)
	}
	present := map[string]bool{}
	for _, e := range r.External {
		if e.Present == nil {
			t.Fatalf("present unset for %s", e.Text)
		}
		present[e.Text] = *e.Present
	}
	if len(present) != 3 || !present["bin/here.sh"] || present["bin/gone.sh"] || !present["scanner-x"] {
		t.Fatalf("present = %v", present)
	}
}

func TestRefsUnknownItem(t *testing.T) {
	if _, err := open(t).Refs(999, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}
