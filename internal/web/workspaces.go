package web

import (
	"errors"
	"net/http"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/ingest"
)

func (s *Server) addWorkspace(w http.ResponseWriter, r *http.Request) {
	if !sameOriginJSON(w, r) {
		return
	}
	var req api.AddWorkspace
	if err := jsonDecoder(w, r, maxBody).Decode(&req); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return
	}
	var id int64
	err := s.Env.Exclusive(func() error {
		var err error
		id, err = ingest.AddWorkspace(s.Catalog, req.Path)
		return err
	})
	if errors.Is(err, ingest.ErrBadFolder) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		catalogError(w, err)
		return
	}
	rows, err := s.Env.Workspaces()
	if err != nil {
		catalogError(w, err)
		return
	}
	for _, ws := range rows {
		if ws.ID == id {
			writeJSON(w, ws)
			return
		}
	}
	http.Error(w, "workspace not found after adding it", http.StatusInternalServerError)
}
