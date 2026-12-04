package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type TicketService interface {
	GetTickets(ctx context.Context, projectID uuid.UUID, filter *string) ([]domain.Ticket, error)
	TicketDetails(ctx context.Context, ticketID uuid.UUID, projectID uuid.UUID) (domain.Ticket, error)
	CreateTicket(ctx context.Context, projectID uuid.UUID, authorID uuid.UUID, input ) (domain.Ticket, error)
	DeleteTicket(ctx context.Context, projectID uuid.UUID, ticketID uuid.UUID) error
	UpdatetTicket(ctx context.Context, projectID uuid.UUID, ticketID uuid.UUID) (domain.Ticket, error)
}

type TicketHTTPHacnler struct {
	ticketService TicketService
}

func NewTicketHTTPHandler(tckSrv TicketService) *TicketHTTPHacnler {
	return &TicketHTTPHacnler{
		ticketService: tckSrv,
	}
}
