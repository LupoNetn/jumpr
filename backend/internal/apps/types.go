package apps

import (
	"errors"
	"time"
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
	GitHubInstallationID string `json:"github_installation_id" binding:"required"`
	GitHubRepoID         int64  `json:"github_repo_id" binding:"required,gt=0"`
	Name                 string `json:"name,omitempty"`
	GitBranch            string `json:"git_branch,omitempty"`
	RootDir              string `json:"root_dir,omitempty"`
	BuildCommand         string `json:"build_command" binding:"required"`
	StartCommand         string `json:"start_command" binding:"required"`
	HealthPath           string `json:"health_path,omitempty"`
}

// UpdateAppSettingsRequest is a partial update: only the fields present in
// the JSON body change. Slug, repository, installation and owner are not
// part of this type, so they can never be edited through this endpoint;
// unknown JSON fields are ignored by Gin binding, consistent with create.
type UpdateAppSettingsRequest struct {
	Name         *string `json:"name,omitempty"`
	GitBranch    *string `json:"git_branch,omitempty"`
	RootDir      *string `json:"root_dir,omitempty"`
	BuildCommand *string `json:"build_command,omitempty"`
	StartCommand *string `json:"start_command,omitempty"`
	HealthPath   *string `json:"health_path,omitempty"`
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

type getAppURI struct {
	ID string `uri:"id" binding:"required"`
}
