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

func (h *TicketHTTPHandler) Take(c *gin.Context) {
	ticketID, err := uuid.Parse(c.Param("ticketID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ticket id"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	var req TakeTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ticket, err := h.ticketService.TakeTicket(c.Request.Context(), userID, ticketID, req.Deadline, req.PlanningBasis)

	var fields domain.TicketFieldError

	switch {
	case errors.As(err, &fields):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"fields": fields})
	case errors.Is(err, common.ErrTicketTakeForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "ticket take forbidden"})
	case errors.Is(err, common.ErrTicketNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket nit found"})
	case errors.Is(err, common.ErrTicketStateConflict):
		c.JSON(http.StatusConflict, gin.H{
			"error":  "ticket is no longer open",
			"ticket": toTicketDetailRepsonse(ticket),
		})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	default:
		c.JSON(http.StatusOK, toTicketDetailRepsonse(ticket))
	}
}
