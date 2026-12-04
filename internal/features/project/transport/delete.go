package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *ProjectHTTPHandler) Delete(c *gin.Context) {
	projectID, userID, ok := projectRequestIDs(c)
	if !ok {
		return
	}

	err := h.projectService.Delete(c.Request.Context(), projectID, userID)
	if err != nil {
		writeProjectError(c, err)
		return
	}

	c.JSON(http.StatusNoContent, http.NoBody)
}
