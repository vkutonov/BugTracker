package service

import (
	"context"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type UserRepository interface {
	Register(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

type TokenIssuer interface {
	GenerateToken(userID string) (string, error)
}

type UserService struct {
	userRepository UserRepository
	tokenIssuer    TokenIssuer
}

func NewUserService(
	userRepo UserRepository,
	tokenIssuer TokenIssuer,
) *UserService {
	return &UserService{
		userRepository: userRepo,
		tokenIssuer:    tokenIssuer,
	}
}
