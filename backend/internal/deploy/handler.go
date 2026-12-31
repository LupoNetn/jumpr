package deploy

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/auth"
	"github.com/luponetn/jumpr/internal/config"
)

type handler struct {
	service Service
	config  *config.Config
}

func NewHandler(s Service, cfg *config.Config) *handler {
	return &handler{
		service: s,
		config:  cfg,
	}
}

func (h *handler) createDeploymentHandler(c *gin.Context) {
	var req CreateDeploymentRequest
	if c.Request.Body != nil {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deployment request"})
			return
		}
	}

	appID := c.Param("id")
	userID := auth.UserIDFromContext(c)
	deployment, err := h.service.CreateDeployment(c.Request.Context(), userID, appID, req)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"deployment": deployment})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrAppNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrActiveDeployment):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create deployment"})
	}
}
