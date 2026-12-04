package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type ProjectService interface {
	CreateProject(ctx context.Context, userID uuid.UUID, code, name string, description *string) (*domain.ProjectWithRole, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ProjectWithRole, error)
	GetProject(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (domain.ProjectWithRole, error)
	Update(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, name, description *string) (domain.ProjectWithRole, error)
	Delete(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error
}

type ProjectHTTPHandler struct {
	projectService ProjectService
}

func NewProjectHttpHandler(projectService ProjectService) *ProjectHTTPHandler {
	return &ProjectHTTPHandler{
		projectService: projectService,
	}
}
