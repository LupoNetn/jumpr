package githubapp

import (
	"errors"
	"time"
)

var (
	ErrInstallationNotOwned    = errors.New("github app installation does not belong to the logged-in user")
	ErrOrganizationUnsupported = errors.New("organization installations are not supported yet")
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
