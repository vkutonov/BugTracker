package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *ProjectService) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.ProjectWithRole, error) {
	return s.repo.ListByUser(ctx, userID)
}
