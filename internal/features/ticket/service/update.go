package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) UpdatetTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
) (domain.Ticket, error) {
	return domain.Ticket{}, nil
}
