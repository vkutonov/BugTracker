package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *ProjectHTTPHandler) Update(
	c *gin.Context,
) {
	projectID, userID, ok := projectRequestIDs(c)
	if !ok {
		return
	}

	var req updateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project data"})
		return
	}
	if req.Name == nil && req.Description == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide name or description"})
		return
	}

	project, err := h.projectService.Update(
		c.Request.Context(), projectID, userID, req.Name, req.Description,
	)
	if err != nil {
		writeProjectError(c, err)
		return
	}

	c.JSON(http.StatusOK, toResponse(project))
}
