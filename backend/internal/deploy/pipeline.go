package deploy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// runDeployment executes one queued deployment end to end:
//
//	queued -> building (clone + build) -> starting -> health_checking -> live
//
// Any failure marks the deployment failed with a stable error_code. The
// previous live process keeps serving until the new one is healthy, so a
// failed redeploy never takes the app down.
func (s *service) runDeployment(ctx context.Context, deploymentID pgtype.UUID) {
	deployment, err := s.store.GetDeploymentByID(ctx, deploymentID)
	if err != nil {
		s.logger.Error("load deployment for worker",
			"deployment_id", deploymentID.String(), "err", err)
		return
	}
	if deployment.Status != "queued" {
		s.logger.Debug("skipping deployment that is not queued",
			"deployment_id", deploymentID.String(), "status", deployment.Status)
		return
	}

	app, err := s.store.GetAppByID(ctx, deployment.AppID)
	if err != nil {
		s.logger.Error("load app for deployment",
			"deployment_id", deploymentID.String(), "err", err)
		s.failDeployment(ctx, deployment, nil, "internal", "could not load app for deployment")
		return
	}

	logs := s.logWriterFor(ctx, deployment.ID, nil)

	// Claim the deployment. MarkDeploymentStarted only matches a queued
	// row, so a duplicate pickup loses here instead of building twice.
	deployment, err = s.store.MarkDeploymentStarted(ctx, sqlc.MarkDeploymentStartedParams{
		ID:        deployment.ID,
		GitCommit: nil,
	})
	if err != nil {
		s.logger.Debug("deployment was already claimed",
			"deployment_id", deploymentID.String(), "err", err)
		return
	}
	s.setAppStatus(ctx, app, appStatusWhileDeploying(app, deployment.ID, "building"))
	logs.write(ctx, "system", "system", "deployment started")

	proc, err := s.executePipeline(ctx, app, deployment, logs)
	if err != nil {
		code, message := pipelineFailure(err)
		s.failDeployment(ctx, deployment, logs, code, message)
		return
	}

	// executePipeline registered the new process and stopped the old one.
	_ = proc
	logs.write(ctx, "system", "system", "deployment live")
}

