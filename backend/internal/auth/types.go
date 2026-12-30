package auth

import "time"

const (
	oauthStateCookie   = "oauth_state"
	accessTokenCookie  = "access_token"
	refreshTokenCookie = "refresh_token"
	userIDContextKey   = "user_id"
	githubLoginKey     = "github_login"

	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

type githubCallbackQuery struct {
	Code  string `form:"code"`
	State string `form:"state"`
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
