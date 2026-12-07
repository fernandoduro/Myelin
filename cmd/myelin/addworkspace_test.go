package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvAddWorkspaceListsTheNewFolder(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "proj")
	os.MkdirAll(dir, 0o755)
	var out bytes.Buffer
	env := envEnv{Home: home, DataDir: filepath.Join(t.TempDir(), "data"), Host: "h", Out: &out}
	if err := runEnv([]string{"add-workspace", dir}, env); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "  "+dir+"\n") {
		t.Fatalf("add-workspace printed %q", out.String())
	}
	out.Reset()
	if err := runEnv([]string{"workspaces"}, env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "  proj  "+dir) {
		t.Fatalf("workspaces = %q", out.String())
	}
	if err := runEnv([]string{"add-workspace", filepath.Join(home, "missing")}, env); err == nil {
		t.Fatal("a missing folder was accepted")
	}
}
