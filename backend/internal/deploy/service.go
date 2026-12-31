package deploy

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// Service is the deployment API plus the in-process worker that runs the
// deployments it creates. The server starts the worker with Start and stops
// it (and every live app process) with Shutdown.
type Service interface {
	CreateDeployment(ctx context.Context, userID, appID string, req CreateDeploymentRequest) (Deployment, error)
	ListDeployments(ctx context.Context, userID, appID string, limit, offset int32) ([]Deployment, error)
	GetDeployment(ctx context.Context, userID, appID, deploymentID string) (Deployment, error)
	ListDeploymentLogs(ctx context.Context, userID, appID, deploymentID string, afterSeq, limit int32) ([]DeploymentLog, error)

	// Start recovers interrupted work, requeues queued deployments and
	// launches the worker goroutines. It does not block.
	Start(ctx context.Context)
	// Shutdown stops the workers and kills every live app process.
	Shutdown(ctx context.Context)
}

// store is the slice of sqlc queries the deploy module uses. *sqlc.Queries
// satisfies it in production; tests use an in-memory fake so the whole
// pipeline can run without Postgres.
type store interface {
	GetAppByID(ctx context.Context, id pgtype.UUID) (sqlc.App, error)
	GetAppByIDAndOwner(ctx context.Context, arg sqlc.GetAppByIDAndOwnerParams) (sqlc.App, error)
	SetAppStatus(ctx context.Context, arg sqlc.SetAppStatusParams) (sqlc.App, error)
	SetAppLiveDeployment(ctx context.Context, arg sqlc.SetAppLiveDeploymentParams) (sqlc.App, error)
	ClearAppLivePort(ctx context.Context, arg sqlc.ClearAppLivePortParams) (sqlc.App, error)

	CreateDeployment(ctx context.Context, arg sqlc.CreateDeploymentParams) (sqlc.Deployment, error)
	GetDeploymentByID(ctx context.Context, id pgtype.UUID) (sqlc.Deployment, error)
	ListDeploymentsByApp(ctx context.Context, arg sqlc.ListDeploymentsByAppParams) ([]sqlc.Deployment, error)
	GetActiveDeploymentByApp(ctx context.Context, appID pgtype.UUID) (sqlc.Deployment, error)
	UpdateDeploymentStatus(ctx context.Context, arg sqlc.UpdateDeploymentStatusParams) (sqlc.Deployment, error)
	MarkDeploymentStarted(ctx context.Context, arg sqlc.MarkDeploymentStartedParams) (sqlc.Deployment, error)
	SetDeploymentCommit(ctx context.Context, arg sqlc.SetDeploymentCommitParams) (sqlc.Deployment, error)
	MarkDeploymentLive(ctx context.Context, arg sqlc.MarkDeploymentLiveParams) (sqlc.Deployment, error)
	MarkDeploymentFailed(ctx context.Context, arg sqlc.MarkDeploymentFailedParams) (sqlc.Deployment, error)
	ListQueuedDeployments(ctx context.Context) ([]sqlc.Deployment, error)
	ListInterruptedDeployments(ctx context.Context) ([]sqlc.Deployment, error)
	ListCurrentLiveDeployments(ctx context.Context) ([]sqlc.Deployment, error)

	InsertDeploymentLog(ctx context.Context, arg sqlc.InsertDeploymentLogParams) (sqlc.DeploymentLog, error)
	ListDeploymentLogsAfterSeq(ctx context.Context, arg sqlc.ListDeploymentLogsAfterSeqParams) ([]sqlc.DeploymentLog, error)
	GetMaxDeploymentLogSeq(ctx context.Context, deploymentID pgtype.UUID) (int32, error)

	ListEnvVarsByApp(ctx context.Context, appID pgtype.UUID) ([]sqlc.EnvVar, error)
	GetGitHubInstallationByID(ctx context.Context, id pgtype.UUID) (sqlc.GithubInstallation, error)
}

// tokenProvider mints a short-lived GitHub App installation token for
// cloning. githubapp.Service satisfies it; nil means clone without a token
// (public repos and local paths).
type tokenProvider interface {
	InstallationToken(ctx context.Context, installation sqlc.GithubInstallation) (string, error)
}

