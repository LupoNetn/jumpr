package apps

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/auth"
	"github.com/luponetn/jumpr/internal/githubapp"
)

type handler struct{ service Service }

func NewHandler(service Service) *handler { return &handler{service: service} }

func (h *handler) createAppHandler(c *gin.Context) {
	var req CreateAppRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	app, err := h.service.CreateApp(c.Request.Context(), auth.UserIDFromContext(c), req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"app": app})
}

func (h *handler) listAppsHandler(c *gin.Context) {
	apps, err := h.service.ListApps(c.Request.Context(), auth.UserIDFromContext(c))
	if err != nil {
		writeError(c, err)
		return
	}
	if apps == nil {
		apps = []App{}
	}
	c.JSON(http.StatusOK, gin.H{"apps": apps})
}

func (h *handler) getAppHandler(c *gin.Context) {
	var uri getAppURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid app id"})
		return
	}
	app, err := h.service.GetApp(c.Request.Context(), auth.UserIDFromContext(c), uri.ID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"app": app})
}

func (h *handler) updateAppSettingsHandler(c *gin.Context) {
	var uri getAppURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid app id"})
		return
	}
	var req UpdateAppSettingsRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	app, err := h.service.UpdateAppSettings(c.Request.Context(), auth.UserIDFromContext(c), uri.ID, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"app": app})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInstallationMissing), errors.Is(err, ErrAppNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, githubapp.ErrRepositoryNotAccessible):
		c.JSON(http.StatusForbidden, gin.H{"error": "repository is not accessible through this github installation"})
	case errors.Is(err, ErrDuplicateRepository), errors.Is(err, ErrSlugUnavailable):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrRepositoryArchived):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, githubapp.ErrGitHubUnavailable):
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not verify repository with github"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process app request"})
	}
}
