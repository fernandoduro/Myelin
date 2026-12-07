package web

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/backup"
	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/environment"
	"github.com/fernandoduro/myelin/internal/locations"
	"github.com/fernandoduro/myelin/internal/store"
)

func TestCatalogRoutes(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	c, err := catalog.Open(st.DB())
	if err != nil {
		t.Fatal(err)
	}
	skillFile := filepath.Join(t.TempDir(), "a", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(skillFile), 0o755); err != nil || os.WriteFile(skillFile, []byte("# A\n"), 0o644) != nil {
		t.Fatal(err)
	}
	src, err := c.AddSource(catalog.Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	global, err := c.PutWorkspace(catalog.Workspace{Name: "Global"})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := c.PutVersion(catalog.NewVersion{Key: "skill:a", Kind: "skill", Name: "a", Tools: []string{"Claude"}, Files: []catalog.File{{Path: "SKILL.md", Content: []byte("# A\n")}}, Origin: catalog.Origin{SourceID: src, Path: skillFile, Workspace: "global"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ReplaceFindings(src, []catalog.Finding{{Path: skillFile, WorkspaceID: global, Kind: "skill", Name: "a", ItemID: ref.ItemID, VersionID: ref.VersionID}}); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	env := &environment.Env{Catalog: c, Backups: backup.Store{Root: filepath.Join(t.TempDir(), "backups"), Catalog: c}, Homes: locations.Homes{Claude: filepath.Join(home, ".claude"), Codex: filepath.Join(home, ".codex"), Cursor: filepath.Join(home, ".cursor"), Agents: filepath.Join(home, ".agents")}, Host: "h"}
	h := (&Server{Store: st, Threshold: 0.85, Catalog: c, Env: env}).Handler()
	var workspaces []api.Workspace
	w := do(t, h, httptest.NewRequest("GET", "/api/workspaces", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &workspaces); err != nil || w.Code != 200 || len(workspaces) != 1 || !workspaces[0].Global {
		t.Fatalf("workspaces: %d %s err=%v", w.Code, w.Body.String(), err)
	}
	var items []api.WorkspaceItem
	w = do(t, h, httptest.NewRequest("GET", "/api/workspaces/"+strconv.FormatInt(global, 10)+"/items", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil || len(items) != 1 || items[0].State != "unmanaged" {
		t.Fatalf("items: %d %s err=%v", w.Code, w.Body.String(), err)
	}
	var detail api.ItemDetail
	w = do(t, h, httptest.NewRequest("GET", "/api/items/"+strconv.FormatInt(ref.ItemID, 10), nil))
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil || w.Code != 200 || len(detail.Versions) != 1 {
		t.Fatalf("item: %d %s err=%v", w.Code, w.Body.String(), err)
	}
	w = do(t, h, httptest.NewRequest("GET", "/api/blobs/"+detail.Versions[0].Files[0].SHA, nil))
	if w.Code != 200 || w.Body.String() != "# A\n" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("blob: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	for url, code := range map[string]int{"/api/items/abc": 400, "/api/items/999": 404, "/api/blobs/00": 404, "/api/items/1/diff?a=x&b=1": 400} {
		if response := do(t, h, httptest.NewRequest("GET", url, nil)); response.Code != code {
			t.Errorf("%s: %d, want %d", url, response.Code, code)
		}
	}
	if err := c.SetItemSource(ref.ItemID, filepath.Dir(skillFile)); err != nil {
		t.Fatal(err)
	}
	var catalogItems []api.CatalogItem
	w = do(t, h, httptest.NewRequest("GET", "/api/catalog/items?tool=Claude", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &catalogItems); err != nil || len(catalogItems) != 1 || catalogItems[0].Name != "a" || catalogItems[0].Source != filepath.Dir(skillFile) || catalogItems[0].SourceState != "same" || !strings.Contains(w.Body.String(), `"Placements":[]`) {
		t.Fatalf("catalog items: %d %s err=%v", w.Code, w.Body.String(), err)
	}
	if response := do(t, (&Server{Store: st}).Handler(), httptest.NewRequest("GET", "/api/workspaces", nil)); response.Code != 503 {
		t.Fatalf("no catalog: %d", response.Code)
	}
}

func TestRefRoutes(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	c, err := catalog.Open(st.DB())
	if err != nil {
		t.Fatal(err)
	}
	src, err := c.AddSource(catalog.Source{Kind: "scan", Label: "this machine"})
	if err != nil {
		t.Fatal(err)
	}
	var a catalog.Ref
	for name, body := range map[string]string{"a": "Run /b-skill", "b-skill": "# b"} {
		ref, err := c.PutVersion(catalog.NewVersion{Key: "skill:" + name, Kind: "skill", Name: name, Tools: []string{"Claude"}, Files: []catalog.File{{Path: "SKILL.md", Content: []byte(body)}}, Origin: catalog.Origin{SourceID: src, Path: "/s/" + name + "/SKILL.md"}})
		if err != nil {
			t.Fatal(err)
		}
		if name == "a" {
			a = ref
		}
	}
	h := (&Server{Store: st, Threshold: 0.85, Catalog: c}).Handler()
	base := "/api/items/" + strconv.FormatInt(a.ItemID, 10) + "/refs"
	var r api.ItemRefs
	w := do(t, h, httptest.NewRequest("GET", base, nil))
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil || w.Code != 200 || len(r.Uses) != 1 || r.Uses[0].Name != "b-skill" {
		t.Fatalf("refs: %d %s err=%v", w.Code, w.Body.String(), err)
	}
	w = do(t, h, httptest.NewRequest("POST", base+"/override", strings.NewReader(`{"TargetKey":"skill:b-skill","Verdict":"drop"}`)))
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil || w.Code != 200 || len(r.Uses) != 0 || len(r.Dropped) != 1 {
		t.Fatalf("override: %d %s err=%v", w.Code, w.Body.String(), err)
	}
	for body, code := range map[string]int{`{"TargetKey":"skill:b-skill","Verdict":"maybe"}`: 400, `{"TargetKey":"skill:nope","Verdict":"add"}`: 404, `not json`: 400} {
		if w := do(t, h, httptest.NewRequest("POST", base+"/override", strings.NewReader(body))); w.Code != code {
			t.Errorf("%s: %d, want %d", body, w.Code, code)
		}
	}
	if w := do(t, h, httptest.NewRequest("GET", "/api/items/999/refs", nil)); w.Code != 404 {
		t.Errorf("unknown item: %d", w.Code)
	}
}
