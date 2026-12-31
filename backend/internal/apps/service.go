package apps

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
	"github.com/luponetn/jumpr/internal/githubapp"
)

type Service interface {
	CreateApp(ctx context.Context, userID string, req CreateAppRequest) (App, error)
	ListApps(ctx context.Context, userID string) ([]App, error)
	GetApp(ctx context.Context, userID, appID string) (App, error)
	UpdateAppSettings(ctx context.Context, userID, appID string, req UpdateAppSettingsRequest) (App, error)
}

type repositoryVerifier interface {
	VerifyInstallationRepository(ctx context.Context, installation sqlc.GithubInstallation, githubRepoID int64) (githubapp.RepositorySummary, error)
}

type store interface {
	GetGitHubInstallationByIDAndUser(ctx context.Context, arg sqlc.GetGitHubInstallationByIDAndUserParams) (sqlc.GithubInstallation, error)
	GetAppByOwnerAndGitHubRepoID(ctx context.Context, arg sqlc.GetAppByOwnerAndGitHubRepoIDParams) (sqlc.App, error)
	CreateApp(ctx context.Context, arg sqlc.CreateAppParams) (sqlc.App, error)
	ListAppsByOwner(ctx context.Context, ownerID pgtype.UUID) ([]sqlc.App, error)
	GetAppByIDAndOwner(ctx context.Context, arg sqlc.GetAppByIDAndOwnerParams) (sqlc.App, error)
	UpdateAppSettings(ctx context.Context, arg sqlc.UpdateAppSettingsParams) (sqlc.App, error)
}

type service struct {
	store    store
	verifier repositoryVerifier
	newID    func() (pgtype.UUID, error)
}

func New(queries *sqlc.Queries, verifier repositoryVerifier) Service {
	return &service{store: queries, verifier: verifier, newID: newUUID}
}

func (s *service) CreateApp(ctx context.Context, userID string, req CreateAppRequest) (App, error) {
	if err := validateCreateRequest(&req); err != nil {
		return App{}, err
	}
	ownerID, err := parseUUID(userID)
	if err != nil {
		return App{}, err
	}
	installationRowID, err := parseUUID(req.GitHubInstallationID)
	if err != nil {
		return App{}, err
	}

	installation, err := s.store.GetGitHubInstallationByIDAndUser(ctx, sqlc.GetGitHubInstallationByIDAndUserParams{
		ID: installationRowID, UserID: ownerID,
	})
	if isNoRows(err) {
		return App{}, ErrInstallationMissing
	}
	if err != nil {
		return App{}, fmt.Errorf("load github installation: %w", err)
	}

	repoID := req.GitHubRepoID
	if _, err := s.store.GetAppByOwnerAndGitHubRepoID(ctx, sqlc.GetAppByOwnerAndGitHubRepoIDParams{
		OwnerID: ownerID, GithubRepoID: &repoID,
	}); err == nil {
		return App{}, ErrDuplicateRepository
	} else if !isNoRows(err) {
		return App{}, fmt.Errorf("check duplicate repository: %w", err)
	}

	repo, err := s.verifier.VerifyInstallationRepository(ctx, installation, req.GitHubRepoID)
	if errors.Is(err, githubapp.ErrRepositoryNotAccessible) {
		return App{}, err
	}
	if err != nil {
		return App{}, err
	}
	if repo.Archived || repo.Disabled {
		return App{}, ErrRepositoryArchived
	}
	if strings.TrimSpace(repo.CloneURL) == "" || strings.TrimSpace(repo.FullName) == "" || strings.TrimSpace(repo.Name) == "" {
		return App{}, fmt.Errorf("%w: incomplete repository metadata", githubapp.ErrGitHubUnavailable)
	}

	name := req.Name
	if name == "" {
		name = repo.Name
	}
	branch := req.GitBranch
	if branch == "" {
		branch = strings.TrimSpace(repo.DefaultBranch)
	}
	if branch == "" {
		branch = "main"
	}
	fullName := repo.FullName
	baseSlug := slugify(name)

	for attempt := 0; attempt < 20; attempt++ {
		id, err := s.newID()
		if err != nil {
			return App{}, fmt.Errorf("generate app id: %w", err)
		}
		row, err := s.store.CreateApp(ctx, sqlc.CreateAppParams{
			ID: id, OwnerID: ownerID, Name: name, Slug: slugCandidate(baseSlug, attempt),
			GitUrl: repo.CloneURL, GitBranch: branch, RootDir: req.RootDir,
			BuildCommand: req.BuildCommand, StartCommand: req.StartCommand, HealthPath: req.HealthPath,
			GithubInstallationID: installation.ID, GithubRepoID: &repoID, GithubFullName: &fullName,
		})
		if err == nil {
			return appDTO(row), nil
		}
		switch uniqueConstraint(err) {
		case "apps_owner_github_repo_idx":
			return App{}, ErrDuplicateRepository
		case "apps_slug_key":
			continue
		default:
			return App{}, fmt.Errorf("create app: %w", err)
		}
	}
	return App{}, ErrSlugUnavailable
}

