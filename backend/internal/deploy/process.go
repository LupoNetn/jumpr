package deploy

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// runningProcess is one live app process started by a deployment. The
// process runs in its own process group so stopping it also stops anything
// the start command spawned (npm -> node, shell -> binary, and so on).
type runningProcess struct {
	appID        pgtype.UUID
	deploymentID pgtype.UUID
	port         int
	cmd          *exec.Cmd
	done         chan struct{}
	waitErr      error
	logs         *logWriter
}

func (p *runningProcess) exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// stop terminates the process group: SIGTERM first, SIGKILL after the
// grace period. It waits for the process to actually exit.
func (p *runningProcess) stop(grace time.Duration) {
	if p.cmd == nil || p.cmd.Process == nil {
		return
	}
	pgid := p.cmd.Process.Pid
	_ = syscall.Kill(-pgid, syscall.SIGTERM)
	select {
	case <-p.done:
		return
	case <-time.After(grace):
	}
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
	<-p.done
}

// processRegistry tracks the live process per app so a new deployment can
// stop the previous one and shutdown can stop everything.
type processRegistry struct {
	mu    sync.Mutex
	byApp map[pgtype.UUID]*runningProcess
}

func newProcessRegistry() *processRegistry {
	return &processRegistry{byApp: make(map[pgtype.UUID]*runningProcess)}
}

// replace registers proc as the app's live process and returns the previous
// one (if any and if it is a different deployment) for the caller to stop
// after the new one is confirmed live.
func (r *processRegistry) replace(proc *runningProcess) *runningProcess {
	r.mu.Lock()
	defer r.mu.Unlock()
	previous := r.byApp[proc.appID]
	r.byApp[proc.appID] = proc
	if previous != nil && previous.deploymentID == proc.deploymentID {
		return nil
	}
	return previous
}

// remove unregisters proc if it is still the app's current process and
// reports whether it was.
func (r *processRegistry) remove(proc *runningProcess) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if current := r.byApp[proc.appID]; current == proc {
		delete(r.byApp, proc.appID)
		return true
	}
	return false
}

func (r *processRegistry) get(appID pgtype.UUID) *runningProcess {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byApp[appID]
}

func (r *processRegistry) stopAll(grace time.Duration) {
	r.mu.Lock()
	procs := make([]*runningProcess, 0, len(r.byApp))
	for _, proc := range r.byApp {
		procs = append(procs, proc)
	}
	r.byApp = make(map[pgtype.UUID]*runningProcess)
	r.mu.Unlock()

	var wg sync.WaitGroup
	for _, proc := range procs {
		wg.Add(1)
		go func(proc *runningProcess) {
			defer wg.Done()
			proc.stop(grace)
		}(proc)
	}
	wg.Wait()
}

// shellCommand builds an owner-configured command. Build and start commands
// come from the app owner and run through sh -c with no sandbox yet; that
// is the documented MVP security boundary (see the PR description).
func shellCommand(ctx context.Context, command, dir string, env []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// On context cancellation kill the whole group, not just the shell.
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// runCaptured runs a command to completion, streaming stdout/stderr lines
// into the deployment logs under the given phase.
func runCaptured(ctx context.Context, cmd *exec.Cmd, logs *logWriter, phase string) error {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		logs.copyLines(ctx, phase, "stdout", stdout)
	}()
	go func() {
		defer wg.Done()
		logs.copyLines(ctx, phase, "stderr", stderr)
	}()
	// Wait closes the pipes, so give the scanners a bounded chance to
	// drain the tail of the output before returning. The bound stops a
	// backgrounded child holding the pipe open from hanging the build.
	waitErrCh := make(chan error, 1)
	go func() { waitErrCh <- cmd.Wait() }()
	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
		return <-waitErrCh
	case waitErr := <-waitErrCh:
		select {
		case <-drained:
		case <-time.After(5 * time.Second):
		}
		return waitErr
	}
}

// startAppProcess launches the start command and streams its output as
// runtime logs. The process is not tied to the pipeline context: it keeps
// serving after the deployment goes live, until it is replaced or the
// server shuts down.
func startAppProcess(app sqlc.App, deployment sqlc.Deployment, dir string, port int, env []string, logs *logWriter) (*runningProcess, error) {
	cmd := shellCommand(context.Background(), deployment.StartCommand, dir, env)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	proc := &runningProcess{
		appID:        app.ID,
		deploymentID: deployment.ID,
		port:         port,
		cmd:          cmd,
		done:         make(chan struct{}),
		logs:         logs,
	}
	// Runtime logs use a background context: they continue for the life of
	// the process, long after the deployment pipeline returns.
	go logs.copyLines(context.Background(), "runtime", "stdout", stdout)
	go logs.copyLines(context.Background(), "runtime", "stderr", stderr)
	go func() {
		proc.waitErr = cmd.Wait()
		close(proc.done)
	}()
	return proc, nil
}

// freePort asks the OS for an unused port. There is an unavoidable race
// between closing the probe listener and the app binding the port; if the
// app loses that race its health check fails and the deployment is marked
// failed instead of silently pointing at someone else's process.
func freePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("find free port: %w", err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// waitHealthy polls the app's health path until it returns 200, the process
// exits, or the timeout passes.
func waitHealthy(ctx context.Context, proc *runningProcess, healthPath string, timeout time.Duration) error {
	if healthPath == "" {
		healthPath = "/"
	}
	url := fmt.Sprintf("http://127.0.0.1:%d%s", proc.port, healthPath)
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)

	for {
		select {
		case <-proc.done:
			if proc.waitErr != nil {
				return &pipelineError{code: "process_exited", err: fmt.Errorf("app process exited before becoming healthy: %w", proc.waitErr)}
			}
			return &pipelineError{code: "process_exited", err: fmt.Errorf("app process exited before becoming healthy")}
		default:
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err == nil {
			resp, err := client.Do(req)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return nil
				}
			}
		}

		if time.Now().After(deadline) {
			return &pipelineError{code: "health_check_failed",
				err: fmt.Errorf("health check %s did not return 200 within %s", healthPath, timeout)}
		}
		select {
		case <-ctx.Done():
			return &pipelineError{code: "interrupted", err: ctx.Err()}
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// baseEnv is the small slice of the server environment build/start/clone
// commands may inherit. The full server environment contains DATABASE_URL,
// JWT secrets and GitHub credentials, which owner commands must never see.
func baseEnv() []string {
	var env []string
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "LANG", "LC_ALL", "USER", "SHELL"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}

// commandEnv builds the environment for build/start commands: a minimal
// base environment plus the app's env vars, plus PORT for the start
// command. Secret values are returned separately so the log writer can
// scrub them.
func commandEnv(envVars []sqlc.EnvVar, port int) (env []string, secrets []string) {
	env = baseEnv()
	for _, envVar := range envVars {
		env = append(env, envVar.Key+"="+envVar.Value)
		if envVar.IsSecret {
			secrets = append(secrets, envVar.Value)
		}
	}
	if port > 0 {
		env = append(env, fmt.Sprintf("PORT=%d", port))
	}
	return env, secrets
}
