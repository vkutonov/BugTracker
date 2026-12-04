package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

func (h *MembershipHttpHandler) ListMyRequests(c *gin.Context) {
	userID, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	requests, err := h.membershipService.ListMyRequests(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}

	response := make([]MyJoinRequestResponse, 0, len(requests))
	for _, request := range requests {
		response = append(response, MyJoinRequestResponse{
			ID:          request.ID.String(),
			ProjectID:   request.ProjectID.String(),
			ProjectCode: request.ProjectCode,
			ProjectName: request.ProjectName,
			Status:      request.Status,
			CreatedAt:   request.CreatedAt.UTC(),
		})
	}

	c.JSON(http.StatusOK, response)
}
