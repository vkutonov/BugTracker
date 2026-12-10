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

// @Summary Создать тикет
// @Tags Tickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта"
// @Param body body TicketRequest true "Данные запроса"
// @Success 201 {object} TicketDetailResponse
// @Failure 400 {object} map[string]string "Некорректный запрос"
// @Failure 401 {object} map[string]string "Требуется авторизация"
// @Failure 403 {object} map[string]string "Недостаточно прав"
// @Failure 404 {object} map[string]string "Ресурс не найден или недоступен"
// @Failure 422 {object} object{fields=map[string]string} "Ошибки полей"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /projects/{id}/tickets [post]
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

	var fields domain.TicketFieldError

	switch {
	case errors.As(err, &fields):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"fields": fields})
		return
	case errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	case errors.Is(err, common.ErrTicketWriteForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "ticket creation forbidden"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	default:
		author := UserResponse{ID: authorId, Name: authorName}
		response := DomainToDTO(author, ticket)
		c.JSON(http.StatusCreated, response)
	}
}