func (s *service) ListApps(ctx context.Context, userID string) ([]App, error) {
	ownerID, err := parseUUID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListAppsByOwner(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}
	apps := make([]App, 0, len(rows))
	for _, row := range rows {
		apps = append(apps, appDTO(row))
	}
	return apps, nil
}

func (s *service) GetApp(ctx context.Context, userID, appID string) (App, error) {
	ownerID, err := parseUUID(userID)
	if err != nil {
		return App{}, err
	}
	id, err := parseUUID(appID)
	if err != nil {
		return App{}, ErrAppNotFound
	}
	row, err := s.store.GetAppByIDAndOwner(ctx, sqlc.GetAppByIDAndOwnerParams{ID: id, OwnerID: ownerID})
	if isNoRows(err) {
		return App{}, ErrAppNotFound
	}
	if err != nil {
		return App{}, fmt.Errorf("load app: %w", err)
	}
	return appDTO(row), nil
}

// UpdateAppSettings applies a partial settings update. Changes are saved on
// the app and take effect on the next deployment; the live version, slug,
// repository, installation and owner are never touched here.
func (s *service) UpdateAppSettings(ctx context.Context, userID, appID string, req UpdateAppSettingsRequest) (App, error) {
	ownerID, err := parseUUID(userID)
	if err != nil {
		return App{}, err
	}
	id, err := parseUUID(appID)
	if err != nil {
		return App{}, ErrAppNotFound
	}
	if req.Name == nil && req.GitBranch == nil && req.RootDir == nil &&
		req.BuildCommand == nil && req.StartCommand == nil && req.HealthPath == nil {
		return App{}, fmt.Errorf("%w: no settings to update", ErrInvalidInput)
	}

	current, err := s.store.GetAppByIDAndOwner(ctx, sqlc.GetAppByIDAndOwnerParams{ID: id, OwnerID: ownerID})
	if isNoRows(err) {
		return App{}, ErrAppNotFound
	}
	if err != nil {
		return App{}, fmt.Errorf("load app: %w", err)
	}

	settings := appSettings{
		name: current.Name, gitBranch: current.GitBranch, rootDir: current.RootDir,
		buildCommand: current.BuildCommand, startCommand: current.StartCommand, healthPath: current.HealthPath,
	}
	if req.Name != nil {
		settings.name = *req.Name
	}
	if req.GitBranch != nil {
		settings.gitBranch = *req.GitBranch
	}
	if req.RootDir != nil {
		settings.rootDir = *req.RootDir
	}
	if req.BuildCommand != nil {
		settings.buildCommand = *req.BuildCommand
	}
	if req.StartCommand != nil {
		settings.startCommand = *req.StartCommand
	}
	if req.HealthPath != nil {
		settings.healthPath = *req.HealthPath
	}
	if err := validateAppSettings(&settings, false); err != nil {
		return App{}, err
	}

	row, err := s.store.UpdateAppSettings(ctx, sqlc.UpdateAppSettingsParams{
		ID: id, OwnerID: ownerID, Name: settings.name, GitBranch: settings.gitBranch,
		RootDir: settings.rootDir, BuildCommand: settings.buildCommand,
		StartCommand: settings.startCommand, HealthPath: settings.healthPath,
	})
	if isNoRows(err) {
		return App{}, ErrAppNotFound
	}
	if err != nil {
		return App{}, fmt.Errorf("update app settings: %w", err)
	}
	return appDTO(row), nil
}
