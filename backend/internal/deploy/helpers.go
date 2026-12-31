package deploy

import (
	"crypto/rand"
	"errors"
	"fmt"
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
