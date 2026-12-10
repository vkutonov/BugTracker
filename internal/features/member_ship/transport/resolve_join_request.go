package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Отозвать свою заявку
// @Tags Join Requests
// @Security BearerAuth
// @Param id path string true "UUID заявки" Format(uuid)
// @Success 204 "Заявка отозвана"
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 404 {object} object{error=string} "Заявка не найдена или недоступна"
// @Failure 409 {object} object{error=string} "Заявка уже обработана"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /join-requests/{id} [delete]
func (h *MembershipHttpHandler) CancelRequest(c *gin.Context) {
	requestID, userID, ok := joinRequestIDs(c)
	if !ok {
		return
	}

	err := h.membershipService.CancelRequest(c.Request.Context(), requestID, userID)
	if err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// @Summary Отклонить заявку
// @Tags Join Requests
// @Security BearerAuth
// @Param id path string true "UUID заявки" Format(uuid)
// @Success 204 "Заявка отклонена"
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав"
// @Failure 404 {object} object{error=string} "Заявка не найдена или недоступна"
// @Failure 409 {object} object{error=string} "Заявка уже обработана"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /join-requests/{id}/reject [post]
func (h *MembershipHttpHandler) RejectRequest(c *gin.Context) {
	requestID, userID, ok := joinRequestIDs(c)
	if !ok {
		return
	}

	err := h.membershipService.RejectRequest(c.Request.Context(), requestID, userID)
	if err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// @Summary Одобрить заявку
// @Tags Join Requests
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID заявки" Format(uuid)
// @Param body body JoinRequestRole true "Роль Developer или Tester"
// @Success 200 {object} object{id=string,user_id=string,project_id=string,role=string}
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав или недопустимая роль"
// @Failure 404 {object} object{error=string} "Заявка не найдена или недоступна"
// @Failure 409 {object} object{error=string} "Заявка уже обработана или пользователь состоит в проекте"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /join-requests/{id}/approve [post]
func (h *MembershipHttpHandler) ApproveRequest(c *gin.Context) {
	requestID, userID, ok := joinRequestIDs(c)
	if !ok {
		return
	}

	var req JoinRequestRole

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role"})
		return
	}

	member, err := h.membershipService.ApproveRequest(c.Request.Context(), requestID, userID, req.Role)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         member.ID,
		"user_id":    member.UserID,
		"project_id": member.ProjectID,
		"role":       member.Role,
	})

}

func joinRequestIDs(c *gin.Context) (requestID, userID uuid.UUID, ok bool) {
	userID, ok = http_request.CurrentUserID(c)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}

	requestID, err := uuid.Parse(c.Param("id"))
	if err != nil || requestID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid join request id"})
		return uuid.Nil, uuid.Nil, false
	}

	return requestID, userID, true
}
