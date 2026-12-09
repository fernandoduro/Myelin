package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/model"
	"github.com/fernandoduro/myelin/internal/store"
)

func TestCatalogUsageListsLeastUsedFirst(t *testing.T) {
	data := t.TempDir()
	st, err := store.Open(filepath.Join(data, "myelin.db"))
	if err != nil {
		t.Fatal(err)
	}
	c, _ := catalog.Open(st.DB())
	src, _ := c.AddSource(catalog.Source{Kind: "scan", Label: "this machine"})
	for _, name := range []string{"used", "idle"} {
		if _, err := c.PutVersion(catalog.NewVersion{Key: "skill:" + name, Kind: "skill", Name: name,
			Files: []catalog.File{{Path: "SKILL.md", Mode: 0o644, Content: []byte(name)}}, Origin: catalog.Origin{SourceID: src, Path: "/s/" + name}}); err != nil {
			t.Fatal(err)
		}
	}
	app := t.TempDir()
	if _, err := c.PutWorkspace(catalog.Workspace{Path: app, Name: "app"}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	session := model.Session{ID: "claude:a", Provider: "claude", SourcePath: "/f", StartedAt: now.AddDate(0, 0, -1), EndedAt: now.AddDate(0, 0, -1),
		Usage: []model.Usage{{Model: "m", Input: 10, Calls: 1}},
		Loads: []model.Load{{Kind: model.LoadSkill, Name: "used", Chars: 40, Uses: 1}, {Kind: model.LoadSkill, Name: "idle", Chars: 400}}}
	inApp := session
	inApp.ID, inApp.Cwd, inApp.Loads = "claude:b", app, []model.Load{{Kind: model.LoadSkill, Name: "idle", Chars: 400}}
	if err := st.ReplaceFile(store.FileRow{Path: "/f", Provider: "claude", ParserVersion: 2}, []model.Session{session, inApp}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	var out bytes.Buffer
	env := catalogEnv{DataDir: data, Out: &out, Now: func() time.Time { return now }}
	if err := runCatalog([]string{"usage", "--workspace", "global"}, env); err != nil {
		t.Fatal(err)
	}
	idle, used := strings.Index(out.String(), "skill:idle"), strings.Index(out.String(), "skill:used")
	if idle < 0 || used < idle || !strings.Contains(out.String(), "     2                  200     0  -           skill:idle") {
		t.Fatalf("Global must show item totals, like its session total:\n%s", out.String())
	}
	out.Reset()
	if err := runCatalog([]string{"usage", "--workspace", app}, env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "     1                  100     0  -           skill:idle") || strings.Contains(out.String(), "skill:used") {
		t.Fatalf("a project shows only its own sessions:\n%s", out.String())
	}
	out.Reset()
	if err := runCatalog([]string{"usage", "--workspace", "global", "--effort", "xhigh"}, env); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "skill:idle") {
		t.Fatalf("no request ran at xhigh, so nothing was carried:\n%s", out.String())
	}
	out.Reset()
	if err := runCatalog([]string{"usage", "--workspace", "global", "--model", "m", "--effort", "unknown"}, env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "     2                  200     0  -           skill:idle") {
		t.Fatalf("m at unknown effort is every request:\n%s", out.String())
	}
	for _, args := range [][]string{{"usage", "--days", "-1"}, {"usage", "--workspace", "/nowhere"}} {
		if err := runCatalog(args, env); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}
