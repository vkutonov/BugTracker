package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
	http_req "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

func (h *TicketHTTPHandler) Update(c *gin.Context) {
	ticketID, err := uuid.Parse(c.Param("ticketID"))
	if err != nil || ticketID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ticket id"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	var req UpdateticketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return
	}

	ticket, err := h.ticketService.UpdatetTicket(c.Request.Context(), userID, ticketID, domain.UpdateTicketInput(req))

	var fields domain.TicketFieldError
	switch {
	case errors.As(err, &fields):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"fields": fields})
	case errors.Is(err, common.ErrTicketWriteForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "ticket update forbidden"})
	case errors.Is(err, common.ErrTicketNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	default:
		c.JSON(http.StatusOK, toTicketDetailRepsonse(ticket))
	}
}
