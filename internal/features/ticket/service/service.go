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
	DeleteTicket(ctx context.Context, projectID, ticketID, userID uuid.UUID) error
	UpdatetTicket(ctx context.Context, userID, ticketID uuid.UUID, input domain.UpdateTicketInput) (domain.TicketDetails, error)
	GetAuthorTicketName(ctx context.Context, authorID uuid.UUID) (string, error)
	TakeIfOpen(ctx context.Context, userID, ticketID uuid.UUID, deadline time.Time, planningBasis string) (bool, error)
	UpdateDeadline(ctx context.Context, userID, ticketID uuid.UUID, deadline time.Time) (bool, error)
	SubmitFixResult(ctx context.Context, result *domain.FixResult) (bool, error)
	ConfirmFix(ctx context.Context, userID, ticketID, expectedResultID uuid.UUID, comment *string) (bool, error)
	ReturnToRework(ctx context.Context, userID, ticketID, expectedResultID uuid.UUID, text string) (bool, error)
	ListFixAttempts(ctx context.Context, ticketID uuid.UUID) ([]domain.TicketAttempt, error)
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
