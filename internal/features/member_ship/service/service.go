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
	ResolvePending(ctx context.Context, requestID, actorID uuid.UUID, status domain.JoinRequestStatus, role domain.MembershipRole) (*domain.Membership, error)
}

type MembershipRepository interface {
	RoleInProject(ctx context.Context, userID, projectID uuid.UUID) (domain.MembershipRole, error)
	ChangeMember(ctx context.Context, memberID, actorID uuid.UUID, newRole *domain.MembershipRole) (domain.MembershipWithName, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.MembershipWithName, error)
}

type JoinRequestService struct {
	joinRequestRepository JoinRequestRepository
	membershipRepository  MembershipRepository
}

func NewJoinRequestService(
	joinRequestRepository JoinRequestRepository,
	membershipRepository MembershipRepository,
) *JoinRequestService {
	return &JoinRequestService{
		joinRequestRepository: joinRequestRepository,
		membershipRepository:  membershipRepository,
	}
}
