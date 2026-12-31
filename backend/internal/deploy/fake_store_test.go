package deploy

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// fakeStore is an in-memory store so the full worker pipeline (clone,
// build, start, health check, live, replace) can run in tests without
// Postgres. It mirrors the SQL guards that matter: one active deployment
// per app and status-guarded transitions.
type fakeStore struct {
	mu            sync.Mutex
	apps          map[pgtype.UUID]sqlc.App
	deployments   map[pgtype.UUID]sqlc.Deployment
	logs          []sqlc.DeploymentLog
	envVars       map[pgtype.UUID][]sqlc.EnvVar
	installations map[pgtype.UUID]sqlc.GithubInstallation
	nextLogID     int64
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		apps:          make(map[pgtype.UUID]sqlc.App),
		deployments:   make(map[pgtype.UUID]sqlc.Deployment),
		envVars:       make(map[pgtype.UUID][]sqlc.EnvVar),
		installations: make(map[pgtype.UUID]sqlc.GithubInstallation),
	}
}

func nowTS() pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: time.Now(), Valid: true}
}

func (f *fakeStore) addApp(app sqlc.App) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.apps[app.ID] = app
}

func (f *fakeStore) app(id pgtype.UUID) sqlc.App {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.apps[id]
}

func (f *fakeStore) deployment(id pgtype.UUID) sqlc.Deployment {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.deployments[id]
}

