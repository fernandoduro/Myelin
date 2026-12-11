package catalog

import "testing"

func TestStatusCountsPlacedBlocksApartFromUnmanaged(t *testing.T) {
	c := open(t)
	scan, err := c.AddSource(Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := c.PutVersion(NewVersion{Key: "rule:r", Kind: "rule", Name: "r", Files: []File{{Path: "r.md", Content: []byte("r")}}, Origin: Origin{SourceID: scan, Path: "/src/r.md"}})
	if err != nil {
		t.Fatal(err)
	}
	global, err := c.GlobalWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	block := RuleBlock{Tools: []string{"Claude"}, Target: "/rules/r.md", Key: "rule:r", Block: "<!-- myelin:item rule:r -->\nr\n<!-- /myelin:item -->\n", Active: true}
	if _, err := c.SavePlacement(PlacementChange{Placement: Placement{ItemID: ref.ItemID, WorkspaceID: global, State: "active", VersionID: ref.VersionID}, Blocks: []RuleBlock{block}}); err != nil {
		t.Fatal(err)
	}
	if err := c.ReplaceFindings(scan, []Finding{
		{Path: "/src/r.md", Name: "r.md", ItemID: ref.ItemID, VersionID: ref.VersionID},
		{Path: "/rules/r.md", Part: "rule:r", Name: "r.md", ItemID: ref.ItemID, VersionID: ref.VersionID},
	}); err != nil {
		t.Fatal(err)
	}
	status, err := c.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.States["placed"] != 1 || status.States["unmanaged"] != 1 || status.Unaccounted != 0 {
		t.Fatalf("states=%+v unaccounted=%d", status.States, status.Unaccounted)
	}
}

func TestStatusCountsOnlyLocalScanFindings(t *testing.T) {
	c := open(t)
	scan, err := c.AddSource(Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := c.AddSource(Source{Kind: "import", Label: "teammate@teammate-laptop"})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := c.PutVersion(NewVersion{Key: "skill:a", Kind: "skill", Name: "a", Files: []File{{Path: "SKILL.md", Content: []byte("a")}}, Origin: Origin{SourceID: scan, Path: "/a"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ReplaceFindings(scan, []Finding{{Path: "/a", Name: "a", ItemID: ref.ItemID, VersionID: ref.VersionID}, {Path: "/b", Name: "b", Reason: "hook config file"}, {Path: "/c", Name: "c", Builtin: "Codex"}}); err != nil {
		t.Fatal(err)
	}
	if err := c.ReplaceFindings(other, []Finding{{Path: "~/x", Name: "x", Reason: "no content in the inventory"}}); err != nil {
		t.Fatal(err)
	}
	status, err := c.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.States["unmanaged"] != 1 || status.States["builtin"] != 1 || status.States["not_ingested"] != 1 || status.Reasons["hook config file"] != 1 || status.Unaccounted != 0 || len(status.Sources) != 2 {
		t.Fatalf("status=%+v", status)
	}
}
