package deploy

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
)

// cloneURLWithToken injects a GitHub App installation token into an
// https://github.com clone URL. Anything else (local path, file:// URL,
// other hosts) is returned unchanged and cloned as-is, which is also how
// local test fixtures deploy. The token-bearing URL must never be logged;
// callers scrub it and reset the remote after cloning so the token is not
// persisted in .git/config.
func cloneURLWithToken(gitURL, token string) string {
	if token == "" {
		return gitURL
	}
	u, err := url.Parse(gitURL)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") {
		return gitURL
	}
	u.User = url.UserPassword("x-access-token", token)
	return u.String()
}

func isGitHubHTTPSURL(gitURL string) bool {
	u, err := url.Parse(gitURL)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Host, "github.com")
}

// cloneRepository clones branch into releaseDir and returns the checked-out
// commit SHA. Clone output goes to the deployment logs with the token
// scrubbed by the log writer.
func cloneRepository(ctx context.Context, logs *logWriter, gitURL, branch, releaseDir string) (string, error) {
	if err := os.MkdirAll(releaseDir, 0o755); err != nil {
		return "", fmt.Errorf("create release directory: %w", err)
	}
	// A retry of the same deployment id starts from a clean directory.
	entries, err := os.ReadDir(releaseDir)
	if err != nil {
		return "", fmt.Errorf("read release directory: %w", err)
	}
	for _, entry := range entries {
		if err := os.RemoveAll(releaseDir + string(os.PathSeparator) + entry.Name()); err != nil {
			return "", fmt.Errorf("clear release directory: %w", err)
		}
	}

	args := []string{"clone", "--quiet"}
	if strings.TrimSpace(branch) != "" {
		args = append(args, "--branch="+branch)
	}
	args = append(args, "--", gitURL, releaseDir)

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = append(baseEnv(), "GIT_TERMINAL_PROMPT=0")
	if err := runCaptured(ctx, cmd, logs, "build"); err != nil {
		return "", err
	}

	// The clone URL may have carried a token; point origin at the clean
	// URL so no credential stays on disk in .git/config.
	if clean := stripURLCredentials(gitURL); clean != gitURL {
		reset := exec.CommandContext(ctx, "git", "-C", releaseDir, "remote", "set-url", "origin", clean)
		if out, err := reset.CombinedOutput(); err != nil {
			logs.write(ctx, "system", "stderr",
				"warning: could not reset git remote url: "+strings.TrimSpace(string(out)))
		}
	}

	rev := exec.CommandContext(ctx, "git", "-C", releaseDir, "rev-parse", "HEAD")
	out, err := rev.Output()
	if err != nil {
		return "", fmt.Errorf("read cloned commit: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func stripURLCredentials(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	u.User = nil
	return u.String()
}
