package deploy

import (
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

func parseUUID(raw string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(raw); err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: invalid uuid", ErrInvalidInput)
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

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func uniqueConstraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName
	}
	return ""
}

func optionalUUID(id pgtype.UUID) *string {
	if !id.Valid {
		return nil
	}
	s := id.String()
	return &s
}

func optionalTime(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func deploymentDTO(row sqlc.Deployment) Deployment {
	return Deployment{
		ID:             row.ID.String(),
		AppID:          row.AppID.String(),
		TriggeredBy:    optionalUUID(row.TriggeredBy),
		Status:         row.Status,
		Trigger:        row.Trigger,
		GitBranch:      row.GitBranch,
		GitCommit:      row.GitCommit,
		BuildCommand:   row.BuildCommand,
		StartCommand:   row.StartCommand,
		RootDir:        row.RootDir,
		ReleasePath:    row.ReleasePath,
		ImageDigest:    row.ImageDigest,
		ErrorCode:      row.ErrorCode,
		ErrorMessage:   row.ErrorMessage,
		IdempotencyKey: row.IdempotencyKey,
		QueuedAt:       row.QueuedAt.Time,
		StartedAt:      optionalTime(row.StartedAt),
		FinishedAt:     optionalTime(row.FinishedAt),
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
	}
}

func deploymentLogDTO(row sqlc.DeploymentLog) DeploymentLog {
	return DeploymentLog{
		ID:           row.ID,
		DeploymentID: row.DeploymentID.String(),
		Seq:          row.Seq,
		Phase:        row.Phase,
		Stream:       row.Stream,
		Message:      row.Message,
		CreatedAt:    row.CreatedAt.Time,
	}
}

// appStatusWhileDeploying is the app status shown while a deployment is
// queued, building, starting or health-checking. Deployment phases are not
// app statuses: apps.status only allows idle|building|live|stopped|crashed
// (apps_status_check), so every in-flight phase maps to 'building'. A
// previous live version keeps serving during a redeploy, so the app stays
// 'live' until the new version replaces it.
func appStatusWhileDeploying(app sqlc.App, deploymentID pgtype.UUID) string {
	if hasOtherLiveDeployment(app, deploymentID) {
		return "live"
	}
	return "building"
}

// appStatusAfterDeploymentFailure maps a failed deployment back to a valid
// app status. 'failed' is a deployment status, never an app status:
//   - previous version still serving      -> live
//   - previous version exists, process gone -> crashed (port cleared)
//   - nothing was ever live               -> idle
func appStatusAfterDeploymentFailure(app sqlc.App, deploymentID pgtype.UUID, previousServing bool) string {
	if hasOtherLiveDeployment(app, deploymentID) {
		if previousServing {
			return "live"
		}
		return "crashed"
	}
	if app.LiveDeploymentID.Valid {
		// Live pointer is this deployment itself; idle would violate the
		// idle check (live_deployment_id must be NULL), so crashed.
		return "crashed"
	}
	return "idle"
}

func hasOtherLiveDeployment(app sqlc.App, deploymentID pgtype.UUID) bool {
	return app.LiveDeploymentID.Valid && app.LiveDeploymentID != deploymentID
}

// scrubSecrets removes secret values (installation token, secret env vars)
// from text that is about to be logged or stored. Short values are skipped
// so a secret like "true" does not mangle ordinary log lines.
func scrubSecrets(text string, secrets []string) string {
	for _, secret := range secrets {
		if len(secret) < 4 {
			continue
		}
		text = strings.ReplaceAll(text, secret, "[redacted]")
	}
	return text
}

func truncate(text string, max int) string {
	if len(text) <= max {
		return text
	}
	return text[:max] + "... [truncated]"
}

// resolveRootDir joins the release directory with the app's root_dir and
// refuses anything that escapes the release. Apps validate root_dir at
// creation; the worker re-checks because it is the code that runs commands.
func resolveRootDir(releaseDir, rootDir string) (string, error) {
	clean := filepath.Clean(strings.TrimSpace(rootDir))
	if clean == "" {
		clean = "."
	}
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("root_dir %q escapes the release directory", rootDir)
	}
	joined := filepath.Join(releaseDir, clean)
	rel, err := filepath.Rel(releaseDir, joined)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("root_dir %q escapes the release directory", rootDir)
	}
	return joined, nil
}
