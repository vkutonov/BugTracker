package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) GetTickets(
	ctx context.Context,
	projectID uuid.UUID,
	priority domain.TicketPriority,
	assigneeID uuid.UUID,
	limit, offset *int,
) ([]domain.Ticket, error)
