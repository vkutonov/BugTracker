package transport

import (
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

type TicketRequest struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Steps       string                `json:"steps"`
	Priority    domain.TicketPriority `json:"priority"`
}

type UserResponse struct {
	ID   uuid.UUID              `json:"id"`
	Name string                 `json:"name"`
	Role *domain.MembershipRole `json:"role,omitempty"`
}

func NewAuthorResponse(id uuid.UUID, name string) *UserResponse {
	return &UserResponse{
		ID:   id,
		Name: name,
	}
}

type TicketDetailResponse struct {
	ID            uuid.UUID             `json:"id"`
	Version       int64                 `json:"version"`
	ProjectID     uuid.UUID             `json:"project_id"`
	Author        UserResponse          `json:"author"`
	Assignee      *UserResponse         `json:"assignee,omitempty"`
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

func DomainToDTO(author UserResponse, ticket domain.Ticket) *TicketDetailResponse {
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

type TicketListItemResponse struct {
	ID       uuid.UUID             `json:"id"`
	Number   int                   `json:"number"`
	Title    string                `json:"title"`
	Priority domain.TicketPriority `json:"priority"`
	Status   domain.TicketStatus   `json:"status"`
	Author   UserResponse          `json:"author"`
	Assignee *UserResponse         `json:"assignee,omitempty"`
	Deadline *time.Time            `json:"deadline,omitempty"`
}

func DomainToReponseTickets(tickets []domain.TicketWithPeople) []TicketListItemResponse {
	response := make([]TicketListItemResponse, 0, len(tickets))

	for _, ticket := range tickets {
		item := TicketListItemResponse{
			ID:       ticket.ID,
			Number:   ticket.Number,
			Title:    ticket.Title,
			Priority: ticket.Priority,
			Status:   ticket.Status,
			Author:   UserResponse{ID: ticket.AuthorId, Name: ticket.AuthorName},
			Deadline: ticket.Deadline,
		}

		if ticket.AssignedId != nil && ticket.AssigneeName != nil {
			item.Assignee = &UserResponse{
				ID:   *ticket.AssignedId,
				Name: *ticket.AssigneeName,
			}
		}
		response = append(response, item)
	}

	return response
}

type UpdateticketRequest struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Steps       string                `json:"steps"`
	Priority    domain.TicketPriority `json:"priority"`
}

func toTicketDetailRepsonse(ticket domain.TicketDetails) *TicketDetailResponse {
	author := UserResponse{
		ID:   ticket.AuthorId,
		Name: ticket.AuthorName,
		Role: ticket.AuthorRole,
	}

	response := DomainToDTO(author, ticket.Ticket)

	if ticket.AssignedId != nil && ticket.AssigneeName != nil {
		response.Assignee = &UserResponse{
			ID:   *ticket.AssignedId,
			Name: *ticket.AssigneeName,
		}
	}

	return response
}

type TakeTicketRequest struct {
	Deadline      string `json:"deadline"`
	PlanningBasis string `json:"planning_basis"`
}

type SubmitedFixResultRequest struct {
	Desc    string   `json:"description"`
	Release string   `json:"release"`
	Links   []string `json:"links"`
}

type FixResultResponse struct {
	ID         uuid.UUID `json:"id"`
	TicketID   uuid.UUID `json:"ticket_id"`
	Attemp     int       `json:"attempt"`
	Desc       string    `json:"description"`
	Release    string    `json:"release"`
	Links      []string  `json:"links"`
	AuthorID   uuid.UUID `json:"author_id"`
	SubmitedAt time.Time `json:"submitted_at"`
}

type TicketHistoryResponse struct {
	*TicketDetailResponse
	Attempts []TicketAttemptResponse `json:"attempts"`
}

type TicketAttemptResponse struct {
	ID          uuid.UUID              `json:"id"`
	Attempt     int                    `json:"attempt"`
	Description string                 `json:"description"`
	Links       []string               `json:"links"`
	Release     string                 `json:"release"`
	Author      UserResponse           `json:"author"`
	SubmittedAt time.Time              `json:"submitted_at"`
	Review      *AttemptReviewResponse `json:"review"`
}

type AttemptReviewResponse struct {
	Kind       string    `json:"kind"`
	Text       *string   `json:"text"`
	AuthorName string    `json:"author_name"`
	CreatedAt  time.Time `json:"created_at"`
}

func toTicketHistoryResponse(ticket domain.TicketDetailsWithHistory) TicketHistoryResponse {
	response := TicketHistoryResponse{
		TicketDetailResponse: toTicketDetailRepsonse(ticket.TicketDetails),
		Attempts:             make([]TicketAttemptResponse, 0, len(ticket.Attempts)),
	}

	for _, item := range ticket.Attempts {
		attempt := TicketAttemptResponse{
			ID:          item.ID,
			Attempt:     item.Attempt,
			Description: item.Description,
			Links:       item.Links,
			Release:     item.Release,
			Author:      UserResponse{ID: item.AuthorID, Name: item.AuthoName},
			SubmittedAt: item.SubmittedAt,
		}

		if item.Review != nil {
			attempt.Review = &AttemptReviewResponse{
				Kind:       item.Review.Kind,
				Text:       item.Review.Text,
				AuthorName: item.Review.AuthorName,
				CreatedAt:  item.Review.CreatedAt,
			}
		}

		response.Attempts = append(response.Attempts, attempt)
	}

	return response
}
