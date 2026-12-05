package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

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
