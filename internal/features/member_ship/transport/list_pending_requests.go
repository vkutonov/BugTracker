package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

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
