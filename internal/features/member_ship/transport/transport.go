package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type MembershipService interface {
	SendRequest(ctx context.Context, userID uuid.UUID, code string) (*domain.JoinRequest, error)
	ListMyRequests(ctx context.Context, userID uuid.UUID) ([]domain.JoinRequestWithProject, error)
	ListPendingRequests(ctx context.Context, projectID, userID uuid.UUID) ([]domain.JoinRequestWithApplicant, error)
	ApproveRequest(ctx context.Context, requestID, userID uuid.UUID, role domain.MembershipRole) (*domain.Membership, error)
	CancelRequest(ctx context.Context, requestID, userID uuid.UUID) error
	RejectRequest(ctx context.Context, requestID, userID uuid.UUID) error
	ListMembers(ctx context.Context, projectID, userID uuid.UUID) ([]domain.MembershipWithName, error)
	RemoveMember(ctx context.Context, memberID, userID uuid.UUID) error
	ChangeMemberRole(ctx context.Context, memberID, actorID uuid.UUID, role domain.MembershipRole) (domain.MembershipWithName, error)
}

type MembershipHttpHandler struct {
	membershipService MembershipService
}

func NewMembershipHttpHandler(membershipService MembershipService) *MembershipHttpHandler {
	return &MembershipHttpHandler{membershipService: membershipService}
}
