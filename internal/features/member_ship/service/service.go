package service

import (
	"context"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type JoinRequestRepository interface {
	CreateJoinRequest(ctx context.Context, joinRequest *domain.JoinRequest, code string) error
}

type JoinRequestService struct {
	repo JoinRequestRepository
}

func NewJoinRequestService(repo JoinRequestRepository) *JoinRequestService {
	return &JoinRequestService{repo: repo}
}
