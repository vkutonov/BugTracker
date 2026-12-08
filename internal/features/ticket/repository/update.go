package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) UpdatetTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
) (domain.Ticket, error) {
	return domain.Ticket{}, nil
}
