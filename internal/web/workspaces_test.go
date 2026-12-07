package web

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/fernandoduro/myelin/internal/api"
)

func TestAddWorkspaceRegistersAFolder(t *testing.T) {
	s, _, _, _ := envServer(t)
	dir := t.TempDir()
	body, _ := json.Marshal(api.AddWorkspace{Path: dir})
	w := serve(s, "POST", "/api/workspaces", string(body), "")
	var ws api.Workspace
	if err := json.Unmarshal(w.Body.Bytes(), &ws); err != nil || w.Code != 200 || ws.ID == 0 || ws.Name != filepath.Base(dir) || len(ws.Paths) != 1 || ws.Paths[0] != dir {
		t.Fatalf("add: %d %s", w.Code, w.Body.String())
	}
	for _, bad := range []string{`{"Path":"relative"}`, `{"Path":"` + filepath.Join(dir, "missing") + `"}`, `{"Path":"/x","Extra":1}`} {
		if w := serve(s, "POST", "/api/workspaces", bad, ""); w.Code != 400 {
			t.Errorf("%s: %d %s", bad, w.Code, w.Body.String())
		}
	}
	if w := serve(s, "POST", "/api/workspaces", string(body), "https://evil.example"); w.Code != 403 {
		t.Errorf("foreign origin: %d", w.Code)
	}
}
