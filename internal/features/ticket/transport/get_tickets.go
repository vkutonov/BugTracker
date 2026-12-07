package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_req "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

func (h *TicketHTTPHandler) GetTickets(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project id"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	priority := c.Query("priority")

	assigneeID := c.Query("assignee")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid assignee id"})
		return
	}

	tickets, err := h.ticketService.GetTickets(c.Request.Context(), projectID, userID, &priority, &assigneeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error":"Internal server error"})
		return
	}

	
}
