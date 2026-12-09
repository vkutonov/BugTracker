package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_req "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Удалить тикет
// @Tags Tickets
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта"
// @Param ticketID path string true "UUID тикета"
// @Success 204 "Тикет удалён"
// @Failure 400 {object} map[string]string "Некорректный запрос"
// @Failure 401 {object} map[string]string "Требуется авторизация"
// @Failure 403 {object} map[string]string "Недостаточно прав"
// @Failure 404 {object} map[string]string "Ресурс не найден или недоступен"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /projects/{id}/tickets/{ticketID} [delete]
func (h *TicketHTTPHandler) DeleteTicket(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project id"})
		return
	}

	ticketID, err := uuid.Parse(c.Param("ticketID"))
	if err != nil || ticketID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ticket id"})
		return
	}

	userID, ok := http_req.CurrentUserID(c)
	if !ok {
		return
	}

	err = h.ticketService.DeleteTicket(c.Request.Context(), projectID, ticketID, userID)

	switch {
	case errors.Is(err, common.ErrTicketWriteForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "ticket deletion forbidden"})
	case errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	case errors.Is(err, common.ErrTicketNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	default:
		c.Status(http.StatusNoContent)
	}
}
