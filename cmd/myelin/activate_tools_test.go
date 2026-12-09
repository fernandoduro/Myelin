package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fernandoduro/myelin/agent-inventory/scan"
	"github.com/fernandoduro/myelin/internal/locations"
)

type toolsFixture struct {
	homes locations.Homes
	run   func(args ...string) string
	try   func(args ...string) (string, error)
}

func newToolsFixture(t *testing.T) toolsFixture {
	t.Helper()
	home := t.TempDir()
	homes := locations.Homes{Claude: filepath.Join(home, ".claude"), Codex: filepath.Join(home, ".codex"), Cursor: filepath.Join(home, ".cursor"), Agents: filepath.Join(home, ".agents")}
	for _, h := range []string{homes.Codex, homes.Agents} {
		os.MkdirAll(h, 0o755)
	}
	skill := filepath.Join(homes.Claude, "skills", "an-issue", "SKILL.md")
	os.MkdirAll(filepath.Dir(skill), 0o755)
	os.WriteFile(skill, []byte("---\ndescription: files issues\n---\n# an-issue\n"), 0o644)
	data := filepath.Join(t.TempDir(), "data")
	table := filepath.Join(t.TempDir(), "locations.json")
	os.WriteFile(table, []byte(`{"Locations":[`+
		`{"ID":"claude","Kind":"skill","Scope":"global","Dir":"{claude}/skills","Tools":["Claude"],"Confirmed":true},`+
		`{"ID":"codex","Kind":"skill","Scope":"global","Dir":"{codex}/skills","Tools":["Codex"],"Confirmed":true},`+
		`{"ID":"hermes","Kind":"skill","Scope":"global","Dir":"{agents}/hermes-skills","Tools":["Hermes"],"Confirmed":true}]}`), 0o644)
	var out bytes.Buffer
	cat := catalogEnv{Home: home, DataDir: data, Host: "h", CodexHome: homes.Codex, Out: &out,
		Scan: scan.Config{ClaudeHome: homes.Claude, CodexHome: homes.Codex, CursorHome: homes.Cursor, SharedHome: homes.Agents}}
	if err := runCatalog([]string{"scan", "--no-sessions", "--no-set-repos"}, cat); err != nil {
		t.Fatal(err)
	}
	env := envEnv{Home: home, DataDir: data, Host: "h", Homes: homes, Out: &out}
	try := func(args ...string) (string, error) {
		out.Reset()
		err := runEnv(append(args, "--locations", table), env)
		return out.String(), err
	}
	run := func(args ...string) string {
		t.Helper()
		got, err := try(args...)
		if err != nil {
			t.Fatalf("env %v: %v\n%s", args, err, got)
		}
		return got
	}
	if got := run("take-over", "global", "--apply"); !strings.Contains(got, "APPLIED") {
		t.Fatalf("take-over:\n%s", got)
	}
	setup := run("activate", "skill:an-issue", "global", "--tools", "Claude,Hermes", "--apply")
	for _, dir := range []string{homes.Claude + "/skills", homes.Agents + "/hermes-skills"} {
		if _, err := os.Stat(filepath.Join(dir, "an-issue", "SKILL.md")); err != nil {
			t.Fatalf("setup: %v\n%s", err, setup)
		}
	}
	return toolsFixture{homes: homes, run: run, try: try}
}

func TestActivateToolsAddsToExistingPlacement(t *testing.T) {
	f := newToolsFixture(t)
	dry := f.run("activate", "skill:an-issue", "global", "--tools", "Codex")
	if strings.Contains(dry, "remove") || !strings.Contains(dry, filepath.Join(f.homes.Codex, "skills", "an-issue", "SKILL.md")) {
		t.Fatalf("--tools Codex should only add the Codex copy:\n%s", dry)
	}
	f.run("activate", "skill:an-issue", "global", "--tools", "Codex", "--apply")
	for _, dir := range []string{f.homes.Claude + "/skills", f.homes.Codex + "/skills", f.homes.Agents + "/hermes-skills"} {
		if _, err := os.Stat(filepath.Join(dir, "an-issue", "SKILL.md")); err != nil {
			t.Fatalf("after adding Codex: %v", err)
		}
	}
}

func TestActivateDropToolsNamesEveryRemovedCopy(t *testing.T) {
	f := newToolsFixture(t)
	dry := f.run("activate", "skill:an-issue", "global", "--drop-tools", "Hermes")
	for _, want := range []string{"drops Hermes", filepath.Join(f.homes.Agents, "hermes-skills", "an-issue", "SKILL.md")} {
		if !strings.Contains(dry, want) {
			t.Fatalf("dry run lacks %q:\n%s", want, dry)
		}
	}
	if strings.Contains(dry, "remove  "+filepath.Join(f.homes.Claude, "skills")) {
		t.Fatalf("dropping Hermes touched the Claude copy:\n%s", dry)
	}
	f.run("activate", "skill:an-issue", "global", "--drop-tools", "Hermes", "--apply")
	if _, err := os.Stat(filepath.Join(f.homes.Agents, "hermes-skills", "an-issue")); !os.IsNotExist(err) {
		t.Fatal("--drop-tools kept the Hermes copy")
	}
	if _, err := os.Stat(filepath.Join(f.homes.Claude, "skills", "an-issue", "SKILL.md")); err != nil {
		t.Fatalf("--drop-tools removed the Claude copy: %v", err)
	}
}

func TestActivateToolsRefusesBadDrops(t *testing.T) {
	f := newToolsFixture(t)
	for _, args := range [][]string{{"--drop-tools", "Codex"}, {"--drop-tools", "Claude,Hermes"}} {
		out, err := f.try(append([]string{"activate", "skill:an-issue", "global"}, args...)...)
		if err == nil {
			t.Fatalf("%v should be refused:\n%s", args, out)
		}
	}
}

func TestActivateWithoutToolsKeepsThePlacementTools(t *testing.T) {
	f := newToolsFixture(t)
	if dry := f.run("activate", "skill:an-issue", "global"); strings.Contains(dry, "remove") || strings.Contains(dry, f.homes.Codex) {
		t.Fatalf("plain activate should leave Claude,Hermes as they are:\n%s", dry)
	}
}
