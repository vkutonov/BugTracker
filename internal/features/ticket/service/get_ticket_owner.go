package service

import (
	"context"

	"github.com/google/uuid"
)

func (s *TicketService) GetAuthorTicketName(
	ctx context.Context,
	authorID uuid.UUID,
) (string, error) {
	return s.ticketRepository.GetAuthorTicketName(ctx, authorID)
}
