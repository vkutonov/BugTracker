package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) GetTickets(
	ctx context.Context,
	projectID uuid.UUID,
	userID uuid.UUID,
	priority, assignee *string,
	limit, offset *int,
) ([]domain.Ticket, error) {
	_, err := s.getProject.GetProject(ctx, projectID, userID)
	if err != nil {
		return []domain.Ticket{}, err
	}

	return s.ticketRepository.GetTickets(ctx, projectID, (*domain.TicketPriority)(priority))
}
