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

type UpdateDadlineRequest struct {
	Deadline string `json:"deadline"`
}

// @Summary Изменить срок тикета
// @Tags Tickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param ticketID path string true "UUID тикета"
// @Param body body UpdateDadlineRequest true "Данные запроса"
// @Success 200 {object} TicketDetailResponse
// @Failure 400 {object} map[string]string "Некорректный запрос"
// @Failure 401 {object} map[string]string "Требуется авторизация"
// @Failure 403 {object} map[string]string "Недостаточно прав"
// @Failure 404 {object} map[string]string "Ресурс не найден или недоступен"
// @Failure 409 {object} object{error=string,ticket=TicketDetailResponse} "Конфликт состояния"
// @Failure 422 {object} object{fields=map[string]string} "Ошибки полей"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /tickets/{ticketID}/deadline [patch]
func (h *TicketHTTPHandler) UpdateDeadline(c *gin.Context) {
	ticketID, err := uuid.Parse(c.Param("ticketID"))
	if err != nil || ticketID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ticket id"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	var req UpdateDadlineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ticket, err := h.ticketService.UpdateDeadline(c.Request.Context(), userID, ticketID, req.Deadline)

	var fields domain.TicketFieldError

	switch {
	case errors.As(err, &fields):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"fields": fields})
	case errors.Is(err, common.ErrTicketWriteForbidden), errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusForbidden, gin.H{"error": "deadline update forbidden"})
	case errors.Is(err, common.ErrTicketNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	case errors.Is(err, common.ErrTicketStateConflict):
		c.JSON(http.StatusConflict, gin.H{
			"error":  "dedline can only be changed for tickets in progress or in review",
			"ticket": toTicketDetailRepsonse(ticket),
		})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	default:
		c.JSON(http.StatusOK, toTicketDetailRepsonse(ticket))
	}
}
