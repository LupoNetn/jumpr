package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/config"
)

type handler struct {
	service Service
	config  *config.Config
}

func NewHandler(s Service, cfg *config.Config) *handler {
	return &handler{service: s, config: cfg}
}

func (h *handler) loginHandler(c *gin.Context) {
	state, err := generateState(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate oauth state"})
		return
	}
	authURL, err := h.service.GithubLoginURL(state)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "github oauth is not configured"})
		return
	}
	h.setCookie(c, oauthStateCookie, state, 600)
	c.Redirect(http.StatusFound, authURL)
}

func (h *handler) callbackHandler(c *gin.Context) {
	cookieState, _ := c.Cookie(oauthStateCookie)
	h.setCookie(c, oauthStateCookie, "", -1)
	var query githubCallbackQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth callback"})
		return
	}
	if !verifyState(cookieState, query.State) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return
	}
	code := query.Code
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing oauth code"})
		return
	}
	tokens, _, err := h.service.CompleteGithubLogin(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "github login failed"})
		return
	}
	h.setSessionCookies(c, tokens)
	c.Redirect(http.StatusFound, h.config.FrontendURL)
}

func (h *handler) refreshHandler(c *gin.Context) {
	refreshToken, err := c.Cookie(refreshTokenCookie)
	if err != nil || refreshToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
		return
	}
	tokens, _, err := h.service.RefreshSession(c.Request.Context(), refreshToken)
	if err != nil {
		h.clearSessionCookies(c)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}
	h.setSessionCookies(c, tokens)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *handler) meHandler(c *gin.Context) {
	user, err := h.service.GetUserByID(c.Request.Context(), c.GetString(userIDContextKey))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *handler) logoutHandler(c *gin.Context) {
	h.clearSessionCookies(c)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
