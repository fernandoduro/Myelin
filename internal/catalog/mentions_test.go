package catalog

import (
	"path/filepath"
	"testing"

	"github.com/fernandoduro/myelin/internal/store"
)

func putRefSkill(t *testing.T, c *Catalog, name, folder, workspace, body string) Ref {
	t.Helper()
	src, err := c.AddSource(Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := c.PutVersion(NewVersion{Key: "skill:" + name, Kind: "skill", Name: name, Tools: []string{"Claude"},
		Files:  []File{{Path: "SKILL.md", Mode: 0o644, Content: []byte(body)}},
		Origin: Origin{SourceID: src, Path: "/w/" + workspace + "/.claude/skills/" + folder + "/SKILL.md", Workspace: workspace}})
	if err != nil {
		t.Fatal(err)
	}
	return ref
}

func mentionCount(t *testing.T, c *Catalog, versionID int64) int {
	t.Helper()
	var n int
	if err := c.db.QueryRow(`SELECT COUNT(*) FROM catalog_mentions WHERE version_id=?`, versionID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPutVersionStoresMentions(t *testing.T) {
	c := open(t)
	ref := putRefSkill(t, c, "a", "a", "", "Run /b-skill then bin/x.sh")
	var text string
	if err := c.db.QueryRow(`SELECT text FROM catalog_mentions WHERE version_id=? AND form='slash'`, ref.VersionID).Scan(&text); err != nil || text != "b-skill" {
		t.Fatalf("slash mention = %q, %v", text, err)
	}
	var at int64
	if err := c.db.QueryRow(`SELECT mentions_at FROM catalog_versions WHERE id=?`, ref.VersionID).Scan(&at); err != nil || at == 0 {
		t.Fatalf("mentions_at = %d, %v", at, err)
	}
}

func TestPutVersionSkipsMemoryMentions(t *testing.T) {
	c := open(t)
	src, err := c.AddSource(Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := c.PutVersion(NewVersion{Key: "memory:m", Kind: "memory", Name: "m", Tools: []string{"Claude"},
		Files: []File{{Path: "m.md", Mode: 0o644, Content: []byte("/some-skill")}}, Origin: Origin{SourceID: src, Path: "/m.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if n := mentionCount(t, c, ref.VersionID); n != 0 {
		t.Fatalf("memory mentions = %d", n)
	}
}

func TestOpenBackfillsMentions(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	c, err := Open(st.DB())
	if err != nil {
		t.Fatal(err)
	}
	ref := putRefSkill(t, c, "a", "a", "", "Run /b-skill")
	if _, err := c.db.Exec(`DELETE FROM catalog_mentions; UPDATE catalog_versions SET mentions_at=0`); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(st.DB()); err != nil {
		t.Fatal(err)
	}
	if n := mentionCount(t, c, ref.VersionID); n == 0 {
		t.Fatal("backfill wrote no mentions")
	}
}
