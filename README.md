# Jumpr

Push code. See it live.

Jumpr is a small deployment platform built from scratch in Go and Next.js: log in with GitHub, connect selected repositories through a GitHub App, import a repo as an app, click Deploy, watch real build logs, and get a health-checked running process.

First proven end to end on 2026-12-31: a real GitHub repo was cloned, built, started on an internal port, passed its health check, and went live in 33 seconds on a local machine.

## Status

Working local MVP. It runs on one machine and deploys apps as plain processes. It is not hosted publicly yet, and it is not a full Vercel/Render replacement.

Works today:

- GitHub OAuth login with short-lived access JWT and refresh cookie
- GitHub App installation flow for selected-repository access (personal accounts)
- Repository listing from the installation, sorted by recent push
- Create app from a verified repository; the backend derives repo URL, full name, and default branch from GitHub, never from the client
- Dashboard with Overview, Repositories, Projects, and a dedicated project page (Overview / Deployments / Logs / Settings)
- Editable app settings: name, branch, root directory, build command, start command, health path
- Deploy loop: queued deployment, clone with a temporary installation token, build, start on an allocated internal port with `PORT` injected, health check, live flip only after health passes
- Deployment history and ordered build/runtime/system logs in Postgres
- Failed deploys never replace the currently live version
- Cross-platform process handling: Windows (`cmd /C`, `taskkill` tree cleanup) and Unix (`sh -c`, process groups)

Not built yet:

- Router by slug / public app URLs (live apps answer on their internal port, e.g. `http://localhost:<live_port>`)
- Docker isolation or sandboxing; deployed code runs as a plain process on the host
- Environment-variable CRUD UI and encryption at rest for stored env values
- Push-to-deploy webhooks, rollback UI, stop/restart controls
- Organization GitHub App installations (rejected until user-token verification is implemented)
- Custom domains, SSL, billing, teams, multi-server scaling
- Server-side refresh-token revocation

## How a deploy works

```text
Deploy clicked
  -> deployment row created (queued), config snapshotted from the app
  -> worker claims it, signs a GitHub App JWT, exchanges it for a
     temporary installation token, clones the repo and branch
  -> build command runs in root_dir, output streamed to deployment_logs
  -> start command runs on a free internal port with PORT injected
  -> health path is polled until it returns success or times out
  -> only then: live_deployment_id + live_port + status flip to live
  -> any failure before that leaves the old live version serving
```

Postgres is both the queue and the history: deployment rows move through `queued -> building -> starting -> health_checking -> live | failed`, and a partial unique index allows only one active deployment per app.

## Architecture

```text
frontend/  Next.js 16 + React 19 + TypeScript dashboard and landing page
backend/   Go API and deploy worker
  cmd/               entrypoint
  internal/auth      GitHub OAuth login, JWT sessions, RequireAuth
  internal/githubapp GitHub App install/callback, repo listing, repo verification
  internal/apps      create/list/get apps, editable settings
  internal/deploy    deployment API, worker, clone/build/start/health pipeline
  internal/db        goose migrations, sqlc queries and generated code
  internal/config    environment configuration
  internal/server    route wiring, CORS, health endpoint
  internal/logger    structured logging
```

Core tables: `users`, `apps`, `deployments`, `deployment_logs`, `env_vars`, `github_installations`.

Backend modules follow one structure: the service interface and struct live in `service.go`, the handler struct in `handler.go`, the router struct in `router.go`, request/response types in `types.go`, helpers in `helpers.go`. Handlers bind with Gin (`c.ShouldBindJSON`, `c.ShouldBindQuery`, `c.ShouldBindUri`).

## API

```text
GET   /health
GET   /api/v1/auth/github
GET   /api/v1/auth/github/callback
POST  /api/v1/auth/refresh
POST  /api/v1/auth/logout
GET   /api/v1/auth/me
GET   /api/v1/github/install
GET   /api/v1/github/install/callback
GET   /api/v1/github/installations
GET   /api/v1/github/repos
POST  /api/v1/apps
GET   /api/v1/apps
GET   /api/v1/apps/:id
PATCH /api/v1/apps/:id
POST  /api/v1/apps/:id/deployments
GET   /api/v1/apps/:id/deployments
GET   /api/v1/apps/:id/deployments/:deploymentId
GET   /api/v1/apps/:id/deployments/:deploymentId/logs
```

All app, GitHub, and deployment routes require authentication and are owner-scoped. Numeric GitHub installation IDs and installation tokens never leave the backend.

## Local setup

Prerequisites: Go, Node.js, PostgreSQL, a GitHub OAuth App for login, and a GitHub App for repository access.

Backend:

```bash
cd backend
cp .env.example .env   # fill in your own values, never commit .env or *.pem
goose up               # run migrations (GOOSE_DRIVER / GOOSE_DBSTRING / GOOSE_MIGRATION_DIR)
go run ./cmd/...       # API on :6060 by default
```

Key environment variables (see `backend/.env.example` for the full list):

```env
PORT=6060
DATABASE_URL=postgres://...
JWT_ACCESS_SECRET=...
JWT_REFRESH_SECRET=...
GITHUB_CLIENT_ID=...
GITHUB_CLIENT_SECRET=...
GITHUB_REDIRECT_URI=http://localhost:6060/api/v1/auth/github/callback
GITHUB_APP_ID=...
GITHUB_APP_SLUG=...
GITHUB_APP_CLIENT_ID=...
GITHUB_APP_PRIVATE_KEY_PATH=./.github-app-private-key.pem
FRONTEND_URL=http://localhost:3000/dashboard
CORS_ORIGINS=http://localhost:3000
```

Frontend:

```bash
cd frontend
cp .env.example .env.local   # NEXT_PUBLIC_API_URL=http://localhost:6060
npm install
npm run dev                  # http://localhost:3000
```

Then open the frontend, continue with GitHub, connect selected repositories, import one, set build/start commands and a health path, and deploy. Your app must listen on the `PORT` environment variable Jumpr injects. For a static site, a start command such as `py -m http.server %PORT%` on Windows (or `python3 -m http.server $PORT` on Unix) with health path `/` works.

## Verification

```bash
cd backend && go test ./... && go vet ./... && go build ./...
cd frontend && npm run lint && npx tsc --noEmit && npm run build
```

## Security notes

- Never commit `.env` files or GitHub App private keys (`*.pem` is gitignored).
- Installation tokens are temporary, held in memory only, and never logged or sent to the frontend.
- A bare `installation_id` is never trusted: the callback verifies the installation belongs to the logged-in GitHub account.
- Deployed apps currently run unsandboxed on the host. Do not deploy untrusted code until Docker isolation lands.
