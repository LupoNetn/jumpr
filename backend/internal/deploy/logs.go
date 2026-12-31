package deploy

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

const maxLogMessageLength = 4000

// logWriter assigns monotonic sequence numbers to one deployment's log
// lines and stores them. Build output, runtime output and system lines all
// go through the same writer so seq order is the order lines were seen.
// A failed insert is logged, never fatal: losing a log line must not kill
// a deployment that is otherwise fine.
type logWriter struct {
	store        store
	deploymentID pgtype.UUID
	logger       *slog.Logger

	mu      sync.Mutex
	seq     int32
	secrets []string
}

func newLogWriter(st store, deploymentID pgtype.UUID, startSeq int32, secrets []string, logger *slog.Logger) *logWriter {
	if logger == nil {
		logger = slog.Default()
	}
	return &logWriter{
		store:        st,
		deploymentID: deploymentID,
		logger:       logger,
		seq:          startSeq,
		secrets:      secrets,
	}
}

// addSecrets registers values that must never appear in stored logs, such
// as the clone token and secret env vars learned after the writer exists.
func (w *logWriter) addSecrets(secrets ...string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.secrets = append(w.secrets, secrets...)
}

func (w *logWriter) write(ctx context.Context, phase, stream, message string) {
	message = strings.TrimRight(message, "\r\n")
	if strings.TrimSpace(message) == "" {
		return
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	message = truncate(scrubSecrets(message, w.secrets), maxLogMessageLength)
	if err := w.insertLocked(ctx, phase, stream, message); err != nil {
		// The sequence may be behind the database (for example a line was
		// written before a restart). Resync once and retry.
		maxCtx, cancel := detachedContext(ctx)
		maxSeq, maxErr := w.store.GetMaxDeploymentLogSeq(maxCtx, w.deploymentID)
		cancel()
		if maxErr == nil && maxSeq > w.seq {
			w.seq = maxSeq
			if retryErr := w.insertLocked(ctx, phase, stream, message); retryErr == nil {
				return
			}
		}
		w.logger.Warn("store deployment log line",
			"deployment_id", w.deploymentID.String(), "err", err)
	}
}

func (w *logWriter) insertLocked(ctx context.Context, phase, stream, message string) error {
	w.seq++
	insertCtx, cancel := detachedContext(ctx)
	defer cancel()
	_, err := w.store.InsertDeploymentLog(insertCtx, sqlc.InsertDeploymentLogParams{
		DeploymentID: w.deploymentID,
		Seq:          w.seq,
		Phase:        phase,
		Stream:       stream,
		Message:      message,
	})
	if err != nil {
		w.seq--
		return err
	}
	return nil
}

// copyLines streams a process pipe into the log writer line by line. It
// returns when the pipe closes; callers run it in a goroutine per stream.
func (w *logWriter) copyLines(ctx context.Context, phase, stream string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for scanner.Scan() {
		w.write(ctx, phase, stream, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		w.logger.Debug("deployment log stream ended with error",
			"deployment_id", w.deploymentID.String(), "phase", phase, "err", err)
	}
}

// detachedContext keeps a short database write alive when the pipeline
// context is cancelled (shutdown, build timeout), so status and log writes
// that explain what happened are not lost with it.
func detachedContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
}

// scrub removes registered secrets from text outside the log stream, such
// as the error message stored on the deployment row.
func (w *logWriter) scrub(text string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return scrubSecrets(text, w.secrets)
}
