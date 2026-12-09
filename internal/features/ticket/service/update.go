package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) UpdatetTicket(
	ctx context.Context,
	userID, ticketID uuid.UUID,
	input domain.UpdateTicketInput,
) (domain.TicketDetails, error) {
	ticket, err := s.ticketRepository.Details(ctx, ticketID)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	project, err := s.getProject.GetProject(ctx, ticket.ProjectID, userID)

	if errors.Is(err, common.ErrProjectNotFound) {
		return domain.TicketDetails{}, common.ErrTicketWriteForbidden
	}
	if err != nil {
		return domain.TicketDetails{}, err
	}

	if project.Role != domain.Owner && ticket.AuthorId != userID {
		return domain.TicketDetails{}, common.ErrTicketWriteForbidden
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Steps = strings.TrimSpace(input.Steps)

	if err := validateTicketFields(input.Title, input.Description, input.Steps, input.Priority); err != nil {
		return domain.TicketDetails{}, err
	}

	return s.ticketRepository.UpdatetTicket(ctx, userID, ticketID, input)

}
