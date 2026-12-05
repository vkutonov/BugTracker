package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *JoinRequestService) ListPendingRequests(
	ctx context.Context,
	projectID, userID uuid.UUID,
) ([]domain.JoinRequestWithApplicant, error) {
	role, err := s.membershipRepository.RoleInProject(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}

	if role != domain.Owner {
		return nil, common.ErrProjectForbidden
	}

	return s.joinRequestRepository.ListPendingByProject(ctx, projectID)
}
