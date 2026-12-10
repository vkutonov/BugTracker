package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить участников проекта
// @Tags Members
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта" Format(uuid)
// @Success 200 {array} MemberResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 404 {object} object{error=string} "Проект не найден или недоступен"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects/{id}/members [get]
func (h *MembershipHttpHandler) ListMembers(c *gin.Context) {
	projectID, userID, ok := memberRouteIDs(c)
	if !ok {
		return
	}

	members, err := h.membershipService.ListMembers(c.Request.Context(), projectID, userID)
	if err != nil {
		writeError(c, err)
		return
	}

	response := make([]MemberResponse, 0, len(members))
	for _, member := range members {
		response = append(response, toMemberResponse(member))
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Изменить роль участника
// @Tags Members
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID записи об участии" Format(uuid)
// @Param body body JoinRequestRole true "Роль Developer или Tester"
// @Success 200 {object} MemberResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав или недопустимая роль"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /members/{id} [patch]
func (h *MembershipHttpHandler) ChangeMemberRole(c *gin.Context) {
	memberID, userID, ok := memberRouteIDs(c)
	if !ok {
		return
	}

	var req JoinRequestRole
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role"})
		return
	}

	member, err := h.membershipService.ChangeMemberRole(c.Request.Context(), memberID, userID, req.Role)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, toMemberResponse(member))
}

// @Summary Исключить участника из проекта
// @Tags Members
// @Security BearerAuth
// @Param id path string true "UUID записи об участии" Format(uuid)
// @Success 204 "Участник исключён"
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /members/{id} [delete]
func (h *MembershipHttpHandler) RemoveMember(c *gin.Context) {
	memberID, userID, ok := memberRouteIDs(c)
	if !ok {
		return
	}

	err := h.membershipService.RemoveMember(c.Request.Context(), memberID, userID)
	if err != nil {
		writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func memberRouteIDs(c *gin.Context) (projectID, userID uuid.UUID, ok bool) {
	userID, ok = http_request.CurrentUserID(c)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}

	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return uuid.Nil, uuid.Nil, false
	}

	return projectID, userID, true
}
