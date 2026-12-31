package deploy

import (
	"errors"
	"time"
)

var (
	ErrInvalidInput       = errors.New("invalid deployment input")
	ErrAppNotFound        = errors.New("app not found")
	ErrDeploymentNotFound = errors.New("deployment not found")
	ErrActiveDeployment   = errors.New("app already has an active deployment")
)

type CreateDeploymentRequest struct {
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
}

type Deployment struct {
	ID             string     `json:"id"`
	AppID          string     `json:"app_id"`
	TriggeredBy    *string    `json:"triggered_by"`
	Status         string     `json:"status"`
	Trigger        string     `json:"trigger"`
	GitBranch      string     `json:"git_branch"`
	GitCommit      *string    `json:"git_commit"`
	BuildCommand   string     `json:"build_command"`
	StartCommand   string     `json:"start_command"`
	RootDir        string     `json:"root_dir"`
	ReleasePath    *string    `json:"release_path"`
	ImageDigest    *string    `json:"image_digest"`
	ErrorCode      *string    `json:"error_code"`
	ErrorMessage   *string    `json:"error_message"`
	IdempotencyKey *string    `json:"idempotency_key"`
	QueuedAt       time.Time  `json:"queued_at"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// DeploymentLog is one line of build/runtime/system output. Seq is
// monotonic per deployment, so clients poll with after_seq = last seen seq.
type DeploymentLog struct {
	ID           int64     `json:"id"`
	DeploymentID string    `json:"deployment_id"`
	Seq          int32     `json:"seq"`
	Phase        string    `json:"phase"`
	Stream       string    `json:"stream"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
}

// pipelineError carries the stable error_code stored on a failed deployment
// next to the human-readable message shown in logs and the API.
type pipelineError struct {
	code string
	err  error
}

func (e *pipelineError) Error() string { return e.err.Error() }
func (e *pipelineError) Unwrap() error { return e.err }
