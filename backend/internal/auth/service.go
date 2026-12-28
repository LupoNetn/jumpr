package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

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

func (s *service) exchangeCode(ctx context.Context, code string) (string, error) {
	form := url.Values{
		"client_id":     {s.config.GithubClientID},
		"client_secret": {s.config.GithubClientSecret},
		"code":          {code},
		"redirect_uri":  {s.config.GithubRedirectURI},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.githubTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("exchange github code: %w", err)
	}
	defer resp.Body.Close()
	var body githubTokenResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return "", fmt.Errorf("decode github token response: %w", err)
	}
	if resp.StatusCode != http.StatusOK || body.Error != "" || body.AccessToken == "" {
		return "", errors.New("github code exchange failed")
	}
	return body.AccessToken, nil
}

func (s *service) githubGET(ctx context.Context, path, accessToken string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.githubAPIURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("github api %s returned %d", path, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

func (s *service) fetchGithubUser(ctx context.Context, accessToken string) (githubUser, error) {
	var user githubUser
	err := s.githubGET(ctx, "/user", accessToken, &user)
	if err == nil && (user.ID == 0 || user.Login == "") {
		err = errors.New("github user response missing id or login")
	}
	return user, err
}

func (s *service) fetchGithubEmail(ctx context.Context, accessToken string) (string, error) {
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := s.githubGET(ctx, "/user/emails", accessToken, &emails); err != nil {
		return "", err
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	return "", nil
}

func (s *service) issueTokens(user sqlc.User) (Tokens, error) {
	access, err := s.signToken(user, "access", accessTokenTTL, s.config.JWTAccessSecret)
	if err != nil {
		return Tokens{}, err
	}
	refresh, err := s.signToken(user, "refresh", refreshTokenTTL, s.config.JWTRefreshSecret)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: refresh}, nil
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

func (s *service) signToken(user sqlc.User, tokenType string, ttl time.Duration, secret string) (string, error) {
	if secret == "" {
		return "", errors.New("jwt secret is not configured")
	}
	now := time.Now()
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claims, err := json.Marshal(Claims{
		Subject:     user.ID.String(),
		GithubLogin: user.GithubLogin,
		Type:        tokenType,
		IssuedAt:    now.Unix(),
		ExpiresAt:   now.Add(ttl).Unix(),
	})
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func parseToken(token, secret, expectedType string) (Claims, error) {
	if secret == "" {
		return Claims{}, errors.New("jwt secret is not configured")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("invalid token")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Claims{}, errors.New("invalid token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, errors.New("invalid token payload")
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, errors.New("invalid token claims")
	}
	if claims.Type != expectedType {
		return Claims{}, errors.New("invalid token type")
	}
	if claims.ExpiresAt <= time.Now().Unix() {
		return Claims{}, errors.New("token expired")
	}
	if claims.Subject == "" {
		return Claims{}, errors.New("invalid token subject")
	}
	return claims, nil
}

func newUUID() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}
