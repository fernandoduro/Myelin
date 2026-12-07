package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/ingest"
	"github.com/fernandoduro/myelin/internal/inventory"
)

const maxInventory = 256 << 20

func (s *Server) inventoryTargets(w http.ResponseWriter, r *http.Request) {
	out := make([]api.InventoryTarget, 0, len(inventory.Targets))
	for _, t := range inventory.Targets {
		out = append(out, api.InventoryTarget{OS: t.OS, Arch: t.Arch, Label: t.Label, File: t.File(), Available: s.Inventory.Has(t)})
	}
	writeJSON(w, out)
}

func (s *Server) inventoryDownload(w http.ResponseWriter, r *http.Request) {
	t, ok := inventory.Find(r.PathValue("os"), r.PathValue("arch"))
	if !ok || !s.Inventory.Has(t) {
		http.Error(w, "this myelin build does not include that download; build it with make build", http.StatusNotFound)
		return
	}
	body, err := s.Inventory.Open(t)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer body.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+t.File()+`"`)
	w.Header().Set("Cache-Control", "no-store")
	io.Copy(w, body)
}

func (s *Server) catalogScan(w http.ResponseWriter, r *http.Request) {
	if !sameOriginJSON(w, r) {
		return
	}
	if s.ScanMachine == nil {
		http.Error(w, "scanning is not available", http.StatusServiceUnavailable)
		return
	}
	var req api.ScanRequest
	dec := jsonDecoder(w, r, maxBody)
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return
	}
	var out []api.ScanResult
	err := s.Env.Exclusive(func() error {
		var err error
		out, err = s.ScanMachine(req)
		return err
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, out)
}

func (s *Server) catalogImport(w http.ResponseWriter, r *http.Request) {
	if !sameOriginJSON(w, r) {
		return
	}
	name := path.Base(strings.ReplaceAll(r.URL.Query().Get("name"), `\`, "/"))
	if name == "." || name == "/" {
		name = "inventory.json"
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxInventory))
	if err != nil {
		http.Error(w, "inventory file is too large or unreadable", http.StatusRequestEntityTooLarge)
		return
	}
	var report ingest.Report
	err = s.Env.Exclusive(func() error {
		var err error
		report, err = ingest.ImportBytes(s.Catalog, body, "upload:"+name)
		return err
	})
	if errors.Is(err, ingest.ErrBadInventory) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, report.Result("inventory "+name))
}

func jsonDecoder(w http.ResponseWriter, r *http.Request, limit int64) *json.Decoder {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	return dec
}
