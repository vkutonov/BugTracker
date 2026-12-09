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

// @Summary Получить список тикетов проекта
// @Tags Tickets
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта"
// @Param priority query string false "Приоритет" Enums(Low, Medium, High)
// @Param assignee query string false "UUID исполнителя"
// @Success 200 {array} TicketListItemResponse
// @Failure 400 {object} map[string]string "Некорректный запрос"
// @Failure 401 {object} map[string]string "Требуется авторизация"
// @Failure 404 {object} map[string]string "Ресурс не найден или недоступен"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /projects/{id}/tickets [get]
func (h *TicketHTTPHandler) GetTickets(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project id"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	var priority *domain.TicketPriority
	if raw := c.Query("priority"); raw != "" {
		val := domain.TicketPriority(raw)
		switch val {
		case domain.Low, domain.Medium, domain.High:
			priority = &val
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid proority"})
			return
		}
	}

	var assigneeID *uuid.UUID
	if raw := c.Query("assignee"); raw != "" {
		val, err := uuid.Parse(raw)
		if err != nil || val == uuid.Nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid assginee id"})
			return
		}
		assigneeID = &val
	}

	tickets, err := h.ticketService.GetTickets(c.Request.Context(), projectID, userID, priority, assigneeID)

	switch {
	case errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	default:
		c.JSON(http.StatusOK, DomainToReponseTickets(tickets))
	}
}
