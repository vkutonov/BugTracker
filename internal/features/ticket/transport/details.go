package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_req "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить тикет
// @Tags Tickets
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта"
// @Param ticketID path string true "UUID тикета"
// @Success 200 {object} TicketDetailResponse
// @Failure 400 {object} map[string]string "Неккоректный запрос"
// @Failure 401 {object} map[string]string "необходимо авторизироваться"
// @Failure 404 {object} map[string]string "Проект или Тикет не найден"
// @Router /projects/{id}/tickets/{ticketID} [get]
func (h *TicketHTTPHandler) Details(c *gin.Context) {
	ticketID, err := uuid.Parse(c.Param("ticketID"))
	if err != nil || ticketID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "get ticket id from path"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	ticket, err := h.ticketService.TicketDetails(c.Request.Context(), ticketID, userID)
	switch {
	case errors.Is(err, common.ErrProjectNotFound), errors.Is(err, common.ErrTicketNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	default:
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

		c.JSON(http.StatusOK, response)
	}
}
