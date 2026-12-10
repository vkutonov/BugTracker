package repository

import "github.com/vkutonov/BugTracker/internal/core/repository"

type TicketRepository struct {
	pool *repository.Pool
}

func NewTicketRepository(pool *repository.Pool) *TicketRepository {
	return &TicketRepository{
		pool: pool,
	}
}
