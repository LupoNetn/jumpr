package apps

import (
	"context"
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/auth"
	"github.com/luponetn/jumpr/internal/db/sqlc"
	"github.com/luponetn/jumpr/internal/githubapp"
)

var (
	ErrInvalidInput        = errors.New("invalid app input")
	ErrInstallationMissing = errors.New("github installation not found")
	ErrDuplicateRepository = errors.New("an app already exists for this repository")
	ErrRepositoryArchived  = errors.New("repository is archived or disabled")
	ErrAppNotFound         = errors.New("app not found")
	ErrSlugUnavailable     = errors.New("could not allocate a unique app slug")
)

type CreateAppRequest struct {
	GitHubInstallationID string `json:"github_installation_id"`
	GitHubRepoID         int64  `json:"github_repo_id"`
	Name                 string `json:"name,omitempty"`
	GitBranch            string `json:"git_branch,omitempty"`
	RootDir              string `json:"root_dir,omitempty"`
	BuildCommand         string `json:"build_command"`
	StartCommand         string `json:"start_command"`
	HealthPath           string `json:"health_path,omitempty"`
}

type App struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Slug                 string    `json:"slug"`
	Status               string    `json:"status"`
	GitBranch            string    `json:"git_branch"`
	RootDir              string    `json:"root_dir"`
	BuildCommand         string    `json:"build_command"`
	StartCommand         string    `json:"start_command"`
	HealthPath           string    `json:"health_path"`
	GitHubInstallationID *string   `json:"github_installation_id"`
	GitHubRepoID         *int64    `json:"github_repo_id"`
	GitHubFullName       *string   `json:"github_full_name"`
	LiveDeploymentID     *string   `json:"live_deployment_id"`
	LivePort             *int32    `json:"live_port"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type Service interface {
	CreateApp(ctx context.Context, userID string, req CreateAppRequest) (App, error)
	ListApps(ctx context.Context, userID string) ([]App, error)
	GetApp(ctx context.Context, userID, appID string) (App, error)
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
}

type service struct {
	store    store
	verifier repositoryVerifier
	newID    func() (pgtype.UUID, error)
}

type handler struct{ service Service }

type router struct {
	rg      *gin.RouterGroup
	h       *handler
	authSvc auth.Service
}