type service struct {
	store  store
	config workerConfig
	tokens tokenProvider
	logger *slog.Logger

	queue    *deploymentQueue
	registry *processRegistry
	worker   *worker
}

// workerConfig is the deploy module's view of config.Config with defaults
// applied, so a zero-value config still runs a sane worker.
type workerConfig struct {
	workerCount  int
	queueSize    int
	buildTimeout time.Duration
	startTimeout time.Duration
	releasesDir  string
}

func normalizeConfig(cfg *config.Config) workerConfig {
	wc := workerConfig{
		workerCount:  2,
		queueSize:    64,
		buildTimeout: 10 * time.Minute,
		startTimeout: 60 * time.Second,
		releasesDir:  "./releases",
	}
	if cfg == nil {
		return wc
	}
	if cfg.DeployWorkerCount > 0 {
		wc.workerCount = cfg.DeployWorkerCount
	}
	if cfg.DeployQueueSize > 0 {
		wc.queueSize = cfg.DeployQueueSize
	}
	if cfg.DeployBuildTimeout > 0 {
		wc.buildTimeout = cfg.DeployBuildTimeout
	}
	if cfg.DeployStartTimeout > 0 {
		wc.startTimeout = cfg.DeployStartTimeout
	}
	if cfg.DeployReleasesDir != "" {
		wc.releasesDir = cfg.DeployReleasesDir
	}
	return wc
}

func New(queries *sqlc.Queries, cfg *config.Config, tokens tokenProvider, logger *slog.Logger) Service {
	var st store
	if queries != nil {
		st = queries
	}
	return newService(st, cfg, tokens, logger)
}

func newService(st store, cfg *config.Config, tokens tokenProvider, logger *slog.Logger) *service {
	if logger == nil {
		logger = slog.Default()
	}
	wc := normalizeConfig(cfg)
	s := &service{
		store:    st,
		config:   wc,
		tokens:   tokens,
		logger:   logger,
		queue:    newDeploymentQueue(wc.queueSize),
		registry: newProcessRegistry(),
	}
	s.worker = newWorker(s)
	return s
}

