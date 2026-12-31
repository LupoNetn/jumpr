package githubapp

import (
	"errors"
	"time"
)

var (
	ErrInstallationNotOwned    = errors.New("github app installation does not belong to the logged-in user")
	ErrOrganizationUnsupported = errors.New("organization installations are not supported yet")
	ErrGitHubUnavailable       = errors.New("github is unavailable")
	ErrRepositoryNotAccessible = errors.New("repository is not accessible through this github installation")
)

type githubAccount struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Type  string `json:"type"`
}

// InstallationSummary is the dashboard-safe view of a stored installation.
// GitHub's numeric installation and account IDs stay backend-only.
type InstallationSummary struct {
	ID           string    `json:"id"`
	AccountLogin string    `json:"account_login"`
	AccountType  string    `json:"account_type"`
	CreatedAt    time.Time `json:"created_at"`
}

type githubInstallationResponse struct {
	ID      int64         `json:"id"`
	Account githubAccount `json:"account"`
}

// RepositorySummary is the dashboard-safe view of one repository selected for
// a GitHub App installation. GitHubInstallationID is Jumpr's row UUID, never
// GitHub's numeric installation ID.
type RepositorySummary struct {
	GitHubInstallationID string     `json:"github_installation_id"`
	AccountLogin         string     `json:"account_login"`
	AccountType          string     `json:"account_type"`
	GitHubRepoID         int64      `json:"github_repo_id"`
	Name                 string     `json:"name"`
	FullName             string     `json:"full_name"`
	Private              bool       `json:"private"`
	DefaultBranch        string     `json:"default_branch"`
	CloneURL             string     `json:"clone_url"`
	HTMLURL              string     `json:"html_url"`
	Language             *string    `json:"language"`
	Description          *string    `json:"description"`
	Archived             bool       `json:"archived"`
	Disabled             bool       `json:"disabled"`
	UpdatedAt            *time.Time `json:"updated_at"`
	PushedAt             *time.Time `json:"pushed_at"`
}

type githubAccessTokenResponse struct {
	Token string `json:"token"`
}

type githubRepository struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	FullName      string     `json:"full_name"`
	Private       bool       `json:"private"`
	DefaultBranch string     `json:"default_branch"`
	CloneURL      string     `json:"clone_url"`
	HTMLURL       string     `json:"html_url"`
	Language      *string    `json:"language"`
	Description   *string    `json:"description"`
	Archived      bool       `json:"archived"`
	Disabled      bool       `json:"disabled"`
	UpdatedAt     *time.Time `json:"updated_at"`
	PushedAt      *time.Time `json:"pushed_at"`
}

type githubRepositoriesResponse struct {
	TotalCount   int                `json:"total_count"`
	Repositories []githubRepository `json:"repositories"`
}

type installCallbackQuery struct {
	State          string `form:"state"`
	InstallationID string `form:"installation_id"`
}
