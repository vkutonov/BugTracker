package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) TicketDetails(
	ctx context.Context,
	ticketID uuid.UUID,
	projectID uuid.UUID,
) (domain.Ticket, error)
