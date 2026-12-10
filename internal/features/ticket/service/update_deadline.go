package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) UpdateDeadline(
	ctx context.Context,
	userID, ticketID uuid.UUID,
	deadline string,
) (domain.TicketDetails, error) {
	daedline, message := validateDeadline(deadline, time.Now().UTC())
	if message != "" {
		return domain.TicketDetails{}, domain.TicketFieldError{"deadline": message}
	}

	updated, err := s.ticketRepository.UpdateDeadline(ctx, userID, ticketID, daedline)
	if err != nil {
		return domain.TicketDetails{}, err
	}
	if updated {
		return s.TicketDetails(ctx, ticketID, userID)
	}

	current, err := s.ticketRepository.Details(ctx, ticketID)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	project, err := s.getProject.GetProject(ctx, current.ProjectID, userID)
	if errors.Is(err, common.ErrProjectNotFound) {
		return domain.TicketDetails{}, common.ErrTicketWriteForbidden
	}

	if err != nil {
		return domain.TicketDetails{}, err
	}

	isAssingee := current.AssignedId != nil && *current.AssignedId == userID

	if project.Role != domain.Owner && !isAssingee {
		return domain.TicketDetails{}, common.ErrTicketWriteForbidden
	}

	return current, common.ErrTicketStateConflict

}
