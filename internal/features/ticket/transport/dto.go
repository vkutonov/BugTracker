package transport

import (
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type TicketRequest struct {
	Title       string                `json:"title" binding:"required,max=200"`
	Description string                `json:"description" binding:"max=5000"`
	Steps       string                `json:"steps" binding:"max=5000"`
	Priority    domain.TicketPriority `json:"priority" binding:"required"`
}

type AuthorResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func NewAuthorResponse(id uuid.UUID, name string) *AuthorResponse {
	return &AuthorResponse{
		ID:   id,
		Name: name,
	}
}

type TicketDetailResponse struct {
	ID            uuid.UUID             `json:"id"`
	Version       int64                 `json:"version"`
	ProjectID     uuid.UUID             `json:"project_id"`
	Author        AuthorResponse        `json:"author"`
	Number        int                   `json:"number"`
	Title         string                `json:"title"`
	Desc          string                `json:"description"`
	Steps         string                `json:"steps"`
	Priority      domain.TicketPriority `json:"priority"`
	Status        domain.TicketStatus   `json:"status"`
	AssignedId    *uuid.UUID            `json:"assigned_id"`
	Deadline      *time.Time            `json:"deadline"`
	PlanningBasis *string               `json:"planning_basis"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     *time.Time            `json:"updated_at"`
}
type GetTicketsResponse struct {
	ID         uuid.UUID             `json:"id"`
	Number     int                   `json:"number"`
	Title      string                `json:"title"`
	Priority   domain.TicketPriority `json:"priority"`
	Status     domain.TicketStatus   `json:"status"`
	AssignedID *uuid.UUID            `json:"assignee,omitempty"`
	Author     AuthorResponse        `json:"author"`
	Deadline   time.Time             `json:"deadline,omitempty"`
}

func DomainToDTO(author AuthorResponse, ticket domain.Ticket) *TicketDetailResponse {
	return &TicketDetailResponse{
		ID:            ticket.ID,
		Version:       ticket.Version,
		ProjectID:     ticket.ProjectID,
		Author:        author,
		Number:        ticket.Number,
		Title:         ticket.Title,
		Desc:          ticket.Description,
		Steps:         ticket.Steps,
		Priority:      ticket.Priority,
		Status:        ticket.Status,
		AssignedId:    ticket.AssignedId,
		Deadline:      ticket.Deadline,
		PlanningBasis: ticket.PlanningBasis,
		CreatedAt:     ticket.CreatedAt,
		UpdatedAt:     ticket.UpdatedAt,
	}
}
