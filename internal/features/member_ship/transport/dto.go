package transport

import (
	"time"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type SendJoinRequestResponse struct {
	ID        string                   `json:"id"`
	ProjectID string                   `json:"project_id"`
	Status    domain.JoinRequestStatus `json:"status"`
}

type SendJoinRequest struct {
	Code string `json:"code" binding:"required,max=100"`
}

type MyJoinRequestResponse struct {
	ID          string                   `json:"id"`
	ProjectID   string                   `json:"project_id"`
	ProjectCode string                   `json:"project_code"`
	ProjectName string                   `json:"project_name"`
	Status      domain.JoinRequestStatus `json:"status"`
	CreatedAt   time.Time                `json:"created_at"`
}

type PendingJoinRequestResponse struct {
	ID            string                   `json:"id"`
	UserID        string                   `json:"user_id"`
	ApplicantName string                   `json:"applicant_name"`
	Status        domain.JoinRequestStatus `json:"status"`
	CreatedAt     time.Time                `json:"created_at"`
}

type JoinRequestRole struct {
	Role domain.MembershipRole `json:"role" binding:"required,max=100"`
}
