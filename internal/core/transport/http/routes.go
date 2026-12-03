package http

import (
	auth_transport "github.com/vkutonov/BugTracker/internal/features/auth/transport"
)

type Handlers struct {
	auth *auth_transport.AuthHTTPHandler
}

func NewHandlers(auth *auth_transport.AuthHTTPHandler) Handlers {
	return Handlers{auth: auth}
}

func (s *HTTPServer) RegisterRoutes(h Handlers) {
	h.auth.RegisterRoutes(s.public.Group("/auth"))
}
