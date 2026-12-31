package githubapp

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/auth"
	"github.com/luponetn/jumpr/internal/config"
)

const installStateCookie = "github_app_state"

type handler struct {
	service Service
	config  *config.Config
}

func NewHandler(s Service, cfg *config.Config) *handler {
	return &handler{service: s, config: cfg}
}

func (h *handler) installationHandler(c *gin.Context) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate install state"})
		return
	}
	state := base64.RawURLEncoding.EncodeToString(b)

	installURL, err := h.service.InstallationURL(state)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "github app is not configured"})
		return
	}

	secure := strings.EqualFold(strings.TrimSpace(h.config.AppEnv), "production")
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(installStateCookie, state, 600, "/", "", secure, true)
	c.Redirect(http.StatusFound, installURL)
}

func (h *handler) listInstallationsHandler(c *gin.Context) {
	installations, err := h.service.ListInstallations(
		c.Request.Context(),
		auth.UserIDFromContext(c),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load github installations"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"installations": installations})
}

func (h *handler) callbackHandler(c *gin.Context) {
	cookieState, _ := c.Cookie(installStateCookie)
	secure := strings.EqualFold(strings.TrimSpace(h.config.AppEnv), "production")
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(installStateCookie, "", -1, "/", "", secure, true)

	var query installCallbackQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid install callback"})
		return
	}
	if cookieState == "" || query.State == "" || subtle.ConstantTimeCompare([]byte(cookieState), []byte(query.State)) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid install state"})
		return
	}

	rawID := query.InstallationID
	if rawID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing installation_id"})
		return
	}
	installationID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || installationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid installation_id"})
		return
	}

	userID := auth.UserIDFromContext(c)
	if _, err := h.service.CompleteInstallation(c.Request.Context(), userID, installationID); err != nil {
		if errors.Is(err, ErrInstallationNotOwned) || errors.Is(err, ErrOrganizationUnsupported) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to save github app installation"})
		return
	}

	c.Redirect(http.StatusFound, frontendRedirectURL(h.config.FrontendURL))
}

func (h *handler) listRepositoriesHandler(c *gin.Context) {
	repos, err := h.service.ListRepositories(c.Request.Context(), auth.UserIDFromContext(c))
	if err != nil {
		if errors.Is(err, ErrGitHubUnavailable) {
			c.JSON(http.StatusBadGateway, gin.H{"error": "could not load repositories from github"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load repositories"})
		return
	}
	if repos == nil {
		repos = []RepositorySummary{}
	}
	c.JSON(http.StatusOK, gin.H{"repos": repos})
}
