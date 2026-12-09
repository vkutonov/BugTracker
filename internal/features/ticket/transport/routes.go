package transport

import "github.com/gin-gonic/gin"

func (h *TicketHTTPHandler) RegisterRoutes(projectTickets, tickets *gin.RouterGroup) {
	projectTickets.POST("", h.Create)
	projectTickets.GET("", h.GetTickets)
	projectTickets.DELETE("/:ticketID", h.DeleteTicket)
	tickets.GET("/:ticketID", h.Details)
	tickets.PATCH("/:ticketID", h.Update)
	tickets.POST("/:ticketID", h.Take)
}
