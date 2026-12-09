package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) TicketDetails(
	ctx context.Context,
	ticketID uuid.UUID,
	userID uuid.UUID,
) (domain.TicketDetails, error) {

	ticket, err := s.ticketRepository.Details(ctx, ticketID)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	if _, err := s.getProject.GetProject(ctx, ticket.ProjectID, userID); err != nil {
		return domain.TicketDetails{}, err
	}

	return ticket, nil
}
