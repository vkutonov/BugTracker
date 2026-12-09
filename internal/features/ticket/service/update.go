package service

import (
	"context"
	"strings"
	"unicode/utf8"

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
	if err != nil {
		return domain.TicketDetails{}, err
	}

	if project.Role != domain.Owner && ticket.AuthorId != userID {
		return domain.TicketDetails{}, common.ErrTicketWriteForbidden
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Steps = strings.TrimSpace(input.Steps)

	fields := make(domain.TicketFieldError)
	for _, field := range []struct {
		name  string
		value string
		max   int
	}{
		{"title", input.Title, 200},
		{"description", input.Description, 5000},
		{"steps", input.Steps, 5000},
	} {
		switch {
		case field.value == "":
			fields[field.name] = "field is required"
		case utf8.RuneCountInString(field.value) > field.max:
			fields[field.name] = "field is too long"
		}
	}

	switch input.Priority {
	case domain.Low, domain.Medium, domain.High:
	default:
		fields["priority"] = "choose Low, Mediom or High"
	}

	if len(fields) > 0 {
		return domain.TicketDetails{}, fields
	}

	return s.ticketRepository.UpdatetTicket(ctx, userID, ticketID, input)

}
