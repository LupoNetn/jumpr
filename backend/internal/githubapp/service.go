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
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

type Service interface {
	InstallationURL(state string) (string, error)
	CompleteInstallation(ctx context.Context, userID string, installationID int64) (sqlc.GithubInstallation, error)
}

type service struct {
	queries    *sqlc.Queries
	config     *config.Config
	httpClient *http.Client
}

func New(queries *sqlc.Queries, cfg *config.Config) Service {
	return &service{
		queries:    queries,
		config:     cfg,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *service) InstallationURL(state string) (string, error) {
	if s.config.GithubAppSlug == "" {
		return "", errors.New("github app is not configured")
	}
	u, err := url.Parse(fmt.Sprintf("https://github.com/apps/%s/installations/new", url.PathEscape(s.config.GithubAppSlug)))
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (s *service) CompleteInstallation(ctx context.Context, userID string, installationID int64) (sqlc.GithubInstallation, error) {
	if installationID <= 0 {
		return sqlc.GithubInstallation{}, errors.New("invalid installation id")
	}
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return sqlc.GithubInstallation{}, fmt.Errorf("invalid user id: %w", err)
	}

	appJWT, err := s.signAppJWT()
	if err != nil {
		return sqlc.GithubInstallation{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.github.com/app/installations/%d", installationID), nil)
	if err != nil {
		return sqlc.GithubInstallation{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return sqlc.GithubInstallation{}, fmt.Errorf("fetch installation: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return sqlc.GithubInstallation{}, fmt.Errorf("github api returned %d", resp.StatusCode)
	}

	var inst githubInstallationResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&inst); err != nil {
		return sqlc.GithubInstallation{}, fmt.Errorf("decode installation response: %w", err)
	}
	if inst.Account.ID == 0 || inst.Account.Login == "" || (inst.Account.Type != "User" && inst.Account.Type != "Organization") {
		return sqlc.GithubInstallation{}, errors.New("invalid installation account metadata")
	}

	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return sqlc.GithubInstallation{}, err
	}
	idBytes[6] = (idBytes[6] & 0x0f) | 0x40
	idBytes[8] = (idBytes[8] & 0x3f) | 0x80

	return s.queries.UpsertGitHubInstallation(ctx, sqlc.UpsertGitHubInstallationParams{
		ID:             pgtype.UUID{Bytes: idBytes, Valid: true},
		UserID:         uid,
		InstallationID: installationID,
		AccountID:      inst.Account.ID,
		AccountLogin:   inst.Account.Login,
		AccountType:    inst.Account.Type,
	})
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
		if data, err := os.ReadFile(path); err == nil {
			raw = data
		}
	}
	if len(raw) == 0 && strings.Contains(s.config.GithubAppPrivateKey, "-----BEGIN") {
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
