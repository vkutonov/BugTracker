package repository

import "github.com/vkutonov/BugTracker/internal/core/repository"

type JoinRequestRepository struct {
	pool *repository.Pool
}

func NewJoinRequestRepository(pool *repository.Pool) *JoinRequestRepository {
	return &JoinRequestRepository{pool: pool}
}
