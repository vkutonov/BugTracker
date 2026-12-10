package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) TakeTicket(
	ctx context.Context,
	userID, ticketID uuid.UUID,
	deadlineRaw, planningBasis string,
) (domain.TicketDetails, error) {
	ticket, err := s.ticketRepository.Details(ctx, ticketID)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	projectID := ticket.ProjectID

	if err := s.checkTicketTake(ctx, projectID, userID); err != nil {
		return domain.TicketDetails{}, err
	}

	deadline, basis, err := validateTakeTicket(deadlineRaw, planningBasis, time.Now().UTC())
	if err != nil {
		return domain.TicketDetails{}, err
	}

	taken, err := s.ticketRepository.TakeIfOpen(ctx, userID, ticketID, deadline, basis)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	current, err := s.ticketRepository.Details(ctx, ticketID)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	if !taken {
		if err := s.checkTicketTake(ctx, current.ProjectID, userID); err != nil {
			return domain.TicketDetails{}, err
		}
		return current, common.ErrTicketStateConflict
	}

	return current, nil

}
