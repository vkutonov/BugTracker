package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_req "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить тикет с историей исправлений
// @Tags Tickets
// @Produce json
// @Security BearerAuth
// @Param ticketID path string true "UUID тикета"
// @Success 200 {object} TicketHistoryResponse
// @Failure 400 {object} map[string]string "Некорректный запрос"
// @Failure 401 {object} map[string]string "Требуется авторизация"
// @Failure 404 {object} map[string]string "Ресурс не найден или недоступен"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /tickets/{ticketID} [get]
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

	ticket, err := h.ticketService.TicketDetailsWithHistory(
		c.Request.Context(), ticketID, userID,
	)
	switch {
	case errors.Is(err, common.ErrProjectNotFound), errors.Is(err, common.ErrTicketNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	default:
		c.JSON(http.StatusOK, toTicketHistoryResponse(ticket))
	}
}
