package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Подать заявку на вступление в проект
// @Tags Join Requests
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body SendJoinRequest true "Код проекта"
// @Success 201 {object} SendJoinRequestResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 404 {object} object{error=string} "Проект с таким кодом не найден"
// @Failure 409 {object} object{error=string} "Заявка уже есть или пользователь состоит в проекте"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /join-requests [post]
func (h *MembershipHttpHandler) SendJoinRequest(c *gin.Context) {
	userID, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	var req SendJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid code"})
		return
	}

	joinRequest, err := h.membershipService.SendRequest(c.Request.Context(), userID, req.Code)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, SendJoinRequestResponse{
		ID:        joinRequest.ID.String(),
		ProjectID: joinRequest.ProjectID.String(),
		Status:    domain.JoinRequestPending,
	})

}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, common.ErrProjectNotFound),
		errors.Is(err, common.ErrJoinRequestNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, common.ErrProjectForbidden),
		errors.Is(err, common.ErrInvalidMembershipRole):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, common.ErrAlreadyProjectMember),
		errors.Is(err, common.ErrJoinRequestExists),
		errors.Is(err, common.ErrJoinRequestNotPending):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