func (s *service) executePipeline(ctx context.Context, app sqlc.App, deployment sqlc.Deployment, logs *logWriter) (*runningProcess, error) {
	releasesDir, err := filepath.Abs(s.config.releasesDir)
	if err != nil {
		return nil, &pipelineError{code: "internal", err: fmt.Errorf("resolve releases dir: %w", err)}
	}
	releaseDir := filepath.Join(releasesDir, deployment.ID.String())
	rootDir, err := resolveRootDir(releaseDir, deployment.RootDir)
	if err != nil {
		return nil, &pipelineError{code: "invalid_root_dir", err: err}
	}

	envVars, err := s.store.ListEnvVarsByApp(ctx, app.ID)
	if err != nil {
		return nil, &pipelineError{code: "internal", err: fmt.Errorf("load env vars: %w", err)}
	}
	_, secrets := commandEnv(envVars, 0)
	logs.addSecrets(secrets...)

	// --- Clone ---
	cloneURL, token, err := s.cloneURLFor(ctx, app, logs)
	if err != nil {
		return nil, err
	}
	if token != "" {
		logs.addSecrets(token)
	}
	logs.write(ctx, "system", "system",
		fmt.Sprintf("cloning %s (branch %s)", stripURLCredentials(app.GitUrl), deployment.GitBranch))

	cloneCtx, cancelClone := context.WithTimeout(ctx, s.config.buildTimeout)
	commit, err := cloneRepository(cloneCtx, logs, cloneURL, deployment.GitBranch, releaseDir)
	cancelClone()
	if err != nil {
		return nil, &pipelineError{code: failureCode(ctx, cloneCtx, "clone_failed", "clone_timeout"),
			err: fmt.Errorf("clone repository: %w", err)}
	}
	if _, err := s.store.SetDeploymentCommit(ctx, sqlc.SetDeploymentCommitParams{
		ID:        deployment.ID,
		GitCommit: &commit,
	}); err != nil {
		s.logger.Warn("record deployment commit",
			"deployment_id", deployment.ID.String(), "err", err)
	}
	logs.write(ctx, "system", "system", "checked out commit "+commit)

	if info, err := os.Stat(rootDir); err != nil || !info.IsDir() {
		return nil, &pipelineError{code: "invalid_root_dir",
			err: fmt.Errorf("root_dir %q does not exist in the repository", deployment.RootDir)}
	}

	// --- Build ---
	if strings.TrimSpace(deployment.BuildCommand) != "" {
		logs.write(ctx, "build", "system", "running build command: "+deployment.BuildCommand)
		buildEnv, _ := commandEnv(envVars, 0)
		buildCtx, cancelBuild := context.WithTimeout(ctx, s.config.buildTimeout)
		cmd := shellCommand(buildCtx, deployment.BuildCommand, rootDir, buildEnv)
		err := runCaptured(buildCtx, cmd, logs, "build")
		cancelBuild()
		if err != nil {
			code := "build_failed"
			if errors.Is(buildCtx.Err(), context.DeadlineExceeded) {
				code = "build_timeout"
			} else if ctx.Err() != nil {
				code = "interrupted"
			}
			return nil, &pipelineError{code: code,
				err: fmt.Errorf("build command failed: %w", err)}
		}
		logs.write(ctx, "build", "system", "build finished")
	} else {
		logs.write(ctx, "build", "system", "no build command, skipping build")
	}

	// --- Start ---
	if strings.TrimSpace(deployment.StartCommand) == "" {
		return nil, &pipelineError{code: "start_failed", err: fmt.Errorf("start command is empty")}
	}
	if _, err := s.store.UpdateDeploymentStatus(ctx, sqlc.UpdateDeploymentStatusParams{
		ID:     deployment.ID,
		Status: "starting",
	}); err != nil {
		return nil, &pipelineError{code: "internal", err: fmt.Errorf("mark deployment starting: %w", err)}
	}

	port, err := freePort()
	if err != nil {
		return nil, &pipelineError{code: "start_failed", err: err}
	}
	startEnv, _ := commandEnv(envVars, port)
	logs.write(ctx, "runtime", "system",
		fmt.Sprintf("starting app on port %d: %s", port, deployment.StartCommand))
	proc, err := startAppProcess(app, deployment, rootDir, port, startEnv, logs)
	if err != nil {
		return nil, &pipelineError{code: "start_failed",
			err: fmt.Errorf("start app process: %w", err)}
	}
	// From here on, any failure must stop the process we just started.
	healthy := false
	defer func() {
		if !healthy {
			proc.stop(5 * time.Second)
		}
	}()

	// --- Health check ---
	if _, err := s.store.UpdateDeploymentStatus(ctx, sqlc.UpdateDeploymentStatusParams{
		ID:     deployment.ID,
		Status: "health_checking",
	}); err != nil {
		return nil, &pipelineError{code: "internal", err: fmt.Errorf("mark deployment health_checking: %w", err)}
	}
	healthPath := strings.TrimSpace(app.HealthPath)
	if healthPath == "" {
		healthPath = "/"
	} else if !strings.HasPrefix(healthPath, "/") {
		healthPath = "/" + healthPath
	}
	logs.write(ctx, "runtime", "system", "waiting for health check "+healthPath)
	if err := waitHealthy(ctx, proc, healthPath, s.config.startTimeout); err != nil {
		return nil, err
	}

	// --- Live ---
	// Deployment row first, then the app pointer. The two writes are not in
	// one transaction; if the app update fails the process is still serving
	// and the deployment is live, so log it loudly instead of killing a
	// healthy app.
	if _, err := s.store.MarkDeploymentLive(ctx, sqlc.MarkDeploymentLiveParams{
		ID:          deployment.ID,
		ReleasePath: &releaseDir,
		ImageDigest: nil,
	}); err != nil {
		return nil, &pipelineError{code: "internal", err: fmt.Errorf("mark deployment live: %w", err)}
	}
	port32 := int32(port)
	if _, err := s.store.SetAppLiveDeployment(ctx, sqlc.SetAppLiveDeploymentParams{
		ID:               app.ID,
		LiveDeploymentID: deployment.ID,
		LivePort:         &port32,
	}); err != nil {
		s.logger.Error("set app live deployment; app is serving but its live pointer is stale",
			"app_id", app.ID.String(), "deployment_id", deployment.ID.String(), "err", err)
		logs.write(ctx, "system", "stderr",
			"warning: app is live but updating the app live pointer failed")
	}

	previous := s.registry.replace(proc)
	healthy = true
	go s.watchLiveProcess(proc)
	if previous != nil {
		logs.write(ctx, "system", "system", "stopping previous live deployment")
		previous.stop(5 * time.Second)
	}
	return proc, nil
}

