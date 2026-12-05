package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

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

func joinRequestIDs(c *gin.Context) (requestID, UserID uuid.UUID, ok bool) {
	userID, ok := http_request.CurrentUserID(c)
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
