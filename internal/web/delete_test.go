package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/fernandoduro/myelin/internal/model"
	"github.com/fernandoduro/myelin/internal/store"
)

func postDelete(id string, transcript bool) *http.Request {
	r := post(`{"ID":"`+id+`","DeleteTranscript":`+strconv.FormatBool(transcript)+`}`, "http://127.0.0.1:7790", "application/json")
	r.URL.Path = "/api/sessions/delete"
	return r
}

func openStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func writeTranscript(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("transcript"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveSessionKeepsSourceAndRefusesForeignOrigin(t *testing.T) {
	h := server(t)
	w := do(t, h, postDelete("claude:a", false))
	var g groupsResp
	if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil || w.Code != 200 || len(g.Groups) != 1 || g.Groups[0].TreeTotal != 7 {
		t.Fatalf("remove: %d %+v, %v", w.Code, g, err)
	}
	if w := do(t, h, postDelete("claude:a", false)); w.Code != 404 {
		t.Fatalf("second remove: %d", w.Code)
	}
	foreign := postDelete("claude:b", false)
	foreign.Header.Set("Origin", "https://evil.example")
	if w := do(t, h, foreign); w.Code != 403 {
		t.Fatalf("foreign origin: %d", w.Code)
	}
	unknown := post(`{"ID":"claude:b","Extra":1}`, "http://127.0.0.1:7790", "application/json")
	unknown.URL.Path = "/api/sessions/delete"
	if w := do(t, h, unknown); w.Code != 400 {
		t.Fatalf("unknown field: %d", w.Code)
	}
}

func TestDeleteTranscriptFileAndKeepItOutOnResweep(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "proj", "session.jsonl")
	writeTranscript(t, path)
	st := openStore(t)
	row := model.Session{ID: "claude:a", Provider: "claude", SourcePath: path, Usage: []model.Usage{{Input: 5}}}
	if err := st.ReplaceFile(store.FileRow{Path: path, Provider: "claude"}, []model.Session{row}); err != nil {
		t.Fatal(err)
	}
	h := (&Server{Store: st, ClaudeRoot: root}).Handler()
	if w := do(t, h, httptest.NewRequest("GET", "http://127.0.0.1:7790/api/groups", nil)); !strings.Contains(w.Body.String(), `"CanDeleteTranscript":true`) {
		t.Fatalf("groups does not offer transcript deletion: %s", w.Body.String())
	}
	if w := do(t, h, postDelete(row.ID, true)); w.Code != 200 {
		t.Fatalf("delete: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("source file still exists: %v", err)
	}
	if err := st.ReplaceFile(store.FileRow{Path: path, Provider: "claude"}, []model.Session{row}); err != nil {
		t.Fatal(err)
	}
	if rows, err := st.Sessions(); err != nil || len(rows) != 0 {
		t.Fatalf("reimport: %+v, %v", rows, err)
	}
}

func TestDeleteTranscriptRefusesSharedOrOutsideSource(t *testing.T) {
	root := t.TempDir()
	shared := filepath.Join(root, "shared.jsonl")
	writeTranscript(t, shared)
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "x.jsonl")
	writeTranscript(t, outside)
	if err := os.Symlink(outsideDir, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(root, "link", "x.jsonl")
	st := openStore(t)
	rows := []model.Session{{ID: "claude:a", Provider: "claude", SourcePath: shared}, {ID: "claude:b", Provider: "claude", SourcePath: shared}}
	if err := st.ReplaceFile(store.FileRow{Path: shared, Provider: "claude"}, rows); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{outside, linked} {
		if err := st.ReplaceFile(store.FileRow{Path: p, Provider: "claude"}, []model.Session{{ID: "claude:" + p, Provider: "claude", SourcePath: p}}); err != nil {
			t.Fatal(err)
		}
	}
	h := (&Server{Store: st, ClaudeRoot: root}).Handler()
	if w := do(t, h, postDelete("claude:a", true)); w.Code != 409 {
		t.Fatalf("shared source: %d %s", w.Code, w.Body.String())
	}
	for _, p := range []string{outside, linked} {
		if w := do(t, h, postDelete("claude:"+p, true)); w.Code != 400 {
			t.Fatalf("%s: %d %s", p, w.Code, w.Body.String())
		}
	}
	for _, p := range []string{shared, outside} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s changed: %v", p, err)
		}
	}
	if got, err := st.Sessions(); err != nil || len(got) != 4 {
		t.Fatalf("sessions changed: %d, %v", len(got), err)
	}
}

func TestDeleteHermesTranscriptReconcilesDeletedRows(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "profiles", "work", "state.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, q := range []string{
		`CREATE TABLE sessions (id TEXT PRIMARY KEY, title TEXT, started_at REAL)`,
		`CREATE TABLE messages (id INTEGER PRIMARY KEY, session_id TEXT, role TEXT, content TEXT, tool_name TEXT)`,
		`INSERT INTO sessions(id,title,started_at) VALUES ('a','A',10),('b','B',20),('c','C',30)`,
		`INSERT INTO messages(session_id,role,content) VALUES ('a','user','one'),('b','user','two'),('c','user','three')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	st := openStore(t)
	rows := []model.Session{
		{ID: "hermes:work:a", Provider: "hermes", Profile: "work", SourcePath: path, Usage: []model.Usage{{Input: 5}}},
		{ID: "hermes:work:b", Provider: "hermes", Profile: "work", SourcePath: path, Usage: []model.Usage{{Input: 7}}},
		{ID: "hermes:work:c", Provider: "hermes", Profile: "work", SourcePath: path, Usage: []model.Usage{{Input: 11}}},
	}
	if err := st.ReplaceFile(store.FileRow{Path: path, Provider: "hermes"}, rows); err != nil {
		t.Fatal(err)
	}
	called := false
	h := (&Server{Store: st, HermesHome: home, DeleteHermes: func(_ context.Context, profile, id string) error {
		if profile != "work" || id != "a" {
			t.Fatalf("delete target = %s %s", profile, id)
		}
		called = true
		if _, err := db.Exec(`DELETE FROM messages WHERE session_id IN ('a','b')`); err != nil {
			return err
		}
		if _, err := db.Exec(`DELETE FROM sessions WHERE id IN ('a','b')`); err != nil {
			return err
		}
		return fmt.Errorf("Hermes reported an error after deletion")
	}}).Handler()
	w := do(t, h, postDelete(rows[0].ID, true))
	var g groupsResp
	if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil || w.Code != 200 || !called || len(g.Groups) != 1 || g.Groups[0].TreeTotal != 11 {
		t.Fatalf("Hermes delete: %d %+v, called=%v, err=%v, body=%s", w.Code, g, called, err, w.Body.String())
	}
}
