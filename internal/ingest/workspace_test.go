package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAddWorkspaceRegistersTheCheckoutOrTheFolder(t *testing.T) {
	c := testCatalog(t)
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(repo, ".git", "config"), []byte("[remote \"origin\"]\n\turl = git@github.com:Acme/App.git\n"), 0o644)
	sub := filepath.Join(repo, "web", "src")
	os.MkdirAll(sub, 0o755)
	id, err := AddWorkspace(c, sub)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := AddWorkspace(c, repo); again != id {
		t.Errorf("the checkout root registered as %d, its subfolder as %d", again, id)
	}
	plain := t.TempDir()
	plainID, err := AddWorkspace(c, plain)
	if err != nil || plainID == id {
		t.Fatalf("plain folder: %d %v", plainID, err)
	}
	rows, err := c.Workspaces()
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]string{}
	for _, w := range rows {
		got[w.ID] = w.Key + " " + w.Name
	}
	if got[id] != "github.com/acme/app app" || got[plainID] != "path:"+plain+" "+filepath.Base(plain) {
		t.Fatalf("workspaces = %v", got)
	}
	file := filepath.Join(plain, "f")
	os.WriteFile(file, nil, 0o644)
	for _, bad := range []string{"relative/dir", filepath.Join(plain, "missing"), file} {
		if _, err := AddWorkspace(c, bad); !errors.Is(err, ErrBadFolder) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}
