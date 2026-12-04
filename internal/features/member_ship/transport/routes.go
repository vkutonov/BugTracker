package transport

import "github.com/gin-gonic/gin"

func (h *MembershipHttpHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.SendJoinRequest)
}
