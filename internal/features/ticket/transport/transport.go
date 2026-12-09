package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type TicketService interface {
	GetTickets(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, priority *domain.TicketPriority, assignee *uuid.UUID) ([]domain.TicketWithPeople, error)
	TicketDetails(ctx context.Context, ticketID uuid.UUID, userID uuid.UUID) (domain.TicketDetails, error)
	CreateTicket(ctx context.Context, projectID uuid.UUID, authorID uuid.UUID, ticket *domain.CreateTicketInput) (domain.Ticket, error)
	DeleteTicket(ctx context.Context, projectID uuid.UUID, ticketID uuid.UUID, userID uuid.UUID) error
	UpdatetTicket(ctx context.Context, userID, ticketID uuid.UUID, input domain.UpdateTicketInput) (domain.TicketDetails, error)
	GetAuthorTicketName(ctx context.Context, authorID uuid.UUID) (string, error)
	TakeTicket(ctx context.Context, userID, ticketID uuid.UUID, deadlineRaw, planningBasis string) (domain.TicketDetails, error)
}

type TicketHTTPHandler struct {
	ticketService TicketService
}

func NewTicketHTTPHandler(tckSrv TicketService) *TicketHTTPHandler {
	return &TicketHTTPHandler{
		ticketService: tckSrv,
	}
}
