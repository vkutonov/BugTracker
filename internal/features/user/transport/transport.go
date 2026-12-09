package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (domain.AuthTokens, error)
	Login(ctx context.Context, email, password string) (domain.AuthTokens, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.UserView, error)
	Refresh(ctx context.Context, oldRefresh string) (domain.AuthTokens, error)
	Logout(ctx context.Context, refresh string) error
}

type AuthHTTPHandler struct {
	authService AuthService
}

func NewAuthHTTPHandler(authService AuthService) *AuthHTTPHandler {
	return &AuthHTTPHandler{
		authService: authService,
	}
}
