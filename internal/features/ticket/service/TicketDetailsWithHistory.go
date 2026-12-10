package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) TicketDetailsWithHistory(
	ctx context.Context,
	ticketID, userID uuid.UUID,
) (domain.TicketDetailsWithHistory, error) {
	ticket, err := s.TicketDetails(ctx, ticketID, userID)
	if err != nil {
		return domain.TicketDetailsWithHistory{}, err
	}

	attempts, err := s.ticketRepository.ListFixAttempts(ctx, ticketID)
	if err != nil {
		return domain.TicketDetailsWithHistory{}, err
	}
	return domain.TicketDetailsWithHistory{
		TicketDetails: ticket,
		Attempts:      attempts,
	}, nil
}
