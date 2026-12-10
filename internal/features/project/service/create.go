package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *ProjectService) CreateProject(
	ctx context.Context,
	userID uuid.UUID,
	code string,
	name string,
	description *string,
) (*domain.ProjectWithRole, error) {
	project := domain.NewProject(strings.ToUpper(code), name, description)
	owner := domain.NewMembership(userID, project.ID, domain.Owner)

	if err := s.repo.CreateProject(ctx, project, owner); err != nil {
		return nil, err
	}

	return &domain.ProjectWithRole{Project: *project, Role: owner.Role}, nil
}
