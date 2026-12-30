package githubapp

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// verifyInstallationOwnership proves the installation belongs to the logged-in
// user before it is saved. Fetching the installation with the app JWT only
// proves it exists for this app, not who installed it. Organization
// installations are rejected for now: proving membership needs the user's
// OAuth token (GET /user/installations), which Jumpr does not store yet.
func verifyInstallationOwnership(inst githubInstallationResponse, installationID, userGithubID int64) error {
	if inst.ID != installationID {
		return errors.New("installation id mismatch")
	}
	if inst.Account.ID == 0 || inst.Account.Login == "" {
		return errors.New("invalid installation account metadata")
	}
	switch inst.Account.Type {
	case "User":
		if inst.Account.ID != userGithubID {
			return ErrInstallationNotOwned
		}
		return nil
	case "Organization":
		return ErrOrganizationUnsupported
	default:
		return errors.New("invalid installation account metadata")
	}
}

func parseUserID(userID string) (pgtype.UUID, error) {
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid user id: %w", err)
	}
	return uid, nil
}

func installationSummary(inst sqlc.GithubInstallation) InstallationSummary {
	createdAt := time.Time{}
	if inst.CreatedAt.Valid {
		createdAt = inst.CreatedAt.Time
	}
	return InstallationSummary{
		ID:           inst.ID.String(),
		AccountLogin: inst.AccountLogin,
		AccountType:  inst.AccountType,
		CreatedAt:    createdAt,
	}
}

func frontendRedirectURL(frontendURL string) string {
	u, err := url.Parse(frontendURL)
	if err != nil {
		return frontendURL
	}
	q := u.Query()
	q.Set("github", "connected")
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *service) signAppJWT() (string, error) {
	if s.config.GithubAppID == "" {
		return "", errors.New("github app id is not configured")
	}
	key, err := s.loadPrivateKey()
	if err != nil {
		return "", err
	}
	now := time.Now()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claims, err := json.Marshal(map[string]any{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": s.config.GithubAppID,
	})
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign github app jwt: %w", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func (s *service) loadPrivateKey() (*rsa.PrivateKey, error) {
	var raw []byte
	if path := strings.TrimSpace(s.config.GithubAppPrivateKeyPath); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read github app private key: %w", err)
		}
		raw = data
	} else if strings.Contains(s.config.GithubAppPrivateKey, "-----BEGIN") {
		raw = []byte(strings.ReplaceAll(s.config.GithubAppPrivateKey, `\n`, "\n"))
	}
	if len(raw) == 0 {
		return nil, errors.New("github app private key is not configured")
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("invalid github app private key pem")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse github app private key: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("github app private key is not an RSA key")
	}
	return rsaKey, nil
}

// githubJSON performs one authenticated GitHub API request and decodes a
// bounded JSON response. Error messages deliberately exclude response bodies,
// authorization values, and installation identifiers.
func (s *service) githubJSON(ctx context.Context, method, path, bearer string, limit int64, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, s.apiBaseURL+path, nil)
	if err != nil {
		return fmt.Errorf("%w: build request", ErrGitHubUnavailable)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: request failed", ErrGitHubUnavailable)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return fmt.Errorf("%w: github returned %d", ErrGitHubUnavailable, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, limit)).Decode(out); err != nil {
		return fmt.Errorf("%w: decode response", ErrGitHubUnavailable)
	}
	return nil
}

// createInstallationToken exchanges the app JWT for a short-lived token scoped
// to one installation. The token lives only in memory for this request.
func (s *service) createInstallationToken(ctx context.Context, appJWT string, installationID int64) (string, error) {
	var body githubAccessTokenResponse
	path := fmt.Sprintf("/app/installations/%d/access_tokens", installationID)
	if err := s.githubJSON(ctx, http.MethodPost, path, appJWT, 64<<10, &body); err != nil {
		return "", err
	}
	if strings.TrimSpace(body.Token) == "" {
		return "", fmt.Errorf("%w: empty installation token", ErrGitHubUnavailable)
	}
	return body.Token, nil
}

func (s *service) listInstallationRepositories(ctx context.Context, inst sqlc.GithubInstallation, token string) ([]RepositorySummary, error) {
	const perPage = 100
	const maxPages = 100
	repos := make([]RepositorySummary, 0)
	for page := 1; page <= maxPages; page++ {
		var body githubRepositoriesResponse
		path := fmt.Sprintf("/installation/repositories?per_page=%d&page=%d", perPage, page)
		if err := s.githubJSON(ctx, http.MethodGet, path, token, 4<<20, &body); err != nil {
			return nil, err
		}
		for _, repo := range body.Repositories {
			repos = append(repos, RepositorySummary{
				GitHubInstallationID: inst.ID.String(),
				AccountLogin:         inst.AccountLogin,
				AccountType:          inst.AccountType,
				GitHubRepoID:         repo.ID,
				Name:                 repo.Name,
				FullName:             repo.FullName,
				Private:              repo.Private,
				DefaultBranch:        repo.DefaultBranch,
				CloneURL:             repo.CloneURL,
				HTMLURL:              repo.HTMLURL,
				Language:             repo.Language,
				Description:          repo.Description,
				Archived:             repo.Archived,
				Disabled:             repo.Disabled,
				UpdatedAt:            repo.UpdatedAt,
				PushedAt:             repo.PushedAt,
			})
		}
		if len(body.Repositories) == 0 || len(repos) >= body.TotalCount || len(body.Repositories) < perPage {
			return repos, nil
		}
	}
	return nil, fmt.Errorf("%w: repository list is too large", ErrGitHubUnavailable)
}

func sortRepositories(repos []RepositorySummary) {
	sort.SliceStable(repos, func(i, j int) bool {
		a, b := repos[i].PushedAt, repos[j].PushedAt
		if a != nil && b != nil && !a.Equal(*b) {
			return a.After(*b)
		}
		if (a == nil) != (b == nil) {
			return a != nil
		}
		return strings.ToLower(repos[i].FullName) < strings.ToLower(repos[j].FullName)
	})
}
