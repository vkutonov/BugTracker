package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type TicketRepository interface {
	GetTickets(ctx context.Context, projectID uuid.UUID, priority *domain.TicketPriority, assigneeID *uuid.UUID) ([]domain.TicketWithPeople, error)
	Details(ctx context.Context, ticketID uuid.UUID) (domain.TicketDetails, error)
	Create(ctx context.Context, projectID uuid.UUID, authorID uuid.UUID, ticket *domain.Ticket) (domain.Ticket, error)
	DeleteTicket(ctx context.Context, projectID uuid.UUID, ticketID uuid.UUID) error
	UpdatetTicket(ctx context.Context, userID, ticketID uuid.UUID, input domain.UpdateTicketInput) (domain.TicketDetails, error)
	GetAuthorTicketName(ctx context.Context, authorID uuid.UUID) (string, error)
	TakeIfOpen(ctx context.Context, userID, ticketID uuid.UUID, deadline time.Time, planningBasis string) (bool, error)
}

type GetProject interface {
	GetProject(ctx context.Context, projectID uuid.UUID, authorID uuid.UUID) (domain.ProjectWithRole, error)
}

type TicketService struct {
	ticketRepository TicketRepository
	getProject       GetProject
}

func NewTicketService(tckRepo TicketRepository, getProject GetProject) *TicketService {
	return &TicketService{
		ticketRepository: tckRepo,
		getProject:       getProject,
	}
}
