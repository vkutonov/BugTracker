package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.UserView, error)
	CreateSession(ctx context.Context, session domain.Session) error
	UpdateSession(ctx context.Context, oldHash, newHash string, now time.Time) (domain.Session, error)
	DeleteSession(ctx context.Context, tokenHash string) error
}

type TokenIssuer interface {
	GenerateToken(userID string) (string, error)
	GenerateRefreshToken() (rawToken string, tokenHash string, err error)
	RefreshTTL() time.Duration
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
