package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type JoinRequestRepository interface {
	CreateJoinRequest(ctx context.Context, joinRequest *domain.JoinRequest, code string) error
	ListPendingByUser(ctx context.Context, userID uuid.UUID) ([]domain.JoinRequestWithProject, error)
	ListPendingByProject(ctx context.Context, projectID uuid.UUID) ([]domain.JoinRequestWithApplicant, error)
}

type MembershipRepository interface {
	RoleInProject(ctx context.Context, userID, projectID uuid.UUID) (domain.MembershipRole, error)
}

type JoinRequestService struct {
	joinRequestRepo      JoinRequestRepository
	membershipRepository MembershipRepository
}

func NewJoinRequestService(
	joinRequestRepo JoinRequestRepository,
	membershipRepository MembershipRepository,
) *JoinRequestService {
	return &JoinRequestService{
		joinRequestRepo:      joinRequestRepo,
		membershipRepository: membershipRepository,
	}
}
