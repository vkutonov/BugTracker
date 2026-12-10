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
	priority *domain.TicketPriority,
	assigneeID *uuid.UUID,
) ([]domain.TicketWithPeople, error) {
	_, err := s.getProject.GetProject(ctx, projectID, userID)
	if err != nil {
		return []domain.TicketWithPeople{}, err
	}

	return s.ticketRepository.GetTickets(ctx, projectID, priority, assigneeID)
}
