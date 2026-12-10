package transport

import "github.com/gin-gonic/gin"

func (h *TicketHTTPHandler) RegisterRoutes(projectTickets, tickets *gin.RouterGroup) {
	projectTickets.POST("", h.Create)
	projectTickets.GET("", h.GetTickets)
	projectTickets.DELETE("/:ticketID", h.DeleteTicket)
	tickets.GET("/:ticketID", h.Details)
	tickets.PATCH("/:ticketID", h.Update)
	tickets.POST("/:ticketID/take", h.Take)
	tickets.PATCH("/:ticketID/deadline", h.UpdateDeadline)
	tickets.POST("/:ticketID/fix-results", h.SubmitFixResult)
	tickets.POST("/:ticketID/confirmation", h.ConfirmFix)
	tickets.POST("/:ticketID/feedback", h.ReturnToRework)
}