// cloneURLFor returns the URL to clone and the token embedded in it (if
// any). Apps with a GitHub installation clone with a short-lived
// installation token; apps without one clone git_url as-is, which covers
// public repositories and local paths.
func (s *service) cloneURLFor(ctx context.Context, app sqlc.App, logs *logWriter) (string, string, error) {
	if !app.GithubInstallationID.Valid || !isGitHubHTTPSURL(app.GitUrl) {
		return app.GitUrl, "", nil
	}
	if s.tokens == nil {
		return "", "", &pipelineError{code: "token_failed",
			err: fmt.Errorf("github app is not configured, cannot clone private repository")}
	}
	installation, err := s.store.GetGitHubInstallationByID(ctx, app.GithubInstallationID)
	if err != nil {
		return "", "", &pipelineError{code: "token_failed",
			err: fmt.Errorf("load github installation: %w", err)}
	}
	// Defense in depth: never mint a token for an installation that does
	// not belong to the app owner.
	if installation.UserID != app.OwnerID {
		return "", "", &pipelineError{code: "token_failed",
			err: fmt.Errorf("github installation does not belong to the app owner")}
	}
	token, err := s.tokens.InstallationToken(ctx, installation)
	if err != nil {
		return "", "", &pipelineError{code: "token_failed",
			err: fmt.Errorf("create github installation token: %w", err)}
	}
	return cloneURLWithToken(app.GitUrl, token), token, nil
}

// failDeployment marks a deployment failed and fixes the app status: back
// to 'live' when a previous version is still serving, otherwise 'failed'
// with no live port. It is also used by startup recovery for interrupted
// deployments, so it tolerates a deployment that already moved on.
func (s *service) failDeployment(ctx context.Context, deployment sqlc.Deployment, logs *logWriter, code, message string) {
	if logs == nil {
		logs = s.logWriterFor(ctx, deployment.ID, nil)
	}
	message = truncate(logs.scrub(message), 1000)
	logs.write(ctx, "system", "stderr", "deployment failed ("+code+"): "+message)

	writeCtx, cancel := detachedContext(ctx)
	defer cancel()
	if _, err := s.store.MarkDeploymentFailed(writeCtx, sqlc.MarkDeploymentFailedParams{
		ID:           deployment.ID,
		ErrorCode:    &code,
		ErrorMessage: &message,
	}); err != nil {
		if !isNoRows(err) {
			s.logger.Error("mark deployment failed",
				"deployment_id", deployment.ID.String(), "err", err)
		}
		return
	}

	app, err := s.store.GetAppByID(writeCtx, deployment.AppID)
	if err != nil {
		s.logger.Error("load app after deployment failure",
			"app_id", deployment.AppID.String(), "err", err)
		return
	}
	if hasOtherLiveDeployment(app, deployment.ID) && s.registry.get(app.ID) != nil {
		// The previous version is still serving; the app never went down.
		s.setAppStatus(writeCtx, app, "live")
		return
	}
	if hasOtherLiveDeployment(app, deployment.ID) {
		// A previous version was live but its process is gone (restart
		// recovery). Startup recovery marks it crashed; do not claim the
		// app is live here.
		if _, err := s.store.ClearAppLivePort(writeCtx, sqlc.ClearAppLivePortParams{
			ID:     app.ID,
			Status: "crashed",
		}); err != nil {
			s.logger.Error("mark app crashed after deployment failure",
				"app_id", app.ID.String(), "err", err)
		}
		return
	}
	if _, err := s.store.ClearAppLivePort(writeCtx, sqlc.ClearAppLivePortParams{
		ID:     app.ID,
		Status: "failed",
	}); err != nil {
		s.logger.Error("mark app failed",
			"app_id", app.ID.String(), "err", err)
	}
}

func (s *service) setAppStatus(ctx context.Context, app sqlc.App, status string) {
	writeCtx, cancel := detachedContext(ctx)
	defer cancel()
	if _, err := s.store.SetAppStatus(writeCtx, sqlc.SetAppStatusParams{
		ID:     app.ID,
		Status: status,
	}); err != nil {
		s.logger.Error("update app status",
			"app_id", app.ID.String(), "status", status, "err", err)
	}
}

func pipelineFailure(err error) (code, message string) {
	var pErr *pipelineError
	if errors.As(err, &pErr) {
		return pErr.code, pErr.err.Error()
	}
	return "internal", err.Error()
}

func failureCode(parent, child context.Context, fallback, timeoutCode string) string {
	if parent.Err() != nil {
		return "interrupted"
	}
	if errors.Is(child.Err(), context.DeadlineExceeded) {
		return timeoutCode
	}
	return fallback
}

// watchLiveProcess notices when a live app process exits on its own and
// marks the app crashed. Exits caused by replacement or shutdown are
// ignored because the process is no longer the registry's current one.
func (s *service) watchLiveProcess(proc *runningProcess) {
	<-proc.done
	if !s.registry.remove(proc) {
		return
	}
	message := "app process exited"
	if proc.waitErr != nil {
		message += ": " + proc.waitErr.Error()
	}
	proc.logs.write(context.Background(), "runtime", "system", message)
	ctx, cancel := detachedContext(context.Background())
	defer cancel()
	if _, err := s.store.ClearAppLivePort(ctx, sqlc.ClearAppLivePortParams{
		ID:     proc.appID,
		Status: "crashed",
	}); err != nil {
		s.logger.Error("mark app crashed after process exit",
			"app_id", proc.appID.String(), "err", err)
	}
}
