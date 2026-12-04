package transport

import "github.com/gin-gonic/gin"

func (h *TicketHTTPHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.Create)
}
