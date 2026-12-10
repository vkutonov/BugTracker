package domain

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	ID            uuid.UUID
	Version       int64
	ProjectID     uuid.UUID
	Number        int
	Title         string
	Description   string
	Steps         string
	Priority      TicketPriority
	Status        TicketStatus
	AuthorId      uuid.UUID
	AssignedId    *uuid.UUID
	Deadline      *time.Time
	PlanningBasis *string
	CreatedAt     time.Time
	UpdatedAt     *time.Time
}

type TicketStatus string
type TicketPriority string

const (
	Low    TicketPriority = "Low"
	Medium TicketPriority = "Medium"
	High   TicketPriority = "High"

	Open       TicketStatus = "Open"
	InProgress TicketStatus = "InProgress"
	InReview   TicketStatus = "InReview"
	Resolved   TicketStatus = "Resolved"
)

func NewTicket(
	projectID uuid.UUID,
	title string,
	description string,
	steps string,
	priority TicketPriority,
	authorId uuid.UUID,
) *Ticket {
	return &Ticket{
		ID:          uuid.New(),
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Steps:       steps,
		Priority:    priority,
		Status:      Open,
		AuthorId:    authorId,
	}
}

func (t *Ticket) ChangeTicketStatus(status TicketStatus) {
	t.Status = status
}

type CreateTicketInput struct {
	Title       string
	Description string
	Steps       string
	Priority    TicketPriority
}

func NewCreateTicketInput(
	title string,
	desc string,
	steps string,
	priority TicketPriority,
) *CreateTicketInput {
	return &CreateTicketInput{
		Title:       title,
		Description: desc,
		Steps:       steps,
		Priority:    priority,
	}
}

type TicketWithPeople struct {
	Ticket
	AuthorName   string
	AssigneeName *string
}

type TicketDetails struct {
	TicketWithPeople
	AuthorRole *MembershipRole
}

type UpdateTicketInput struct {
	Title       string
	Description string
	Steps       string
	Priority    TicketPriority
}

type TicketFieldError map[string]string

func (TicketFieldError) Error() string {
	return "invalid ticket fields"
}
