package githubapp

import (
	"context"
	"crypto/rand"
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
	InstallationURL(state string) (string, error)
	CompleteInstallation(ctx context.Context, userID string, installationID int64) (sqlc.GithubInstallation, error)
	ListInstallations(ctx context.Context, userID string) ([]InstallationSummary, error)
	ListRepositories(ctx context.Context, userID string) ([]RepositorySummary, error)
	VerifyInstallationRepository(ctx context.Context, installation sqlc.GithubInstallation, githubRepoID int64) (RepositorySummary, error)
	InstallationToken(ctx context.Context, installation sqlc.GithubInstallation) (string, error)
}

type service struct {
	queries             *sqlc.Queries
	config              *config.Config
	httpClient          *http.Client
	apiBaseURL          string
	installationsByUser func(context.Context, pgtype.UUID) ([]sqlc.GithubInstallation, error)
}

func New(queries *sqlc.Queries, cfg *config.Config) Service {
	s := &service{
		queries:    queries,
		config:     cfg,
		httpClient: &http.Client{Timeout: 15 * time.Second},
		apiBaseURL: "https://api.github.com",
	}
	if queries != nil {
		s.installationsByUser = queries.ListGitHubInstallationsByUser
	}
	return s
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

func (s *service) ListInstallations(ctx context.Context, userID string) ([]InstallationSummary, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return nil, err
	}
	installations, err := s.installationsByUser(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list github installations: %w", err)
	}
	summaries := make([]InstallationSummary, 0, len(installations))
	for _, inst := range installations {
		summaries = append(summaries, installationSummary(inst))
	}
	return summaries, nil
}

func (s *service) CompleteInstallation(ctx context.Context, userID string, installationID int64) (sqlc.GithubInstallation, error) {
	if installationID <= 0 {
		return sqlc.GithubInstallation{}, errors.New("invalid installation id")
	}
	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return sqlc.GithubInstallation{}, fmt.Errorf("invalid user id: %w", err)
	}
	user, err := s.queries.GetUserByID(ctx, uid)
	if err != nil {
		return sqlc.GithubInstallation{}, fmt.Errorf("load user: %w", err)
	}

	appJWT, err := s.signAppJWT()
	if err != nil {
		return sqlc.GithubInstallation{}, err
	}

	var inst githubInstallationResponse
	path := fmt.Sprintf("/app/installations/%d", installationID)
	if err := s.githubJSON(ctx, http.MethodGet, path, appJWT, 1<<20, &inst); err != nil {
		return sqlc.GithubInstallation{}, err
	}
	if err := verifyInstallationOwnership(inst, installationID, user.GithubID); err != nil {
		return sqlc.GithubInstallation{}, err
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

// ListRepositories returns every repository selected across the user's
// installations. It fails as a whole if GitHub cannot be reached for any
// installation, rather than silently returning a partial list.
func (s *service) ListRepositories(ctx context.Context, userID string) ([]RepositorySummary, error) {
	uid, err := parseUserID(userID)
	if err != nil {
		return nil, err
	}
	installations, err := s.installationsByUser(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list github installations: %w", err)
	}
	repos := make([]RepositorySummary, 0)
	if len(installations) == 0 {
		return repos, nil
	}
	appJWT, err := s.signAppJWT()
	if err != nil {
		return nil, fmt.Errorf("%w: sign app jwt", ErrGitHubUnavailable)
	}
	for _, inst := range installations {
		token, err := s.createInstallationToken(ctx, appJWT, inst.InstallationID)
		if err != nil {
			return nil, err
		}
		installationRepos, err := s.listInstallationRepositories(ctx, inst, token)
		if err != nil {
			return nil, err
		}
		repos = append(repos, installationRepos...)
	}
	sortRepositories(repos)
	return repos, nil
}

// VerifyInstallationRepository proves one repository is selected for an
// installation the caller has already loaded owner-scoped. The numeric
// installation ID and temporary token never leave this package.
func (s *service) VerifyInstallationRepository(ctx context.Context, installation sqlc.GithubInstallation, githubRepoID int64) (RepositorySummary, error) {
	if githubRepoID <= 0 {
		return RepositorySummary{}, ErrRepositoryNotAccessible
	}
	appJWT, err := s.signAppJWT()
	if err != nil {
		return RepositorySummary{}, fmt.Errorf("%w: sign app jwt", ErrGitHubUnavailable)
	}
	token, err := s.createInstallationToken(ctx, appJWT, installation.InstallationID)
	if err != nil {
		return RepositorySummary{}, err
	}
	repos, err := s.listInstallationRepositories(ctx, installation, token)
	if err != nil {
		return RepositorySummary{}, err
	}
	for _, repo := range repos {
		if repo.GitHubRepoID == githubRepoID {
			return repo, nil
		}
	}
	return RepositorySummary{}, ErrRepositoryNotAccessible
}

// InstallationToken mints a short-lived token for one installation so the
// deployment worker can clone a private repository. The caller must have
// loaded the installation owner-scoped and must never log or persist the
// token; it lives in memory for a single clone.
func (s *service) InstallationToken(ctx context.Context, installation sqlc.GithubInstallation) (string, error) {
	if installation.InstallationID <= 0 {
		return "", errors.New("invalid installation id")
	}
	appJWT, err := s.signAppJWT()
	if err != nil {
		return "", fmt.Errorf("%w: sign app jwt", ErrGitHubUnavailable)
	}
	return s.createInstallationToken(ctx, appJWT, installation.InstallationID)
}
