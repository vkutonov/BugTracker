package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *JoinRequestService) ListMembers(
	ctx context.Context, projectID, userID uuid.UUID,
) ([]domain.MembershipWithName, error) {
	if _, err := s.membershipRepository.RoleInProject(ctx, userID, projectID); err != nil {
		return nil, err
	}
	return s.membershipRepository.ListByProject(ctx, projectID)
}

func (s *JoinRequestService) ChangeMemberRole(
	ctx context.Context,
	memberID, actorID uuid.UUID,
	role domain.MembershipRole,
) (domain.MembershipWithName, error) {
	if role != domain.Developer && role != domain.Tester {
		return domain.MembershipWithName{}, common.ErrInvalidMembershipRole
	}
	return s.membershipRepository.ChangeMember(ctx, memberID, actorID, &role)
}

func (s *JoinRequestService) RemoveMember(
	ctx context.Context, memberID, userID uuid.UUID,
) error {
	_, err := s.membershipRepository.ChangeMember(ctx, memberID, userID, nil)
	return err
}
