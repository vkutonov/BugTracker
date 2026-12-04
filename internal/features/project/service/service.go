package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type ProjectRepository interface {
	CreateProject(ctx context.Context, project *domain.Project, owner *domain.Membership) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ProjectWithRole, error)
	FindById(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (domain.ProjectWithRole, error)
	Update(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, name, description *string) (domain.ProjectWithRole, error)
	Delete(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error
}

type ProjectService struct {
	repo ProjectRepository
}

func NewProjectService(repo ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}
