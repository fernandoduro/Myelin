package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fernandoduro/myelin/agent-inventory/scan"
)

func TestCatalogRefs(t *testing.T) {
	home := t.TempDir()
	claude := filepath.Join(home, ".claude")
	for name, body := range map[string]string{"a-skill": "# a\nRun /b-skill then bin/x.sh\n", "b-skill": "# b\n"} {
		skill := filepath.Join(claude, "skills", name, "SKILL.md")
		if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil || os.WriteFile(skill, []byte(body), 0o644) != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	cat := catalogEnv{Home: home, DataDir: filepath.Join(t.TempDir(), "data"), Host: "h", CodexHome: filepath.Join(home, ".codex"), Out: &out,
		Scan: scan.Config{ClaudeHome: claude, CodexHome: filepath.Join(home, ".codex"), CursorHome: filepath.Join(home, ".cursor"), SharedHome: filepath.Join(home, ".agents")}}
	if err := runCatalog([]string{"scan", "--no-sessions", "--no-set-repos"}, cat); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCatalog([]string{"refs", "skill:a-skill"}, cat); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	uses, rest, _ := strings.Cut(got, "used by")
	if !strings.Contains(uses, "b-skill") || !strings.Contains(uses, "SKILL.md:2") || !strings.Contains(rest, "bin/x.sh") {
		t.Fatalf("catalog refs:\n%s", got)
	}
	if err := runCatalog([]string{"refs"}, cat); err == nil {
		t.Fatal("refs without an item must fail")
	}
}
