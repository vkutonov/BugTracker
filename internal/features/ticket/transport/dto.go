package transport

import "github.com/vkutonov/BugTracker/internal/core/domain"

type CreateTicketRequest struct {
	Title       string                `json:"title" binding:"required,max=200"`
	Description string                `json:"description" binding:"max=5000"`
	Steps       string                `json:"steps" binding:"max=5000"`
	Priority    domain.TicketPriority `json:"priority" binding:"required"`
}
