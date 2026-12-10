package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *JoinRequestService) ListMyRequests(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.JoinRequestWithProject, error) {
	return s.joinRequestRepository.ListPendingByUser(ctx, userID)
}
