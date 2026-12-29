package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

const (
	oauthStateCookie   = "oauth_state"
	accessTokenCookie  = "access_token"
	refreshTokenCookie = "refresh_token"
	userIDContextKey   = "user_id"
	githubLoginKey     = "github_login"

	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

type handler struct {
	service Service
	config  *config.Config
}

type router struct {
	rg *gin.RouterGroup
	h  *handler
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
}

type Claims struct {
	Subject     string `json:"sub"`
	GithubLogin string `json:"github_login"`
	Type        string `json:"type"`
	IssuedAt    int64  `json:"iat"`
	ExpiresAt   int64  `json:"exp"`
}

type Service interface {
	GithubLoginURL(state string) (string, error)
	CompleteGithubLogin(ctx context.Context, code string) (Tokens, sqlc.User, error)
	RefreshSession(ctx context.Context, refreshToken string) (Tokens, sqlc.User, error)
	ParseAccessToken(token string) (Claims, error)
	GetUserByID(ctx context.Context, id string) (sqlc.User, error)
}

type service struct {
	queries    *sqlc.Queries
	config     *config.Config
	httpClient *http.Client
	// Overridable in tests.
	githubTokenURL string
	githubAPIURL   string
}

type githubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
}

type githubUser struct {
	ID        int64   `json:"id"`
	Login     string  `json:"login"`
	Email     *string `json:"email"`
	Name      *string `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}
