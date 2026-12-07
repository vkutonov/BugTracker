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

func (h *TicketHTTPHandler) Create(c *gin.Context) {
	authorId, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project id"})
		return
	}

	var req TicketRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket data"})
		return
	}

	input := domain.NewCreateTicketInput(
		req.Title,
		req.Description,
		req.Steps,
		req.Priority,
	)

	authorName, err := h.ticketService.GetAuthorTicketName(c.Request.Context(), authorId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	ticket, err := h.ticketService.CreateTicket(c.Request.Context(), projectID, authorId, input)

	switch {
	case errors.Is(err, common.ErrInvalidticketInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket data"})
		return
	case errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	case errors.Is(err, common.ErrticketWriteForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "ticket creation forbidden"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	default:
		author := AuthorResponse{ID: authorId, Name: authorName}
		response := DomainToDTO(author, ticket)
		c.JSON(http.StatusCreated, response)
	}
}
