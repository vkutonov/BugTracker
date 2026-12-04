package transport

import "github.com/vkutonov/BugTracker/internal/core/domain"

type SendJoinRequestResponse struct {
	ID        string                   `json:"id"`
	ProjectID string                   `json:"project_id"`
	Status    domain.JoinRequestStatus `json:"status"`
}

type SendJoinRequest struct {
	Code string `json:"code" binding:"required,max=100"`
}
