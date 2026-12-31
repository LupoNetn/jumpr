package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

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

func New(queries *sqlc.Queries, cfg *config.Config) Service {
	return &service{
		queries:        queries,
		config:         cfg,
		httpClient:     &http.Client{Timeout: 15 * time.Second},
		githubTokenURL: "https://github.com/login/oauth/access_token",
		githubAPIURL:   "https://api.github.com",
	}
}

func (s *service) GithubLoginURL(state string) (string, error) {
	if s.config.GithubClientID == "" {
		return "", errors.New("github oauth is not configured")
	}
	authURL, err := url.Parse("https://github.com/login/oauth/authorize")
	if err != nil {
		return "", err
	}
	q := authURL.Query()
	q.Set("client_id", s.config.GithubClientID)
	q.Set("redirect_uri", s.config.GithubRedirectURI)
	q.Set("state", state)
	q.Set("scope", "read:user user:email")
	authURL.RawQuery = q.Encode()
	return authURL.String(), nil
}

func (s *service) CompleteGithubLogin(ctx context.Context, code string) (Tokens, sqlc.User, error) {
	if s.config.GithubClientID == "" || s.config.GithubClientSecret == "" {
		return Tokens{}, sqlc.User{}, errors.New("github oauth is not configured")
	}
	accessToken, err := s.exchangeCode(ctx, code)
	if err != nil {
		return Tokens{}, sqlc.User{}, err
	}
	ghUser, err := s.fetchGithubUser(ctx, accessToken)
	if err != nil {
		return Tokens{}, sqlc.User{}, err
	}
	if ghUser.Email == nil {
		if email, err := s.fetchGithubEmail(ctx, accessToken); err == nil && email != "" {
			ghUser.Email = &email
		}
	}
	id, err := newUUID()
	if err != nil {
		return Tokens{}, sqlc.User{}, err
	}
	user, err := s.queries.UpsertGitHubUser(ctx, sqlc.UpsertGitHubUserParams{
		ID:          id,
		GithubID:    ghUser.ID,
		GithubLogin: ghUser.Login,
		Email:       ghUser.Email,
		Name:        ghUser.Name,
		AvatarUrl:   ghUser.AvatarURL,
	})
	if err != nil {
		return Tokens{}, sqlc.User{}, fmt.Errorf("upsert github user: %w", err)
	}
	tokens, err := s.issueTokens(user)
	return tokens, user, err
}

func (s *service) RefreshSession(ctx context.Context, refreshToken string) (Tokens, sqlc.User, error) {
	claims, err := parseToken(refreshToken, s.config.JWTRefreshSecret, "refresh")
	if err != nil {
		return Tokens{}, sqlc.User{}, err
	}
	user, err := s.GetUserByID(ctx, claims.Subject)
	if err != nil {
		return Tokens{}, sqlc.User{}, err
	}
	tokens, err := s.issueTokens(user)
	return tokens, user, err
}

func (s *service) ParseAccessToken(token string) (Claims, error) {
	return parseToken(token, s.config.JWTAccessSecret, "access")
}

func (s *service) GetUserByID(ctx context.Context, id string) (sqlc.User, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil {
		return sqlc.User{}, fmt.Errorf("invalid user id: %w", err)
	}
	return s.queries.GetUserByID(ctx, uuid)
}