func (f *fakeStore) deploymentLogs(id pgtype.UUID) []sqlc.DeploymentLog {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sqlc.DeploymentLog
	for _, log := range f.logs {
		if log.DeploymentID == id {
			out = append(out, log)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

func (f *fakeStore) GetAppByID(_ context.Context, id pgtype.UUID) (sqlc.App, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.apps[id]
	if !ok {
		return sqlc.App{}, pgx.ErrNoRows
	}
	return app, nil
}

func (f *fakeStore) GetAppByIDAndOwner(_ context.Context, arg sqlc.GetAppByIDAndOwnerParams) (sqlc.App, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.apps[arg.ID]
	if !ok || app.OwnerID != arg.OwnerID {
		return sqlc.App{}, pgx.ErrNoRows
	}
	return app, nil
}

// validAppStatus mirrors the apps_status_check constraint so tests fail
// the way Postgres would if deployment phases leak into apps.status.
func validAppStatus(status string) bool {
	switch status {
	case "idle", "building", "live", "stopped", "crashed":
		return true
	}
	return false
}

func (f *fakeStore) SetAppStatus(_ context.Context, arg sqlc.SetAppStatusParams) (sqlc.App, error) {
	if !validAppStatus(arg.Status) {
		return sqlc.App{}, fmt.Errorf("apps_status_check violated by status %q", arg.Status)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.apps[arg.ID]
	if !ok {
		return sqlc.App{}, pgx.ErrNoRows
	}
	app.Status = arg.Status
	app.UpdatedAt = nowTS()
	f.apps[arg.ID] = app
	return app, nil
}

func (f *fakeStore) SetAppLiveDeployment(_ context.Context, arg sqlc.SetAppLiveDeploymentParams) (sqlc.App, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.apps[arg.ID]
	if !ok {
		return sqlc.App{}, pgx.ErrNoRows
	}
	app.LiveDeploymentID = arg.LiveDeploymentID
	app.LivePort = arg.LivePort
	app.Status = "live"
	app.UpdatedAt = nowTS()
	f.apps[arg.ID] = app
	return app, nil
}

func (f *fakeStore) ClearAppLivePort(_ context.Context, arg sqlc.ClearAppLivePortParams) (sqlc.App, error) {
	if !validAppStatus(arg.Status) {
		return sqlc.App{}, fmt.Errorf("apps_status_check violated by status %q", arg.Status)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.apps[arg.ID]
	if !ok {
		return sqlc.App{}, pgx.ErrNoRows
	}
	app.LivePort = nil
	app.Status = arg.Status
	app.UpdatedAt = nowTS()
	f.apps[arg.ID] = app
	return app, nil
}

func isActiveStatus(status string) bool {
	switch status {
	case "queued", "building", "starting", "health_checking":
		return true
	}
	return false
}

func (f *fakeStore) CreateDeployment(_ context.Context, arg sqlc.CreateDeploymentParams) (sqlc.Deployment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, existing := range f.deployments {
		if existing.AppID == arg.AppID && isActiveStatus(existing.Status) {
			return sqlc.Deployment{}, fmt.Errorf("duplicate active deployment")
		}
	}
	row := sqlc.Deployment{
		ID:             arg.ID,
		AppID:          arg.AppID,
		TriggeredBy:    arg.TriggeredBy,
		Status:         "queued",
		Trigger:        arg.Trigger,
		GitBranch:      arg.GitBranch,
		BuildCommand:   arg.BuildCommand,
		StartCommand:   arg.StartCommand,
		RootDir:        arg.RootDir,
		IdempotencyKey: arg.IdempotencyKey,
		QueuedAt:       nowTS(),
		CreatedAt:      nowTS(),
		UpdatedAt:      nowTS(),
	}
	f.deployments[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetDeploymentByID(_ context.Context, id pgtype.UUID) (sqlc.Deployment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.deployments[id]
	if !ok {
		return sqlc.Deployment{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListDeploymentsByApp(_ context.Context, arg sqlc.ListDeploymentsByAppParams) ([]sqlc.Deployment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sqlc.Deployment
	for _, row := range f.deployments {
		if row.AppID == arg.AppID {
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Time.After(out[j].CreatedAt.Time) })
	if int(arg.Offset) < len(out) {
		out = out[arg.Offset:]
	} else {
		out = nil
	}
	if int(arg.Limit) < len(out) {
		out = out[:arg.Limit]
	}
	return out, nil
}

func (f *fakeStore) GetActiveDeploymentByApp(_ context.Context, appID pgtype.UUID) (sqlc.Deployment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, row := range f.deployments {
		if row.AppID == appID && isActiveStatus(row.Status) {
			return row, nil
		}
	}
	return sqlc.Deployment{}, pgx.ErrNoRows
}

func (f *fakeStore) updateDeployment(id pgtype.UUID, mutate func(*sqlc.Deployment) bool) (sqlc.Deployment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.deployments[id]
	if !ok || !mutate(&row) {
		return sqlc.Deployment{}, pgx.ErrNoRows
	}
	row.UpdatedAt = nowTS()
	f.deployments[id] = row
	return row, nil
}

func (f *fakeStore) UpdateDeploymentStatus(_ context.Context, arg sqlc.UpdateDeploymentStatusParams) (sqlc.Deployment, error) {
	return f.updateDeployment(arg.ID, func(row *sqlc.Deployment) bool {
		row.Status = arg.Status
		return true
	})
}

func (f *fakeStore) MarkDeploymentStarted(_ context.Context, arg sqlc.MarkDeploymentStartedParams) (sqlc.Deployment, error) {
	return f.updateDeployment(arg.ID, func(row *sqlc.Deployment) bool {
		if row.Status != "queued" {
			return false
		}
		row.Status = "building"
		row.GitCommit = arg.GitCommit
		row.StartedAt = nowTS()
		return true
	})
}

func (f *fakeStore) SetDeploymentCommit(_ context.Context, arg sqlc.SetDeploymentCommitParams) (sqlc.Deployment, error) {
	return f.updateDeployment(arg.ID, func(row *sqlc.Deployment) bool {
		row.GitCommit = arg.GitCommit
		return true
	})
}

func (f *fakeStore) MarkDeploymentLive(_ context.Context, arg sqlc.MarkDeploymentLiveParams) (sqlc.Deployment, error) {
	return f.updateDeployment(arg.ID, func(row *sqlc.Deployment) bool {
		if row.Status != "building" && row.Status != "starting" && row.Status != "health_checking" {
			return false
		}
		row.Status = "live"
		row.ReleasePath = arg.ReleasePath
		row.ImageDigest = arg.ImageDigest
		row.FinishedAt = nowTS()
		return true
	})
}

func (f *fakeStore) MarkDeploymentFailed(_ context.Context, arg sqlc.MarkDeploymentFailedParams) (sqlc.Deployment, error) {
	return f.updateDeployment(arg.ID, func(row *sqlc.Deployment) bool {
		if !isActiveStatus(row.Status) {
			return false
		}
		row.Status = "failed"
		row.ErrorCode = arg.ErrorCode
		row.ErrorMessage = arg.ErrorMessage
		row.FinishedAt = nowTS()
		return true
	})
}

func (f *fakeStore) ListQueuedDeployments(_ context.Context) ([]sqlc.Deployment, error) {
	return f.listByStatus(func(status string) bool { return status == "queued" }), nil
}

func (f *fakeStore) ListInterruptedDeployments(_ context.Context) ([]sqlc.Deployment, error) {
	return f.listByStatus(func(status string) bool {
		return status == "building" || status == "starting" || status == "health_checking"
	}), nil
}

func (f *fakeStore) ListCurrentLiveDeployments(_ context.Context) ([]sqlc.Deployment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sqlc.Deployment
	for _, app := range f.apps {
		if !app.LiveDeploymentID.Valid {
			continue
		}
		if row, ok := f.deployments[app.LiveDeploymentID]; ok && row.Status == "live" {
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *fakeStore) listByStatus(match func(string) bool) []sqlc.Deployment {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sqlc.Deployment
	for _, row := range f.deployments {
		if match(row.Status) {
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Time.Before(out[j].CreatedAt.Time) })
	return out
}

func (f *fakeStore) InsertDeploymentLog(_ context.Context, arg sqlc.InsertDeploymentLogParams) (sqlc.DeploymentLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, existing := range f.logs {
		if existing.DeploymentID == arg.DeploymentID && existing.Seq == arg.Seq {
			return sqlc.DeploymentLog{}, fmt.Errorf("duplicate seq")
		}
	}
	f.nextLogID++
	row := sqlc.DeploymentLog{
		ID:           f.nextLogID,
		DeploymentID: arg.DeploymentID,
		Seq:          arg.Seq,
		Phase:        arg.Phase,
		Stream:       arg.Stream,
		Message:      arg.Message,
		CreatedAt:    nowTS(),
	}
	f.logs = append(f.logs, row)
	return row, nil
}

func (f *fakeStore) ListDeploymentLogsAfterSeq(_ context.Context, arg sqlc.ListDeploymentLogsAfterSeqParams) ([]sqlc.DeploymentLog, error) {
	logs := f.deploymentLogs(arg.DeploymentID)
	var out []sqlc.DeploymentLog
	for _, log := range logs {
		if log.Seq > arg.Seq {
			out = append(out, log)
		}
	}
	if int(arg.Limit) < len(out) {
		out = out[:arg.Limit]
	}
	return out, nil
}

func (f *fakeStore) GetMaxDeploymentLogSeq(_ context.Context, deploymentID pgtype.UUID) (int32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var max int32
	for _, log := range f.logs {
		if log.DeploymentID == deploymentID && log.Seq > max {
			max = log.Seq
		}
	}
	return max, nil
}

func (f *fakeStore) ListEnvVarsByApp(_ context.Context, appID pgtype.UUID) ([]sqlc.EnvVar, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sqlc.EnvVar(nil), f.envVars[appID]...), nil
}

func (f *fakeStore) GetGitHubInstallationByID(_ context.Context, id pgtype.UUID) (sqlc.GithubInstallation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	inst, ok := f.installations[id]
	if !ok {
		return sqlc.GithubInstallation{}, pgx.ErrNoRows
	}
	return inst, nil
}
