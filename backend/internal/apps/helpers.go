package apps

import (
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

const (
	maxNameLength    = 80
	maxBranchLength  = 255
	maxRootDirLength = 255
	maxCommandLength = 500
	maxHealthLength  = 255
	maxSlugLength    = 63
)

var reservedSlugs = map[string]bool{
	"api": true, "admin": true, "www": true, "dashboard": true, "auth": true,
	"login": true, "signup": true, "github": true, "settings": true,
	"projects": true, "repositories": true, "deployments": true,
}

var branchPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

func parseUUID(value string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(strings.TrimSpace(value)); err != nil || !id.Valid {
		return pgtype.UUID{}, fmt.Errorf("%w: invalid id", ErrInvalidInput)
	}
	return id, nil
}

func newUUID() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}

// appSettings is the editable configuration shared by create and settings
// update, so both paths enforce exactly the same bounds.
type appSettings struct {
	name         string
	gitBranch    string
	rootDir      string
	buildCommand string
	startCommand string
	healthPath   string
}

func validateCreateRequest(req *CreateAppRequest) error {
	req.GitHubInstallationID = strings.TrimSpace(req.GitHubInstallationID)
	if req.GitHubInstallationID == "" || req.GitHubRepoID <= 0 {
		return fmt.Errorf("%w: github_installation_id and github_repo_id are required", ErrInvalidInput)
	}
	if _, err := parseUUID(req.GitHubInstallationID); err != nil {
		return err
	}
	// Name and branch may be empty on create: they default from the repo.
	settings := appSettings{
		name: req.Name, gitBranch: req.GitBranch, rootDir: req.RootDir,
		buildCommand: req.BuildCommand, startCommand: req.StartCommand, healthPath: req.HealthPath,
	}
	if err := validateAppSettings(&settings, true); err != nil {
		return err
	}
	req.Name, req.GitBranch, req.RootDir = settings.name, settings.gitBranch, settings.rootDir
	req.BuildCommand, req.StartCommand, req.HealthPath = settings.buildCommand, settings.startCommand, settings.healthPath
	return nil
}

// validateAppSettings trims and bounds editable settings in place.
// allowEmptyNameBranch is create-only, where both default from the repo;
// a settings update always validates the merged, complete values.
func validateAppSettings(settings *appSettings, allowEmptyNameBranch bool) error {
	settings.name = strings.TrimSpace(settings.name)
	settings.gitBranch = strings.TrimSpace(settings.gitBranch)
	settings.rootDir = strings.TrimSpace(settings.rootDir)
	settings.buildCommand = strings.TrimSpace(settings.buildCommand)
	settings.startCommand = strings.TrimSpace(settings.startCommand)
	settings.healthPath = strings.TrimSpace(settings.healthPath)

	if !allowEmptyNameBranch && settings.name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(settings.name) > maxNameLength || hasControl(settings.name) {
		return fmt.Errorf("%w: name is too long or contains control characters", ErrInvalidInput)
	}
	if !allowEmptyNameBranch && settings.gitBranch == "" {
		return fmt.Errorf("%w: git_branch is required", ErrInvalidInput)
	}
	if settings.gitBranch != "" && (len(settings.gitBranch) > maxBranchLength || !branchPattern.MatchString(settings.gitBranch) || strings.Contains(settings.gitBranch, "..") || strings.HasSuffix(settings.gitBranch, "/") || strings.HasSuffix(settings.gitBranch, ".lock")) {
		return fmt.Errorf("%w: git_branch is invalid", ErrInvalidInput)
	}
	if settings.rootDir == "" {
		settings.rootDir = "."
	}
	if len(settings.rootDir) > maxRootDirLength || strings.HasPrefix(settings.rootDir, "/") || strings.Contains(settings.rootDir, "\\") || hasControl(settings.rootDir) {
		return fmt.Errorf("%w: root_dir must be a relative path inside the repository", ErrInvalidInput)
	}
	cleanRoot := path.Clean(settings.rootDir)
	if cleanRoot == ".." || strings.HasPrefix(cleanRoot, "../") {
		return fmt.Errorf("%w: root_dir must stay inside the repository", ErrInvalidInput)
	}
	settings.rootDir = cleanRoot
	if settings.buildCommand == "" || settings.startCommand == "" || len(settings.buildCommand) > maxCommandLength || len(settings.startCommand) > maxCommandLength || hasControl(settings.buildCommand) || hasControl(settings.startCommand) {
		return fmt.Errorf("%w: build_command and start_command are required and must be bounded", ErrInvalidInput)
	}
	if settings.healthPath == "" {
		settings.healthPath = "/health"
	}
	if len(settings.healthPath) > maxHealthLength || !strings.HasPrefix(settings.healthPath, "/") || strings.ContainsAny(settings.healthPath, " \t\r\n?#") || hasControl(settings.healthPath) {
		return fmt.Errorf("%w: health_path must be an absolute path", ErrInvalidInput)
	}
	return nil
}

func hasControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func slugify(value string) string {
	var b strings.Builder
	lastHyphen := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastHyphen = false
			continue
		}
		if b.Len() > 0 && !lastHyphen {
			b.WriteByte('-')
			lastHyphen = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "app"
	}
	if len(slug) > maxSlugLength {
		slug = strings.Trim(slug[:maxSlugLength], "-")
	}
	if reservedSlugs[slug] {
		slug += "-app"
	}
	return slug
}

func slugCandidate(base string, attempt int) string {
	if attempt == 0 {
		return base
	}
	suffix := fmt.Sprintf("-%d", attempt+1)
	trimmed := base
	if len(trimmed)+len(suffix) > maxSlugLength {
		trimmed = strings.Trim(trimmed[:maxSlugLength-len(suffix)], "-")
	}
	return trimmed + suffix
}

func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

func uniqueConstraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName
	}
	return ""
}

func appDTO(row sqlc.App) App {
	dto := App{
		ID: row.ID.String(), Name: row.Name, Slug: row.Slug, Status: row.Status,
		GitBranch: row.GitBranch, RootDir: row.RootDir, BuildCommand: row.BuildCommand,
		StartCommand: row.StartCommand, HealthPath: row.HealthPath,
		GitHubRepoID: row.GithubRepoID, GitHubFullName: row.GithubFullName, LivePort: row.LivePort,
	}
	if row.GithubInstallationID.Valid {
		value := row.GithubInstallationID.String()
		dto.GitHubInstallationID = &value
	}
	if row.LiveDeploymentID.Valid {
		value := row.LiveDeploymentID.String()
		dto.LiveDeploymentID = &value
	}
	if row.CreatedAt.Valid {
		dto.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		dto.UpdatedAt = row.UpdatedAt.Time
	}
	return dto
}
