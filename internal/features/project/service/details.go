package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *ProjectService) GetProject(
	ctx context.Context,
	projectID, userID uuid.UUID,
) (domain.ProjectWithRole, error) {
	return s.repo.FindById(ctx, projectID, userID)
}
