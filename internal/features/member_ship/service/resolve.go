package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *JoinRequestService) CancelRequest(ctx context.Context, requestID, userID uuid.UUID) error {
	_, err := s.joinRequestRepository.ResolvePending(ctx, requestID, userID, domain.JoinRequestCancelled, "")
	return err
}

func (s *JoinRequestService) RejectRequest(ctx context.Context, requestID, userID uuid.UUID) error {
	_, err := s.joinRequestRepository.ResolvePending(ctx, requestID, userID, domain.JoinRequestRejected, "")
	return err
}

func (s *JoinRequestService) ApproveRequest(
	ctx context.Context,
	requestID, userID uuid.UUID,
	role domain.MembershipRole,
) (*domain.Membership, error) {
	if role != domain.Developer && role != domain.Tester {
		return nil, common.ErrInvalidMembershipRole
	}

	return s.joinRequestRepository.ResolvePending(ctx, requestID, userID, domain.JoinRequestApproved, role)
}
