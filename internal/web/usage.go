package web

import (
	"net/http"
	"strconv"
	"time"

	"github.com/fernandoduro/myelin/internal/usage"
)

const maxUsageDays = 3650

func (s *Server) loadUsage(w http.ResponseWriter, r *http.Request) {
	var since time.Time
	if raw := r.URL.Query().Get("days"); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < 0 || days > maxUsageDays {
			http.Error(w, "bad days", http.StatusBadRequest)
			return
		}
		if days > 0 {
			since = s.now().AddDate(0, 0, -days)
		}
	}
	q := r.URL.Query()
	out, err := usage.Load(s.Store, s.Catalog, since, usage.Filter{Model: q.Get("model"), Effort: q.Get("effort")})
	if err != nil {
		catalogError(w, err)
		return
	}
	writeJSON(w, out)
}
