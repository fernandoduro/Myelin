package scan

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestClaudeUserRulesAreGlobal(t *testing.T) {
	home := t.TempDir()
	claude := filepath.Join(home, ".claude")
	write(t, filepath.Join(claude, "rules", "style.md"), "Use tabs.")
	for name, cfg := range map[string]Config{
		"home is not a workspace": {ClaudeHome: claude},
		"home is a workspace":     {ClaudeHome: claude, Workspaces: []string{home}},
	} {
		items, err := List(cfg)
		if err != nil {
			t.Fatal(err)
		}
		var rules []Item
		for _, item := range items {
			if item.Kind == "rule" && strings.HasPrefix(item.Path, claude) {
				rules = append(rules, item)
			}
		}
		if len(rules) != 1 || rules[0].Name != "style.md" || rules[0].Provider != "Claude" || !rules[0].Global {
			t.Errorf("%s: rules = %+v", name, rules)
		}
	}
}
