package transport

import "github.com/gin-gonic/gin"

func (h *MembershipHttpHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.SendJoinRequest)
	g.GET("/mine", h.ListMyRequests)
	g.GET("/:id", h.ListPendingRequests)
	g.DELETE("/:id", h.CancelRequest)
	g.POST("/:id/reject", h.RejectRequest)
	g.POST("/:id/approve", h.ApproveRequest)

	g.GET("/:id/join-requests", h.ListPendingRequests)
	g.GET("/:id/members", h.ListMembers)
	g.PATCH("/members/:id", h.ChangeMemberRole)
	g.DELETE("/members/:id", h.RemoveMember)
}
