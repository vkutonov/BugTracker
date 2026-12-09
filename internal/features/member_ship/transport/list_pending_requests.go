package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить ожидающие заявки проекта
// @Tags Join Requests
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта" Format(uuid)
// @Success 200 {array} PendingJoinRequestResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав"
// @Failure 404 {object} object{error=string} "Проект не найден или недоступен"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects/{id}/join-requests [get]
func (h *MembershipHttpHandler) ListPendingRequests(c *gin.Context) {
	userId, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	requests, err := h.membershipService.ListPendingRequests(
		c.Request.Context(),
		projectID,
		userId,
	)
	if err != nil {
		writeError(c, err)
		return
	}

	response := make([]PendingJoinRequestResponse, 0, len(requests))
	for _, request := range requests {
		response = append(response, PendingJoinRequestResponse{
			ID:            request.ID.String(),
			UserID:        request.UserID.String(),
			ApplicantName: request.ApplicantName,
			Status:        request.Status,
			CreatedAt:     request.CreatedAt.UTC(),
		})
	}

	c.JSON(http.StatusOK, response)
}
