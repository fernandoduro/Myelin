package web

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/model"
	"github.com/fernandoduro/myelin/internal/store"
)

func TestUsageCountsSessionsInTheWindow(t *testing.T) {
	s, _, itemID, global := envServer(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	session := func(id string, ended time.Time) model.Session {
		return model.Session{ID: id, Provider: "claude", SourcePath: "/f", Cwd: "/tmp", StartedAt: ended, EndedAt: ended,
			Usage: []model.Usage{{Model: "m", BillingProvider: "anthropic", Input: 100, Calls: 2}},
			Loads: []model.Load{{Kind: model.LoadSkill, Name: "release-notes", Chars: 8, Uses: 1}}}
	}
	if err := s.Store.ReplaceFile(store.FileRow{Path: "/f", Provider: "claude", ParserVersion: 2},
		[]model.Session{session("claude:new", now.AddDate(0, 0, -3)), session("claude:old", now.AddDate(0, 0, -40))}); err != nil {
		t.Fatal(err)
	}
	for url, sessions := range map[string]int{"/api/usage": 2, "/api/usage?days=0": 2, "/api/usage?days=30": 1} {
		w := serve(s, "GET", url, "", "")
		var u api.LoadUsage
		if err := json.Unmarshal(w.Body.Bytes(), &u); err != nil || w.Code != 200 {
			t.Fatalf("%s: %d %s", url, w.Code, w.Body.String())
		}
		if len(u.Workspaces) != 1 || u.Workspaces[0].WorkspaceID != global || u.Workspaces[0].Sessions != sessions {
			t.Errorf("%s workspaces = %+v, want %d sessions in Global", url, u.Workspaces, sessions)
		}
		if len(u.Items) != 1 || u.Items[0].ItemID != itemID || u.Items[0].UsedSessions != sessions || u.Items[0].ContextTokens != int64(2*2*sessions) {
			t.Errorf("%s items = %+v", url, u.Items)
		}
	}
	for _, bad := range []string{"-1", "x", "3651"} {
		if w := serve(s, "GET", "/api/usage?days="+bad, "", ""); w.Code != 400 {
			t.Errorf("days=%s: %d", bad, w.Code)
		}
	}
}
