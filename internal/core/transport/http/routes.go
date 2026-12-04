package http

import (
	auth_transport "github.com/vkutonov/BugTracker/internal/features/auth/transport"
	member_ship_transport "github.com/vkutonov/BugTracker/internal/features/member_ship/transport"
	project_transport "github.com/vkutonov/BugTracker/internal/features/project/transport"
)

type Handlers struct {
	auth       *auth_transport.AuthHTTPHandler
	project    *project_transport.ProjectHTTPHandler
	membership *member_ship_transport.MembershipHttpHandler
}

func NewHandlers(
	auth *auth_transport.AuthHTTPHandler,
	project *project_transport.ProjectHTTPHandler,
	membership *member_ship_transport.MembershipHttpHandler,
) Handlers {
	return Handlers{auth: auth, project: project, membership: membership}
}

func (s *HTTPServer) RegisterRoutes(h Handlers) {
	h.auth.RegisterRoutes(s.public.Group("/auth"))
	h.project.RegisterRoutes(s.protected.Group("/projects"))
	h.membership.RegisterRoutes(s.protected.Group("/join-requests"))
}
