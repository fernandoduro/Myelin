package environment

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/envfs"
)

func TestReadBlockReadsLegacyExcludeBlock(t *testing.T) {
	file := filepath.Join(t.TempDir(), "exclude")
	os.WriteFile(file, []byte("*.log\n# >>> project-appraisal\n/.claude/skills/a/\n# <<< project-appraisal\n"), 0o644)
	lines, err := readBlock(file)
	if err != nil || !slices.Equal(lines, []string{"/.claude/skills/a/"}) {
		t.Fatalf("lines=%q err=%v", lines, err)
	}
}

func TestRerenderOwnedConvertsLegacyBlock(t *testing.T) {
	legacy := "<!-- appraisal:item rule:a.md -->\nold\n<!-- /appraisal:item -->\n"
	body := []byte("intro\n" + legacy)
	doc, err := envfs.ParseBlocks(body)
	if err != nil {
		t.Fatal(err)
	}
	at, _ := doc.Find("rule:a.md")
	block, _ := envfs.RenderBlock("rule:a.md", []byte("new\n"), "\n")
	rows := []catalog.RuleBlock{{Target: "/t", Key: "rule:a.md", Block: legacy, Active: true}}
	out, why, err := rerenderOwned(body, rows, "/t", "rule:a.md", at, block)
	if err != nil || why != "" {
		t.Fatalf("why=%q err=%v", why, err)
	}
	if string(out) != "intro\n"+string(block) || strings.Contains(string(out), "appraisal") || rows[0].Block != string(block) {
		t.Fatalf("out=%q row=%q", out, rows[0].Block)
	}
}
