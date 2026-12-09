package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) ConfirmFix(
	ctx context.Context,
	userID, ticketID, expectedResultID uuid.UUID,
	comment *string,
) (domain.TicketDetails, error) {
	if comment != nil {
		value := strings.TrimSpace(*comment)
		if utf8.RuneCountInString(value) > 255 {
			return domain.TicketDetails{}, domain.TicketFieldError{
				"comment": "use at most 255 characters",
			}
		}
		comment = nil
		if value != "" {
			comment = &value
		}
	}

	confirmed, err := s.ticketRepository.ConfirmFix(ctx, userID, ticketID, expectedResultID, comment)
	if err != nil {
		return domain.TicketDetails{}, err
	}
	if confirmed {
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
