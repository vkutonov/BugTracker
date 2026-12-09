package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) CreateTicket(
	ctx context.Context,
	projectID uuid.UUID,
	authorID uuid.UUID,
	input *domain.CreateTicketInput,
) (domain.Ticket, error) {
	err := s.checkTicketWriteAccess(ctx, projectID, authorID)
	if err != nil {
		return domain.Ticket{}, err
	}

	title := strings.TrimSpace(input.Title)
	desc := strings.TrimSpace(input.Description)
	steps := strings.TrimSpace(input.Steps)

	if err := validateTicketFields(title, desc, steps, input.Priority); err != nil {
		return domain.Ticket{}, err
	}

	ticket := domain.NewTicket(projectID, title, desc, steps, input.Priority, authorID)

	return s.ticketRepository.Create(ctx, projectID, authorID, ticket)
}
