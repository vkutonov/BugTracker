package http

import (
	member_ship_transport "github.com/vkutonov/BugTracker/internal/features/member_ship/transport"
	project_transport "github.com/vkutonov/BugTracker/internal/features/project/transport"
	ticket_transport "github.com/vkutonov/BugTracker/internal/features/ticket/transport"
	auth_transport "github.com/vkutonov/BugTracker/internal/features/user/transport"
)

type Handlers struct {
	auth       *auth_transport.AuthHTTPHandler
	project    *project_transport.ProjectHTTPHandler
	membership *member_ship_transport.MembershipHttpHandler
	ticket     *ticket_transport.TicketHTTPHandler
}

func NewHandlers(
	auth *auth_transport.AuthHTTPHandler,
	project *project_transport.ProjectHTTPHandler,
	membership *member_ship_transport.MembershipHttpHandler,
	ticket *ticket_transport.TicketHTTPHandler,
) Handlers {
	return Handlers{auth: auth, project: project, membership: membership, ticket: ticket}
}

func (s *HTTPServer) RegisterRoutes(h Handlers) {
	h.auth.RegisterRoutes(s.public.Group("/auth"))
	s.protected.GET("/me", h.auth.Me)
	h.project.RegisterRoutes(s.protected.Group("/projects"))
	h.membership.RegisterRoutes(s.protected)
	h.ticket.RegisterRoutes(
		s.protected.Group("/projects/:id/tickets"),
		s.protected.Group("/tickets"),
	)
}
