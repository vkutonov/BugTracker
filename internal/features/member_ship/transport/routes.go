package transport

import "github.com/gin-gonic/gin"

func (h *MembershipHttpHandler) RegisterRoutes(g *gin.RouterGroup) {
	requests := g.Group("/join-requests")
	requests.POST("", h.SendJoinRequest)
	requests.GET("/mine", h.ListMyRequests)
	requests.DELETE("/:id", h.CancelRequest)
	requests.POST("/:id/reject", h.RejectRequest)
	requests.POST("/:id/approve", h.ApproveRequest)

	projects := g.Group("/projects/:id")
	projects.GET("/join-requests", h.ListPendingRequests)
	projects.GET("/members", h.ListMembers)

	members := g.Group("/members")
	members.PATCH("/:id", h.ChangeMemberRole)
	members.DELETE("/:id", h.RemoveMember)
}
