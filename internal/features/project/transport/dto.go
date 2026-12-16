package transport

import (
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type createRequest struct {
	Code        string `json:"code" binding:"required,min=3,max=10"`
	Name        string `json:"name" binding:"required,max=100"`
	Description string `json:"description" binding:"required,max=1000"`
}

type projectResponse struct {
	ID          uuid.UUID             `json:"id"`
	Code        string                `json:"code"`
	Name        string                `json:"name"`
	Description *string               `json:"description"`
	Role        domain.MembershipRole `json:"role"`
	CreatedAt   time.Time             `json:"created_at"`
}

type updateProjectRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=100"`
	Description *string `json:"description" binding:"omitempty,max=1000"`
}

func toResponse(project domain.ProjectWithRole) projectResponse {
	return projectResponse{
		ID:          project.ID,
		Code:        project.Code,
		Name:        project.Name,
		Description: project.Description,
		Role:        project.Role,
		CreatedAt:   project.CreatedAt.UTC(),
	}
}
