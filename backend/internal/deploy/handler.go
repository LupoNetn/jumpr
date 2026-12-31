package deploy

import (
	"errors"
	"io"
	"net/http"
	"strconv"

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

func (h *handler) listDeploymentsHandler(c *gin.Context) {
	limit, ok := queryInt(c, "limit", 50, 1, 100)
	if !ok {
		return
	}
	offset, ok := queryInt(c, "offset", 0, 0, 1_000_000)
	if !ok {
		return
	}
	deployments, err := h.service.ListDeployments(
		c.Request.Context(), auth.UserIDFromContext(c), c.Param("id"), limit, offset)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deployments": deployments})
}

func (h *handler) getDeploymentHandler(c *gin.Context) {
	deployment, err := h.service.GetDeployment(
		c.Request.Context(), auth.UserIDFromContext(c), c.Param("id"), c.Param("deploymentId"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deployment": deployment})
}

// listDeploymentLogsHandler is the polling logs API: pass after_seq from the
// previous response's next_after_seq to fetch only new lines.
func (h *handler) listDeploymentLogsHandler(c *gin.Context) {
	afterSeq, ok := queryInt(c, "after_seq", 0, 0, 1<<31-1)
	if !ok {
		return
	}
	limit, ok := queryInt(c, "limit", 500, 1, 1000)
	if !ok {
		return
	}
	logs, err := h.service.ListDeploymentLogs(
		c.Request.Context(), auth.UserIDFromContext(c), c.Param("id"), c.Param("deploymentId"), afterSeq, limit)
	if err != nil {
		writeError(c, err)
		return
	}
	nextAfterSeq := afterSeq
	if len(logs) > 0 {
		nextAfterSeq = logs[len(logs)-1].Seq
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs, "next_after_seq": nextAfterSeq})
}

// queryInt parses a bounded integer query parameter, writing a 400 and
// returning ok=false when the value is present but invalid.
func queryInt(c *gin.Context, name string, fallback, min, max int32) (int32, bool) {
	raw := c.Query(name)
	if raw == "" {
		return fallback, true
	}
	val, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || val < int64(min) || val > int64(max) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return 0, false
	}
	return int32(val), true
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrAppNotFound), errors.Is(err, ErrDeploymentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrActiveDeployment):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "deployment request failed"})
	}
}
