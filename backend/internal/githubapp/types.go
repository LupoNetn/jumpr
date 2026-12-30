package githubapp

import "errors"

var (
	ErrInstallationNotOwned    = errors.New("github app installation does not belong to the logged-in user")
	ErrOrganizationUnsupported = errors.New("organization installations are not supported yet")
)

type githubAccount struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Type  string `json:"type"`
}

type githubInstallationResponse struct {
	ID      int64         `json:"id"`
	Account githubAccount `json:"account"`
}
