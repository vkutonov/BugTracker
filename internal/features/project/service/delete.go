package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *ProjectService) Delete(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	project, err := s.repo.FindById(ctx, projectID, userID)
	if err != nil {
		return err
	}

	if project.Role != domain.Owner {
		return common.ErrProjectForbidden
	}

	return s.repo.Delete(ctx, projectID, userID)
}
