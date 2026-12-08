package transport

import "github.com/gin-gonic/gin"

func (h *TicketHTTPHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.Create)
	g.DELETE("/:ticketID", h.DeleteTicket)
	g.GET("/:ticketID", h.Details)
	g.GET("", h.GetTickets)
}
