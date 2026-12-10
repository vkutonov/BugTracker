package service

import (
	"context"

	"github.com/google/uuid"
)

func (s *TicketService) DeleteTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
	userID uuid.UUID,
) error {
	err := s.checkTicketWriteAccess(ctx, projectID, userID)
	if err != nil {
		return err
	}
	return s.ticketRepository.DeleteTicket(ctx, projectID, ticketID, userID)
}
