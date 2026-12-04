package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *ProjectService) Update(
	ctx context.Context,
	projectID, userID uuid.UUID,
	name, description *string,
) (domain.ProjectWithRole, error) {
	project, err := s.repo.FindById(ctx, projectID, userID)
	if err != nil {
		return domain.ProjectWithRole{}, err
	}

	if project.Role != domain.Owner {
		return domain.ProjectWithRole{}, common.ErrProjectForbidden
	}

	return s.repo.Update(ctx, projectID, userID, name, description)
}
