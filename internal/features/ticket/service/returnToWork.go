package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) ReturnToRework(
	ctx context.Context,
	userID, ticketID, expectedResultID uuid.UUID,
	text string,
) (domain.TicketDetails, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return domain.TicketDetails{}, domain.TicketFieldError{
			"text": "describe what still needs to be fixed",
		}
	}

	returned, err := s.ticketRepository.ReturnToRework(ctx, userID, ticketID, expectedResultID, text)
	if err != nil {
		return domain.TicketDetails{}, err
	}
	if returned {
		return s.TicketDetails(ctx, ticketID, userID)
	}

	current, err := s.ticketRepository.Details(ctx, ticketID)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	err = s.checkTicketWriteAccess(ctx, current.ProjectID, userID)
	if errors.Is(err, common.ErrProjectNotFound) {
		return domain.TicketDetails{}, common.ErrTicketWriteForbidden
	}

	if err != nil {
		return domain.TicketDetails{}, err
	}
	return current, common.ErrTicketStateConflict
}
