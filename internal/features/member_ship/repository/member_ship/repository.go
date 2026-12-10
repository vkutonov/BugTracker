package repository

import "github.com/vkutonov/BugTracker/internal/core/repository"

type MembershipRepository struct {
	pool *repository.Pool
}

func NewMembershipRepository(pool *repository.Pool) *MembershipRepository {
	return &MembershipRepository{pool: pool}
}
