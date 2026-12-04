package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

func (h *TicketHTTPHacnler) Create(c *gin.Context) {
	authorId, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project id"})
		return
	}

	var req CreateTicketRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket data"})
	}

	input := domain.NewCreateTicketInput(
		req.Title,
		req.Description,
		req.Steps,
		req.Priority,
	)

	ticket, err := h.ticketService.CreateTicket(c.Request.Context(), projectID, authorId, input)

	switch {
	case errors.Is(err, common.ErrInvalidticketInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket data"})
	case errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	default:
		c.JSON(http.StatusCreated, gin.H{
			"number":      ticket.Number,
			"title":       ticket.Title,
			"description": ticket.Description,
			"steps":       ticket.Steps,
			"priority":    ticket.Priority,
			"status":      ticket.Status,
			"created_at":  ticket.CreatedAt,
		})
	}
}
