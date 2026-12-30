package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// RequireAuth accepts the access_token cookie or an Authorization: Bearer header.
func RequireAuth(service Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if header := c.GetHeader("Authorization"); strings.HasPrefix(header, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		}
		if token == "" {
			token, _ = c.Cookie(accessTokenCookie)
		}
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		claims, err := service.ParseAccessToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		c.Set(userIDContextKey, claims.Subject)
		c.Set(githubLoginKey, claims.GithubLogin)
		c.Next()
	}
}

// UserIDFromContext returns the authenticated user's ID set by RequireAuth.
func UserIDFromContext(c *gin.Context) string {
	return c.GetString(userIDContextKey)
}
