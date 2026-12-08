package web

import (
	"time"

	"github.com/fernandoduro/myelin/internal/api"
	"github.com/fernandoduro/myelin/internal/usage"
)

func (s *Server) workspaceSessionTimes(workspaces []api.Workspace) (map[int64]time.Time, error) {
	sessions, err := s.Store.Sessions()
	if err != nil {
		return nil, err
	}
	activity := map[int64]time.Time{}
	for _, session := range sessions {
		workspace, ok := usage.WorkspaceOf(session.Cwd, workspaces)
		if !ok {
			continue
		}
		at := session.EndedAt
		if at.Before(session.StartedAt) {
			at = session.StartedAt
		}
		if at.After(activity[workspace.ID]) {
			activity[workspace.ID] = at
		}
	}
	return activity, nil
}
