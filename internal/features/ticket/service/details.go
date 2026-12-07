package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) TicketDetails(
	ctx context.Context,
	ticketID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) (domain.Ticket, error) {

	_, err := s.getProject.GetProject(ctx, projectID, userID)
	if err != nil {
		return domain.Ticket{}, err
	}

	return s.ticketRepository.Details(ctx, projectID, ticketID)
}
