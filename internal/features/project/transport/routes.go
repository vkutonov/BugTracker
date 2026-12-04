package transport

import "github.com/gin-gonic/gin"

func (h *ProjectHTTPHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("", h.CreateProject)
	g.GET("", h.ListMyUser)
	g.GET("/:id", h.GetProject)
	g.PATCH("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}
