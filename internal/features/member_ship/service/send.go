package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *JoinRequestService) SendRequest(ctx context.Context, userID uuid.UUID, code string) (*domain.JoinRequest, error) {
	code = strings.ToUpper(strings.TrimSpace(code))

	joinRequest := domain.NewJoinRequest(userID, uuid.Nil, domain.JoinRequestPending, nil, nil)

	err := s.joinRequestRepository.CreateJoinRequest(ctx, joinRequest, code)
	if err != nil {
		return &domain.JoinRequest{}, err
	}

	return joinRequest, nil

}
