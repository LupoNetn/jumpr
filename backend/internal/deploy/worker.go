package deploy

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// worker owns the goroutines draining the deployment queue. One worker
// pool per server process: the channel queue is in-process, so running
// multiple server instances would need a shared queue first.
type worker struct {
	service *service

	mu      sync.Mutex
	started bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func newWorker(s *service) *worker {
	return &worker{service: s}
}

// Start launches the worker pool and recovers work left behind by a
// previous run. It returns immediately; cancelling ctx (or calling
// Shutdown) stops the workers and every live app process.
func (s *service) Start(ctx context.Context) {
	s.worker.start(ctx)
}

func (s *service) Shutdown(ctx context.Context) {
	s.worker.shutdown(ctx)
}

func (w *worker) start(ctx context.Context) {
	w.mu.Lock()
	if w.started {
		w.mu.Unlock()
		return
	}
	w.started = true
	workerCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	w.mu.Unlock()

	s := w.service
	s.logger.Info("starting deployment worker",
		"workers", s.config.workerCount,
		"queue_size", s.config.queueSize,
		"releases_dir", s.config.releasesDir)

	w.recover(workerCtx)

	for i := 0; i < s.config.workerCount; i++ {
		w.wg.Add(1)
		go w.loop(workerCtx)
	}
}

func (w *worker) loop(ctx context.Context) {
	defer w.wg.Done()
	s := w.service
	for {
		select {
		case <-ctx.Done():
			return
		case deploymentID := <-s.queue.ch:
			s.queue.dequeue(deploymentID)
			s.runDeployment(ctx, deploymentID)
		}
	}
}

func (w *worker) shutdown(ctx context.Context) {
	w.mu.Lock()
	cancel := w.cancel
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}

	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		w.service.logger.Warn("deployment worker shutdown timed out")
	}

	// Live app processes are children of this server; they do not outlive it.
	w.service.registry.stopAll(5 * time.Second)
}

// recover reconciles database state with reality after a restart:
//   - building/starting/health_checking deployments were interrupted
//     mid-pipeline, so they are marked failed (error_code 'interrupted')
//     rather than silently rerun; the owner redeploys explicitly.
//   - apps marked live have no process anymore (processes do not survive
//     a restart), so the app is marked 'crashed' and its live port cleared.
//     The deployment row keeps its 'live' history.
//   - queued deployments never started, so they are requeued as-is.
func (w *worker) recover(ctx context.Context) {
	s := w.service
	if s.store == nil {
		return
	}

	if interrupted, err := s.store.ListInterruptedDeployments(ctx); err != nil {
		s.logger.Error("list interrupted deployments", "err", err)
	} else {
		for _, deployment := range interrupted {
			s.failDeployment(ctx, deployment, nil,
				"interrupted", "deployment was interrupted by a server restart")
		}
	}

	if live, err := s.store.ListCurrentLiveDeployments(ctx); err != nil {
		s.logger.Error("list live deployments", "err", err)
	} else {
		for _, deployment := range live {
			s.markAppCrashedAfterRestart(ctx, deployment)
		}
	}

	if queued, err := s.store.ListQueuedDeployments(ctx); err != nil {
		s.logger.Error("list queued deployments", "err", err)
	} else if len(queued) > 0 {
		s.logger.Info("requeueing deployments on startup", "count", len(queued))
		go func() {
			for _, deployment := range queued {
				if !s.queue.enqueueBlocking(ctx, deployment.ID) {
					return
				}
			}
		}()
	}
}

func (s *service) markAppCrashedAfterRestart(ctx context.Context, deployment sqlc.Deployment) {
	app, err := s.store.GetAppByID(ctx, deployment.AppID)
	if err != nil {
		s.logger.Error("load app for live deployment recovery",
			"deployment_id", deployment.ID.String(), "err", err)
		return
	}
	if !app.LiveDeploymentID.Valid || app.LiveDeploymentID != deployment.ID {
		return
	}
	if _, err := s.store.ClearAppLivePort(ctx, sqlc.ClearAppLivePortParams{
		ID:     app.ID,
		Status: "crashed",
	}); err != nil {
		s.logger.Error("mark app crashed after restart", "app_id", app.ID.String(), "err", err)
		return
	}
	logs := s.logWriterFor(ctx, deployment.ID, nil)
	logs.write(ctx, "runtime", "system",
		"app process stopped: server restarted, redeploy to bring it back")
	s.logger.Info("marked app crashed after restart; live process did not survive",
		"app_id", app.ID.String(), "deployment_id", deployment.ID.String())
}

// logWriterFor builds a writer whose sequence continues after the lines
// already stored for the deployment.
func (s *service) logWriterFor(ctx context.Context, deploymentID pgtype.UUID, secrets []string) *logWriter {
	startSeq, err := s.store.GetMaxDeploymentLogSeq(ctx, deploymentID)
	if err != nil {
		s.logger.Warn("read max deployment log seq",
			"deployment_id", deploymentID.String(), "err", err)
		startSeq = 0
	}
	return newLogWriter(s.store, deploymentID, startSeq, secrets, s.logger)
}
