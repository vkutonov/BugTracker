package http

import (
	project_transport "github.com/vkutonov/BugTracker/internal/features/project/transport"
	ticket_transport "github.com/vkutonov/BugTracker/internal/features/ticket/transport"
	auth_transport "github.com/vkutonov/BugTracker/internal/features/user/transport"
)

type Handlers struct {
	auth    *auth_transport.AuthHTTPHandler
	project *project_transport.ProjectHTTPHandler
	ticket  *ticket_transport.TicketHTTPHandler
}

func NewHandlers(
	auth *auth_transport.AuthHTTPHandler,
	project *project_transport.ProjectHTTPHandler,
	ticket *ticket_transport.TicketHTTPHandler,
) Handlers {
	return Handlers{auth: auth, project: project, ticket: ticket}
}

func (s *HTTPServer) RegisterRoutes(h Handlers) {
	h.auth.RegisterRoutes(s.public.Group("/auth"))
	h.project.RegisterRoutes(s.protected.Group("/projects"))
	h.ticket.RegisterRoutes(s.protected.Group("/projects/:id/tickets"))
}
