package transport

import "github.com/gin-gonic/gin"

func (h *MembershipHttpHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.SendJoinRequest)
	g.GET("/mine", h.ListMyRequests)
	g.GET("/:id", h.ListPendingRequests)
}
