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

func TestUsageFiltersByModelAndEffort(t *testing.T) {
	s, _, _, _ := envServer(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	sess := model.Session{ID: "claude:q", Provider: "claude", SourcePath: "/f", Cwd: "/tmp", StartedAt: now, EndedAt: now,
		Usage: []model.Usage{{Model: "claude-sonnet-5-5", Effort: "low", BillingProvider: "anthropic", Input: 100, Calls: 2},
			{Model: "claude-opus-5-5", Effort: "high", BillingProvider: "anthropic", Input: 900, Calls: 1}},
		Loads: []model.Load{{Kind: model.LoadSkill, Name: "release-notes", Chars: 8, Uses: 1}}}
	if err := s.Store.ReplaceFile(store.FileRow{Path: "/f", Provider: "claude", ParserVersion: 3}, []model.Session{sess}); err != nil {
		t.Fatal(err)
	}
	for url, tokens := range map[string]int64{"/api/usage": 1000, "/api/usage?model=claude-sonnet-5-5": 100, "/api/usage?effort=high": 900, "/api/usage?model=claude-sonnet-5-5&effort=high": 0} {
		w := serve(s, "GET", url, "", "")
		var u api.LoadUsage
		if err := json.Unmarshal(w.Body.Bytes(), &u); err != nil || w.Code != 200 {
			t.Fatalf("%s: %d %s", url, w.Code, w.Body.String())
		}
		var got int64
		for _, ws := range u.Workspaces {
			got = max(got, ws.Tokens)
		}
		if got != tokens {
			t.Errorf("%s tokens = %d, want %d", url, got, tokens)
		}
		if len(u.Models) != 2 || len(u.Efforts) != 2 {
			t.Errorf("%s options = %v %v, want both pairs whatever the filter", url, u.Models, u.Efforts)
		}
	}
}

func TestGroupsAndSessionCarryModelAndEffort(t *testing.T) {
	s, _, _, _ := envServer(t)
	sess := model.Session{ID: "claude:p", Provider: "claude", SourcePath: "/f", Cwd: "/tmp", StartedAt: time.Unix(1000, 0),
		Usage: []model.Usage{{Model: "claude-haiku-5-5", Effort: "low", BillingProvider: "anthropic", Input: 5, Calls: 3},
			{Model: "claude-haiku-5-5", BillingProvider: "anthropic", Input: 1, Calls: 1}}}
	if err := s.Store.ReplaceFile(store.FileRow{Path: "/f", Provider: "claude", ParserVersion: 3}, []model.Session{sess}); err != nil {
		t.Fatal(err)
	}
	var g api.Groups
	if err := json.Unmarshal(serve(s, "GET", "/api/groups", "", "").Body.Bytes(), &g); err != nil || len(g.Groups) != 1 {
		t.Fatalf("groups = %+v %v", g, err)
	}
	pairs := g.Groups[0].Sessions[0].Pairs
	if len(pairs) != 2 || pairs[0] != (api.ModelEffort{Model: "claude-haiku-5-5", Effort: "low", Calls: 3, Tokens: 5}) || pairs[1].Effort != "unknown" {
		t.Errorf("session pairs = %+v", pairs)
	}
	if by := g.Groups[0].Totals.ByModelEffort; len(by) != 2 {
		t.Errorf("group by model and effort = %+v", by)
	}
	var d api.SessionDetail
	json.Unmarshal(serve(s, "GET", "/api/session?id=claude:p", "", "").Body.Bytes(), &d)
	if len(d.Usage) != 2 || d.Usage[0].Effort != "low" || d.Usage[1].Effort != "unknown" {
		t.Errorf("session usage = %+v", d.Usage)
	}
}
