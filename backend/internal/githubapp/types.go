package githubapp

type githubAccount struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Type  string `json:"type"`
}

type githubInstallationResponse struct {
	ID      int64         `json:"id"`
	Account githubAccount `json:"account"`
}
