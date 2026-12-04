package service

import (
	"context"

	"github.com/google/uuid"
)

func (s *TicketService) DeleteTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
) error
