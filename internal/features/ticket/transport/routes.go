package transport

import "github.com/gin-gonic/gin"

func (h *TicketHTTPHacnler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.Create)
}
