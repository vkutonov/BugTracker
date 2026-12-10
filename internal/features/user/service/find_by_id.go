package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *UserService) FindByID(ctx context.Context, userID uuid.UUID) (*domain.UserView, error) {
	return s.userRepository.FindByID(ctx, userID)
}
