package repository

import (
	"context"

	"github.com/google/uuid"
)

func (r *TicketRepository) DeleteTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
) error
