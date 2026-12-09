package web

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/catalog"
	"github.com/fernandoduro/myelin/internal/environment"
	"github.com/fernandoduro/myelin/internal/group"
	"github.com/fernandoduro/myelin/internal/inventory"
	"github.com/fernandoduro/myelin/internal/model"
	"github.com/fernandoduro/myelin/internal/store"
	"github.com/fernandoduro/myelin/internal/sweep"
)

//go:embed all:dist
var dist embed.FS

const maxBody = 64 << 10

type Server struct {
	Store        *store.Store
	Threshold    float64
	Catalog      *catalog.Catalog
	Env          *environment.Env
	TagsFile     string
	ClaudeRoot   string
	CodexRoot    string
	HermesHome   string
	DeleteHermes func(ctx context.Context, profile, id string) error
	Inventory    inventory.Bundle
	ScanMachine  func(api.ScanRequest) ([]api.ScanResult, error)
	Now          func() time.Time
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(dist, "dist")
	index, _ := fs.ReadFile(assets, "index.html")
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { page(w, index) })
	files := http.FileServerFS(assets)
	mux.Handle("GET /assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, r)
	}))
	mux.HandleFunc("GET /api/groups", s.groups)
	mux.HandleFunc("GET /api/workspaces", s.withEnv(s.workspaces))
	mux.HandleFunc("GET /api/workspaces/{id}/items", s.withEnv(s.workspaceItems))
	mux.HandleFunc("GET /api/workspaces/{id}/suggestions", s.withEnv(s.suggestions))
	mux.HandleFunc("GET /api/catalog/items", s.withEnv(s.catalogItems))
	mux.HandleFunc("GET /api/sources", s.withCatalog(s.sources))
	mux.HandleFunc("GET /api/usage", s.withCatalog(s.loadUsage))
	mux.HandleFunc("GET /api/items/{id}", s.withEnv(s.item))
	mux.HandleFunc("GET /api/items/{id}/diff", s.withCatalog(s.diff))
	mux.HandleFunc("GET /api/blobs/{sha}", s.withCatalog(s.blob))
	mux.HandleFunc("GET /api/session", s.session)
	mux.HandleFunc("POST /api/decisions", s.decide)
	mux.HandleFunc("POST /api/sessions/delete", s.delete)
	mux.HandleFunc("GET /api/inventory/targets", s.inventoryTargets)
	mux.HandleFunc("GET /api/inventory/{os}/{arch}", s.inventoryDownload)
	mux.HandleFunc("POST /api/catalog/scan", s.withEnv(s.catalogScan))
	mux.HandleFunc("POST /api/catalog/import", s.withEnv(s.catalogImport))
	mux.HandleFunc("POST /api/actions", s.withEnv(s.actions))
	mux.HandleFunc("GET /api/backups", s.withEnv(s.backups))
	mux.HandleFunc("GET /api/capabilities", s.withEnv(s.capabilities))
	return loopbackOnly(mux)
}

func page(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(body)
}

func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopbackHost(r.Host) {
			http.Error(w, "host not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) groups(w http.ResponseWriter, r *http.Request) {
	in, derived, err := sweep.Load(s.Store, s.Threshold)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	gs, stale := group.Build(in)
	byID := map[string]model.Session{}
	for _, ss := range in.Sessions {
		byID[ss.ID] = ss
	}
	views := make([]api.Group, 0, len(gs))
	for _, g := range gs {
		roots, children := g.Roots, g.Children
		if roots == nil {
			roots = []string{}
		}
		if children == nil {
			children = []string{}
		}
		byModel, byProvider := g.Totals.ByModel, g.Totals.ByProvider
		if byModel == nil {
			byModel = map[string]int64{}
		}
		if byProvider == nil {
			byProvider = map[string]int64{}
		}
		v := api.Group{ID: g.ID, Name: g.Name, Suggested: g.Suggested, ParentID: g.ParentID, Scope: g.Scope,
			Roots: roots, Children: children, TreeTotal: g.TreeTotal, Start: g.Start, End: g.End, Sessions: []api.Session{},
			Totals: api.Totals{Input: g.Totals.Input, Output: g.Totals.Output, CacheRead: g.Totals.CacheRead, CacheWrite: g.Totals.CacheWrite,
				Reasoning: g.Totals.Reasoning, Calls: g.Totals.Calls, Total: g.Totals.Total, ByModel: byModel, ByProvider: byProvider,
				ByModelEffort: modelEfforts(g.Totals.ByModelEffort)}}
		for _, id := range g.Sessions {
			ss := byID[id]
			v.Sessions = append(v.Sessions, api.Session{ID: id, Provider: ss.Provider, Title: ss.Title, Scope: derived[id].Scope, Cwd: ss.Cwd,
				SourcePath: ss.SourcePath, Start: ss.StartedAt, Tokens: ss.TotalTokens(), Child: ss.ParentID != "",
				CanDeleteTranscript: s.canDeleteTranscript(ss), Pairs: modelEfforts(model.Pairs(ss.Usage))})
		}
		views = append(views, v)
	}
	writeJSON(w, api.Groups{Groups: views, Stale: len(stale)})
}

func modelEfforts(pairs []model.Pair) []api.ModelEffort {
	out := make([]api.ModelEffort, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, api.ModelEffort(p))
	}
	return out
}

func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	in, derived, err := sweep.Load(s.Store, s.Threshold)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, ss := range in.Sessions {
		if ss.ID == id {
			usage := make([]api.Usage, 0, len(ss.Usage))
			for _, u := range ss.Usage {
				usage = append(usage, api.Usage{Model: u.Model, Effort: u.EffortOrUnknown(), BillingProvider: u.BillingProvider, Input: u.Input, Output: u.Output,
					CacheRead: u.CacheRead, CacheWrite: u.CacheWrite, Reasoning: u.Reasoning, Calls: u.Calls})
			}
			writeJSON(w, api.SessionDetail{ID: ss.ID, Provider: ss.Provider, Title: ss.Title, Cwd: ss.Cwd, Branch: ss.Branch,
				Start: ss.StartedAt, End: ss.EndedAt, Usage: usage, Card: derived[id].Card})
			return
		}
	}
	http.NotFound(w, r)
}

func sameOriginJSON(w http.ResponseWriter, r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || u.Host != r.Host {
			http.Error(w, "cross-origin request refused", http.StatusForbidden)
			return false
		}
	}
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		http.Error(w, "send application/json", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}

func (s *Server) decide(w http.ResponseWriter, r *http.Request) {
	if !sameOriginJSON(w, r) {
		return
	}
	var input api.Decision
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&input); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return
	}
	d := model.Decision{Kind: input.Kind, A: input.A, B: input.B, Name: input.Name}
	if err := model.ValidDecision(d); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	d.CreatedAt = time.Now()
	if _, err := s.Store.AddDecision(d); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.groups(w, r)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}
