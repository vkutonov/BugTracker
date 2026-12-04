package http

import (
	auth_transport "github.com/vkutonov/BugTracker/internal/features/auth/transport"
	project_transport "github.com/vkutonov/BugTracker/internal/features/project/transport"
)

type Handlers struct {
	auth    *auth_transport.AuthHTTPHandler
	project *project_transport.ProjectHTTPHandler
}

func NewHandlers(
	auth *auth_transport.AuthHTTPHandler,
	project *project_transport.ProjectHTTPHandler,
) Handlers {
	return Handlers{auth: auth, project: project}
}

func (s *HTTPServer) RegisterRoutes(h Handlers) {
	h.auth.RegisterRoutes(s.public.Group("/auth"))
	h.project.RegisterRoutes(s.protected.Group("/projects"))
}