func (s *service) CreateDeployment(ctx context.Context, userID, appID string, req CreateDeploymentRequest) (Deployment, error) {
	ownerUUID, err := parseUUID(userID)
	if err != nil {
		return Deployment{}, err
	}
	appUUID, err := parseUUID(appID)
	if err != nil {
		return Deployment{}, err
	}

	app, err := s.store.GetAppByIDAndOwner(ctx, sqlc.GetAppByIDAndOwnerParams{
		ID:      appUUID,
		OwnerID: ownerUUID,
	})
	if isNoRows(err) {
		return Deployment{}, ErrAppNotFound
	}
	if err != nil {
		return Deployment{}, fmt.Errorf("load app: %w", err)
	}

	if _, err := s.store.GetActiveDeploymentByApp(ctx, app.ID); err == nil {
		return Deployment{}, ErrActiveDeployment
	} else if !isNoRows(err) {
		return Deployment{}, fmt.Errorf("check active deployment: %w", err)
	}

	deployID, err := newUUID()
	if err != nil {
		return Deployment{}, fmt.Errorf("generate deployment id: %w", err)
	}

	// The deployments table defaults status to 'queued'; the worker flips it
	// to 'building' when it picks the deployment up.
	row, err := s.store.CreateDeployment(ctx, sqlc.CreateDeploymentParams{
		ID:             deployID,
		AppID:          app.ID,
		TriggeredBy:    ownerUUID,
		Trigger:        "manual",
		GitBranch:      app.GitBranch,
		BuildCommand:   app.BuildCommand,
		StartCommand:   app.StartCommand,
		RootDir:        app.RootDir,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		if uniqueConstraint(err) == "one_active_deployment_per_app" {
			return Deployment{}, ErrActiveDeployment
		}
		return Deployment{}, fmt.Errorf("create deployment: %w", err)
	}

	// The deployment row is the source of truth from here on. A failed app
	// status update or log line must not turn a created deployment into an
	// API error, so those are logged and the deployment still enqueues.
	if _, err := s.store.SetAppStatus(ctx, sqlc.SetAppStatusParams{
		ID:     app.ID,
		Status: appStatusWhileDeploying(app, row.ID, "queued"),
	}); err != nil {
		s.logger.Error("update app status to queued", "app_id", app.ID.String(), "err", err)
	}

	// Write the queued log line before enqueueing so the worker's sequence
	// numbers continue after it instead of racing it.
	logs := newLogWriter(s.store, row.ID, 0, nil, s.logger)
	logs.write(ctx, "system", "system", "deployment queued")

	if !s.queue.enqueue(row.ID) {
		// Channel full (or a duplicate). The row stays 'queued' in the
		// database and startup recovery requeues it on the next boot.
		s.logger.Warn("deployment queue full, leaving deployment queued for startup requeue",
			"deployment_id", row.ID.String(), "app_id", app.ID.String())
	}

	return deploymentDTO(row), nil
}

func (s *service) ListDeployments(ctx context.Context, userID, appID string, limit, offset int32) ([]Deployment, error) {
	app, err := s.loadOwnedApp(ctx, userID, appID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListDeploymentsByApp(ctx, sqlc.ListDeploymentsByAppParams{
		AppID:  app.ID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list deployments: %w", err)
	}
	deployments := make([]Deployment, 0, len(rows))
	for _, row := range rows {
		deployments = append(deployments, deploymentDTO(row))
	}
	return deployments, nil
}

func (s *service) GetDeployment(ctx context.Context, userID, appID, deploymentID string) (Deployment, error) {
	row, err := s.loadOwnedDeployment(ctx, userID, appID, deploymentID)
	if err != nil {
		return Deployment{}, err
	}
	return deploymentDTO(row), nil
}

func (s *service) ListDeploymentLogs(ctx context.Context, userID, appID, deploymentID string, afterSeq, limit int32) ([]DeploymentLog, error) {
	row, err := s.loadOwnedDeployment(ctx, userID, appID, deploymentID)
	if err != nil {
		return nil, err
	}
	logRows, err := s.store.ListDeploymentLogsAfterSeq(ctx, sqlc.ListDeploymentLogsAfterSeqParams{
		DeploymentID: row.ID,
		Seq:          afterSeq,
		Limit:        limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list deployment logs: %w", err)
	}
	logs := make([]DeploymentLog, 0, len(logRows))
	for _, logRow := range logRows {
		logs = append(logs, deploymentLogDTO(logRow))
	}
	return logs, nil
}

func (s *service) loadOwnedApp(ctx context.Context, userID, appID string) (sqlc.App, error) {
	ownerUUID, err := parseUUID(userID)
	if err != nil {
		return sqlc.App{}, err
	}
	appUUID, err := parseUUID(appID)
	if err != nil {
		return sqlc.App{}, err
	}
	app, err := s.store.GetAppByIDAndOwner(ctx, sqlc.GetAppByIDAndOwnerParams{
		ID:      appUUID,
		OwnerID: ownerUUID,
	})
	if isNoRows(err) {
		return sqlc.App{}, ErrAppNotFound
	}
	if err != nil {
		return sqlc.App{}, fmt.Errorf("load app: %w", err)
	}
	return app, nil
}

// loadOwnedDeployment proves the app belongs to the caller and the
// deployment belongs to that app. A deployment from another app is a 404,
// not a hint that it exists.
func (s *service) loadOwnedDeployment(ctx context.Context, userID, appID, deploymentID string) (sqlc.Deployment, error) {
	app, err := s.loadOwnedApp(ctx, userID, appID)
	if err != nil {
		return sqlc.Deployment{}, err
	}
	deployUUID, err := parseUUID(deploymentID)
	if err != nil {
		return sqlc.Deployment{}, err
	}
	row, err := s.store.GetDeploymentByID(ctx, deployUUID)
	if isNoRows(err) || (err == nil && row.AppID != app.ID) {
		return sqlc.Deployment{}, ErrDeploymentNotFound
	}
	if err != nil {
		return sqlc.Deployment{}, fmt.Errorf("load deployment: %w", err)
	}
	return row, nil
}
