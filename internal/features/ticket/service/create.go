package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) CreateTicket(
	ctx context.Context,
	projectID uuid.UUID,
	authorID uuid.UUID,
	input *domain.CreateTicketInput,
) (domain.Ticket, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return domain.Ticket{}, common.ErrInvalidticketInput
	}

	switch input.Priority {
	case domain.Low, domain.Medium, domain.High:
	default:
		return domain.Ticket{}, common.ErrInvalidticketInput
	}

	if _, err := s.getProject.GetProject(ctx, projectID, authorID); err != nil {
		return domain.Ticket{}, err
	}

	ticket := domain.NewTicket(
		projectID,
		title,
		input.Description,
		input.Steps,
		input.Priority,
		authorID,
	)

	return s.ticketRepository.Create(ctx, projectID, authorID, ticket)
}
