package deploy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

func mustUUID(t *testing.T, raw string) pgtype.UUID {
	t.Helper()
	id, err := parseUUID(raw)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

const testOwnerID = "11111111-1111-4111-8111-111111111111"

// makeLocalRepo creates a tiny git repository whose app serves HTTP on
// $PORT. It prints a runtime line containing a secret env var so tests can
// prove log scrubbing.
func makeLocalRepo(t *testing.T) (repoDir, headCommit string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available")
	}
	repoDir = t.TempDir()
	appPy := `import os
from http.server import BaseHTTPRequestHandler, HTTPServer

print("runtime-ready foo=" + os.environ.get("FOO", "") + " secret=" + os.environ.get("SECRET_TOKEN", ""), flush=True)

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = b"ok" if self.path == "/health" else os.environ.get("FOO", "").encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *args):
        pass

HTTPServer(("127.0.0.1", int(os.environ["PORT"])), Handler).serve_forever()
`
	if err := os.WriteFile(filepath.Join(repoDir, "app.py"), []byte(appPy), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-b", "main")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	run("add", "app.py")
	run("commit", "-m", "tiny app")
	return repoDir, run("rev-parse", "HEAD")
}

func testService(t *testing.T, store *fakeStore, startTimeout time.Duration) *service {
	t.Helper()
	cfg := &config.Config{
		DeployWorkerCount:  1,
		DeployQueueSize:    8,
		DeployBuildTimeout: 30 * time.Second,
		DeployStartTimeout: startTimeout,
		DeployReleasesDir:  filepath.Join(t.TempDir(), "releases"),
	}
	return newService(store, cfg, nil, nil)
}

func waitForDeployment(t *testing.T, store *fakeStore, id pgtype.UUID, statuses ...string) sqlc.Deployment {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		row := store.deployment(id)
		for _, status := range statuses {
			if row.Status == status {
				return row
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	row := store.deployment(id)
	t.Fatalf("deployment %s stuck in %q (error %v), want one of %v; logs: %v",
		id, row.Status, row.ErrorMessage, statuses, logMessages(store, id))
	return row
}

func logMessages(store *fakeStore, id pgtype.UUID) []string {
	var messages []string
	for _, log := range store.deploymentLogs(id) {
		messages = append(messages, fmt.Sprintf("%d:%s/%s:%s", log.Seq, log.Phase, log.Stream, log.Message))
	}
	return messages
}

func httpGet(t *testing.T, port int32, path string) (int, string) {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", port, path))
	if err != nil {
		t.Fatalf("GET %s on port %d: %v", path, port, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func portRefused(port int32) bool {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/health", port))
	if err != nil {
		return true
	}
	resp.Body.Close()
	return false
}

// TestWorkerPipelineEndToEnd proves the whole loop against a real local git
// repo and a real process: queued on creation, startup requeue, clone,
// build logs, start with PORT + env vars, health check, live, replacement
// of the previous process on redeploy, and shutdown killing the app.
func TestWorkerPipelineEndToEnd(t *testing.T) {
	repoDir, headCommit := makeLocalRepo(t)
	store := newFakeStore()
	ownerID := mustUUID(t, testOwnerID)
	appID := mustUUID(t, "22222222-2222-4222-8222-222222222222")
	store.addApp(sqlc.App{
		ID:           appID,
		OwnerID:      ownerID,
		Name:         "tiny",
		Slug:         "tiny",
		GitUrl:       repoDir,
		GitBranch:    "main",
		RootDir:      ".",
		BuildCommand: "python3 -m py_compile app.py && echo build-ok",
		StartCommand: "python3 app.py",
		HealthPath:   "/health",
		Status:       "idle",
	})
	store.envVars[appID] = []sqlc.EnvVar{
		{AppID: appID, Key: "FOO", Value: "bar-from-env"},
		{AppID: appID, Key: "SECRET_TOKEN", Value: "supersecretvalue", IsSecret: true},
	}

	svc := testService(t, store, 10*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer svc.Shutdown(context.Background())

	// Create before the worker starts: deployment is queued, app is
	// building (queued is a deployment status, not an app status), and
	// startup recovery is what picks it up.
	created, err := svc.CreateDeployment(ctx, testOwnerID, appID.String(), CreateDeploymentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != "queued" {
		t.Fatalf("created deployment status = %q, want queued", created.Status)
	}
	if got := store.app(appID).Status; got != "building" {
		t.Fatalf("app status after create = %q, want building", got)
	}
	deploymentID := mustUUID(t, created.ID)

	svc.Start(ctx)
	live := waitForDeployment(t, store, deploymentID, "live", "failed")
	if live.Status != "live" {
		t.Fatalf("deployment failed: %v %v; logs %v", live.ErrorCode, live.ErrorMessage, logMessages(store, deploymentID))
	}
	if live.GitCommit == nil || *live.GitCommit != headCommit {
		t.Fatalf("git_commit = %v, want %s", live.GitCommit, headCommit)
	}
	app := store.app(appID)
	if app.Status != "live" || app.LivePort == nil || app.LiveDeploymentID != deploymentID {
		t.Fatalf("app not live after deployment: %+v", app)
	}
	firstPort := *app.LivePort
	if code, body := httpGet(t, firstPort, "/"); code != 200 || body != "bar-from-env" {
		t.Fatalf("live app GET / = %d %q, want 200 bar-from-env (env var not passed?)", code, body)
	}

	logs := store.deploymentLogs(deploymentID)
	joined := strings.Join(logMessages(store, deploymentID), "\n")
	for _, want := range []string{"deployment queued", "deployment started", "build-ok", "runtime-ready", "deployment live"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("logs missing %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "supersecretvalue") {
		t.Fatalf("secret env var leaked into logs:\n%s", joined)
	}
	for i, log := range logs {
		if log.Seq != int32(i+1) {
			t.Fatalf("log seq not monotonic from 1: %v", logMessages(store, deploymentID))
		}
	}

	// Redeploy: the new process replaces the old one.
	second, err := svc.CreateDeployment(ctx, testOwnerID, appID.String(), CreateDeploymentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	secondID := mustUUID(t, second.ID)
	live2 := waitForDeployment(t, store, secondID, "live", "failed")
	if live2.Status != "live" {
		t.Fatalf("second deployment failed: %v; logs %v", live2.ErrorMessage, logMessages(store, secondID))
	}
	app = store.app(appID)
	if app.LiveDeploymentID != secondID || app.LivePort == nil {
		t.Fatalf("app live pointer not moved to second deployment: %+v", app)
	}
	secondPort := *app.LivePort
	if code, _ := httpGet(t, secondPort, "/health"); code != 200 {
		t.Fatalf("second live app health = %d", code)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !portRefused(firstPort) && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if !portRefused(firstPort) {
		t.Fatalf("previous live process on port %d was not stopped", firstPort)
	}

	// Shutdown kills the live app process.
	svc.Shutdown(context.Background())
	if !portRefused(secondPort) {
		t.Fatalf("live app on port %d still serving after shutdown", secondPort)
	}
}

func TestWorkerBuildFailure(t *testing.T) {
	repoDir, _ := makeLocalRepo(t)
	store := newFakeStore()
	appID := mustUUID(t, "22222222-2222-4222-8222-222222222222")
	store.addApp(sqlc.App{
		ID: appID, OwnerID: mustUUID(t, testOwnerID), Name: "tiny", Slug: "tiny",
		GitUrl: repoDir, GitBranch: "main", RootDir: ".",
		BuildCommand: "echo build-boom >&2; exit 3",
		StartCommand: "python3 app.py", HealthPath: "/health", Status: "idle",
	})
	svc := testService(t, store, 5*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer svc.Shutdown(context.Background())
	svc.Start(ctx)

	created, err := svc.CreateDeployment(ctx, testOwnerID, appID.String(), CreateDeploymentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	deploymentID := mustUUID(t, created.ID)
	failed := waitForDeployment(t, store, deploymentID, "failed", "live")
	if failed.Status != "failed" || failed.ErrorCode == nil || *failed.ErrorCode != "build_failed" {
		t.Fatalf("deployment = %q code %v, want failed/build_failed", failed.Status, failed.ErrorCode)
	}
	if got := store.app(appID).Status; got != "idle" {
		t.Fatalf("app status = %q, want idle (failed is a deployment status)", got)
	}
	if joined := strings.Join(logMessages(store, deploymentID), "\n"); !strings.Contains(joined, "build-boom") {
		t.Fatalf("build stderr missing from logs:\n%s", joined)
	}
}

func TestWorkerHealthCheckFailureKillsProcess(t *testing.T) {
	repoDir, _ := makeLocalRepo(t)
	store := newFakeStore()
	appID := mustUUID(t, "22222222-2222-4222-8222-822222222222")
	store.addApp(sqlc.App{
		ID: appID, OwnerID: mustUUID(t, testOwnerID), Name: "tiny", Slug: "tiny",
		GitUrl: repoDir, GitBranch: "main", RootDir: ".",
		BuildCommand: "",
		StartCommand: "sleep 30", HealthPath: "/health", Status: "idle",
	})
	svc := testService(t, store, 1500*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer svc.Shutdown(context.Background())
	svc.Start(ctx)

	created, err := svc.CreateDeployment(ctx, testOwnerID, appID.String(), CreateDeploymentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	deploymentID := mustUUID(t, created.ID)
	failed := waitForDeployment(t, store, deploymentID, "failed", "live")
	if failed.ErrorCode == nil || *failed.ErrorCode != "health_check_failed" {
		t.Fatalf("error_code = %v, want health_check_failed; logs %v", failed.ErrorCode, logMessages(store, deploymentID))
	}
	if svc.registry.get(appID) != nil {
		t.Fatal("unhealthy process was left in the registry")
	}
	if got := store.app(appID).Status; got != "idle" {
		t.Fatalf("app status = %q, want idle (failed is a deployment status)", got)
	}
}

// TestStartupRecovery covers interrupted and previously-live state left by
// a restart: interrupted deployments fail, live apps are marked crashed.
func TestStartupRecovery(t *testing.T) {
	store := newFakeStore()
	ownerID := mustUUID(t, testOwnerID)
	interruptedAppID := mustUUID(t, "22222222-2222-4222-8222-222222222222")
	liveAppID := mustUUID(t, "33333333-3333-4333-8333-333333333333")
	interruptedID := mustUUID(t, "44444444-4444-4444-8444-444444444444")
	liveID := mustUUID(t, "55555555-5555-4555-8555-555555555555")
	port := int32(45678)

	store.addApp(sqlc.App{ID: interruptedAppID, OwnerID: ownerID, Status: "building"})
	store.addApp(sqlc.App{
		ID: liveAppID, OwnerID: ownerID, Status: "live",
		LiveDeploymentID: liveID, LivePort: &port,
	})
	store.deployments[interruptedID] = sqlc.Deployment{
		ID: interruptedID, AppID: interruptedAppID, Status: "building",
		CreatedAt: nowTS(), QueuedAt: nowTS(),
	}
	store.deployments[liveID] = sqlc.Deployment{
		ID: liveID, AppID: liveAppID, Status: "live",
		CreatedAt: nowTS(), QueuedAt: nowTS(),
	}

	svc := testService(t, store, time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer svc.Shutdown(context.Background())
	svc.Start(ctx)

	interrupted := store.deployment(interruptedID)
	if interrupted.Status != "failed" || interrupted.ErrorCode == nil || *interrupted.ErrorCode != "interrupted" {
		t.Fatalf("interrupted deployment = %q %v, want failed/interrupted", interrupted.Status, interrupted.ErrorCode)
	}
	if got := store.app(interruptedAppID).Status; got != "idle" {
		t.Fatalf("interrupted app status = %q, want idle (failed is a deployment status)", got)
	}
	liveApp := store.app(liveAppID)
	if liveApp.Status != "crashed" || liveApp.LivePort != nil {
		t.Fatalf("previously live app = %q port %v, want crashed with no port", liveApp.Status, liveApp.LivePort)
	}
	if got := store.deployment(liveID).Status; got != "live" {
		t.Fatalf("previously live deployment history rewritten to %q", got)
	}
}

func TestQueueEnqueueDedupeAndFull(t *testing.T) {
	queue := newDeploymentQueue(1)
	first := mustUUID(t, "22222222-2222-4222-8222-222222222222")
	second := mustUUID(t, "33333333-3333-4333-8333-333333333333")
	if !queue.enqueue(first) {
		t.Fatal("first enqueue rejected")
	}
	if queue.enqueue(first) {
		t.Fatal("duplicate enqueue accepted")
	}
	if queue.enqueue(second) {
		t.Fatal("enqueue beyond capacity accepted")
	}
	<-queue.ch
	queue.dequeue(first)
	if !queue.enqueue(second) {
		t.Fatal("enqueue after dequeue rejected")
	}
}

func TestCloneURLWithTokenAndScrub(t *testing.T) {
	got := cloneURLWithToken("https://github.com/LupoNetn/jumpr.git", "tok12345")
	if got != "https://x-access-token:tok12345@github.com/LupoNetn/jumpr.git" {
		t.Fatalf("clone URL = %q", got)
	}
	if got := cloneURLWithToken("/local/path/repo", "tok12345"); got != "/local/path/repo" {
		t.Fatalf("local path changed: %q", got)
	}
	if got := cloneURLWithToken("https://example.com/repo.git", "tok12345"); strings.Contains(got, "tok12345") {
		t.Fatalf("token injected into non-github URL: %q", got)
	}
	if got := stripURLCredentials(got); strings.Contains(got, "tok12345") {
		t.Fatalf("credentials not stripped: %q", got)
	}
	if got := scrubSecrets("token is tok12345 ok", []string{"tok12345"}); strings.Contains(got, "tok12345") {
		t.Fatalf("secret not scrubbed: %q", got)
	}
}

func TestCommandEnvDoesNotLeakServerSecrets(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://should-not-leak")
	t.Setenv("JWT_ACCESS_SECRET", "should-not-leak")
	env, secrets := commandEnv([]sqlc.EnvVar{
		{Key: "FOO", Value: "bar"},
		{Key: "API_KEY", Value: "app-secret", IsSecret: true},
	}, 4567)
	joined := strings.Join(env, "\n")
	for _, leaked := range []string{"DATABASE_URL", "JWT_ACCESS_SECRET", "should-not-leak"} {
		if strings.Contains(joined, leaked) {
			t.Fatalf("server secret %q leaked into command env:\n%s", leaked, joined)
		}
	}
	for _, want := range []string{"PATH=", "FOO=bar", "API_KEY=app-secret", "PORT=4567"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("command env missing %q:\n%s", want, joined)
		}
	}
	if len(secrets) != 1 || secrets[0] != "app-secret" {
		t.Fatalf("secrets = %v, want [app-secret]", secrets)
	}
}

// TestAppStatusMapping pins deployment-phase -> app-status mapping against
// apps_status_check (idle|building|live|stopped|crashed). Regression test
// for queued/failed leaking into apps.status.
func TestAppStatusMapping(t *testing.T) {
	deploymentID := mustUUID(t, "22222222-2222-4222-8222-222222222222")
	otherID := mustUUID(t, "33333333-3333-4333-8333-333333333333")

	if got := appStatusWhileDeploying(sqlc.App{}, deploymentID); got != "building" {
		t.Fatalf("while deploying, no live version = %q, want building", got)
	}
	liveApp := sqlc.App{LiveDeploymentID: otherID}
	if got := appStatusWhileDeploying(liveApp, deploymentID); got != "live" {
		t.Fatalf("while deploying, previous live = %q, want live", got)
	}

	cases := []struct {
		name    string
		app     sqlc.App
		serving bool
		want    string
	}{
		{"nothing ever live", sqlc.App{}, false, "idle"},
		{"previous still serving", liveApp, true, "live"},
		{"previous process gone", liveApp, false, "crashed"},
		{"live pointer is failed deployment", sqlc.App{LiveDeploymentID: deploymentID}, false, "crashed"},
	}
	for _, tc := range cases {
		if got := appStatusAfterDeploymentFailure(tc.app, deploymentID, tc.serving); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
