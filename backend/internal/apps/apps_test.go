package apps

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/db/sqlc"
	"github.com/luponetn/jumpr/internal/githubapp"
)

const (
	userID         = "22222222-2222-4222-8222-222222222222"
	installationID = "11111111-1111-4111-8111-111111111111"
)

func uuid(value string) pgtype.UUID {
	var id pgtype.UUID
	_ = id.Scan(value)
	return id
}

type fakeStore struct {
	installationErr error
	duplicate       bool
	createErrs      []error
	created         []sqlc.CreateAppParams
	apps            []sqlc.App
	getErr          error
	getApp          *sqlc.App
	updated         []sqlc.UpdateAppSettingsParams
	updateErr       error
}

func (f *fakeStore) GetGitHubInstallationByIDAndUser(_ context.Context, arg sqlc.GetGitHubInstallationByIDAndUserParams) (sqlc.GithubInstallation, error) {
	if f.installationErr != nil {
		return sqlc.GithubInstallation{}, f.installationErr
	}
	return sqlc.GithubInstallation{ID: arg.ID, UserID: arg.UserID, InstallationID: 987654, AccountLogin: "LupoNetn", AccountType: "User"}, nil
}
func (f *fakeStore) GetAppByOwnerAndGitHubRepoID(context.Context, sqlc.GetAppByOwnerAndGitHubRepoIDParams) (sqlc.App, error) {
	if f.duplicate {
		return sqlc.App{}, nil
	}
	return sqlc.App{}, pgx.ErrNoRows
}
func (f *fakeStore) CreateApp(_ context.Context, arg sqlc.CreateAppParams) (sqlc.App, error) {
	f.created = append(f.created, arg)
	if len(f.createErrs) > 0 {
		err := f.createErrs[0]
		f.createErrs = f.createErrs[1:]
		if err != nil {
			return sqlc.App{}, err
		}
	}
	now := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	return sqlc.App{
		ID: arg.ID, OwnerID: arg.OwnerID, Name: arg.Name, Slug: arg.Slug, GitUrl: arg.GitUrl,
		GitBranch: arg.GitBranch, RootDir: arg.RootDir, BuildCommand: arg.BuildCommand,
		StartCommand: arg.StartCommand, HealthPath: arg.HealthPath, Status: "idle",
		GithubInstallationID: arg.GithubInstallationID, GithubRepoID: arg.GithubRepoID,
		GithubFullName: arg.GithubFullName, CreatedAt: now, UpdatedAt: now,
	}, nil
}
func (f *fakeStore) ListAppsByOwner(context.Context, pgtype.UUID) ([]sqlc.App, error) {
	return f.apps, nil
}
func (f *fakeStore) GetAppByIDAndOwner(_ context.Context, arg sqlc.GetAppByIDAndOwnerParams) (sqlc.App, error) {
	if f.getErr != nil {
		return sqlc.App{}, f.getErr
	}
	if f.getApp != nil {
		return *f.getApp, nil
	}
	return sqlc.App{
		ID: arg.ID, OwnerID: arg.OwnerID, Name: "jumpr", Slug: "jumpr", Status: "idle",
		GitBranch: "main", RootDir: ".", BuildCommand: "go build ./...",
		StartCommand: "python -m http.server %PORT%", HealthPath: "/",
	}, nil
}
func (f *fakeStore) UpdateAppSettings(_ context.Context, arg sqlc.UpdateAppSettingsParams) (sqlc.App, error) {
	f.updated = append(f.updated, arg)
	if f.updateErr != nil {
		return sqlc.App{}, f.updateErr
	}
	return sqlc.App{
		ID: arg.ID, OwnerID: arg.OwnerID, Name: arg.Name, Slug: "jumpr", Status: "idle",
		GitBranch: arg.GitBranch, RootDir: arg.RootDir, BuildCommand: arg.BuildCommand,
		StartCommand: arg.StartCommand, HealthPath: arg.HealthPath,
	}, nil
}

type fakeVerifier struct {
	repo githubapp.RepositorySummary
	err  error
}

func (f fakeVerifier) VerifyInstallationRepository(context.Context, sqlc.GithubInstallation, int64) (githubapp.RepositorySummary, error) {
	return f.repo, f.err
}

func validRepo() githubapp.RepositorySummary {
	return githubapp.RepositorySummary{
		GitHubInstallationID: installationID, AccountLogin: "LupoNetn", AccountType: "User",
		GitHubRepoID: 42, Name: "jumpr", FullName: "LupoNetn/jumpr", DefaultBranch: "main",
		CloneURL: "https://github.com/LupoNetn/jumpr.git",
	}
}
func validRequest() CreateAppRequest {
	return CreateAppRequest{GitHubInstallationID: installationID, GitHubRepoID: 42, BuildCommand: "go build ./...", StartCommand: "./api"}
}
func testService(store *fakeStore, verifier fakeVerifier) *service {
	return &service{store: store, verifier: verifier, newID: newUUID}
}

func TestCreateAppDerivesGitHubFieldsAndDefaults(t *testing.T) {
	store := &fakeStore{}
	app, err := testService(store, fakeVerifier{repo: validRepo()}).CreateApp(context.Background(), userID, validRequest())
	if err != nil {
		t.Fatal(err)
	}
	if app.Name != "jumpr" || app.Slug != "jumpr" || app.GitBranch != "main" || app.RootDir != "." || app.HealthPath != "/health" {
		t.Fatalf("unexpected app %+v", app)
	}
	if len(store.created) != 1 || store.created[0].GitUrl != "https://github.com/LupoNetn/jumpr.git" || *store.created[0].GithubFullName != "LupoNetn/jumpr" {
		t.Fatalf("github fields not derived: %+v", store.created)
	}
	encoded, _ := json.Marshal(app)
	if strings.Contains(string(encoded), "987654") || strings.Contains(string(encoded), "installation_id\":987") {
		t.Fatalf("numeric installation id leaked: %s", encoded)
	}
}

func TestCreateAppRejectsOtherOwnerInstallation(t *testing.T) {
	store := &fakeStore{installationErr: pgx.ErrNoRows}
	_, err := testService(store, fakeVerifier{repo: validRepo()}).CreateApp(context.Background(), userID, validRequest())
	if !errors.Is(err, ErrInstallationMissing) {
		t.Fatalf("expected installation missing, got %v", err)
	}
}

func TestCreateAppDuplicateAndRepoAccess(t *testing.T) {
	_, err := testService(&fakeStore{duplicate: true}, fakeVerifier{repo: validRepo()}).CreateApp(context.Background(), userID, validRequest())
	if !errors.Is(err, ErrDuplicateRepository) {
		t.Fatalf("duplicate: %v", err)
	}
	_, err = testService(&fakeStore{}, fakeVerifier{err: githubapp.ErrRepositoryNotAccessible}).CreateApp(context.Background(), userID, validRequest())
	if !errors.Is(err, githubapp.ErrRepositoryNotAccessible) {
		t.Fatalf("access: %v", err)
	}
	_, err = testService(&fakeStore{}, fakeVerifier{err: githubapp.ErrGitHubUnavailable}).CreateApp(context.Background(), userID, validRequest())
	if !errors.Is(err, githubapp.ErrGitHubUnavailable) {
		t.Fatalf("github failure: %v", err)
	}
	repo := validRepo()
	repo.Archived = true
	_, err = testService(&fakeStore{}, fakeVerifier{repo: repo}).CreateApp(context.Background(), userID, validRequest())
	if !errors.Is(err, ErrRepositoryArchived) {
		t.Fatalf("archived: %v", err)
	}
}

func TestCreateAppSlugCollisionRetries(t *testing.T) {
	store := &fakeStore{createErrs: []error{&pgconn.PgError{Code: "23505", ConstraintName: "apps_slug_key"}}}
	app, err := testService(store, fakeVerifier{repo: validRepo()}).CreateApp(context.Background(), userID, validRequest())
	if err != nil {
		t.Fatal(err)
	}
	if app.Slug != "jumpr-2" || len(store.created) != 2 {
		t.Fatalf("slug retry failed: %+v attempts=%d", app, len(store.created))
	}
	store = &fakeStore{createErrs: []error{&pgconn.PgError{Code: "23505", ConstraintName: "apps_owner_github_repo_idx"}}}
	_, err = testService(store, fakeVerifier{repo: validRepo()}).CreateApp(context.Background(), userID, validRequest())
	if !errors.Is(err, ErrDuplicateRepository) {
		t.Fatalf("duplicate race: %v", err)
	}
}

func TestSlugifyAndValidation(t *testing.T) {
	cases := map[string]string{"My Cool App!": "my-cool-app", "dashboard": "dashboard-app", "___": "app", "a--b__c": "a-b-c"}
	for input, want := range cases {
		if got := slugify(input); got != want {
			t.Errorf("slugify(%q)=%q want %q", input, got, want)
		}
	}
	for _, mutate := range []func(*CreateAppRequest){
		func(r *CreateAppRequest) { r.RootDir = "../secret" },
		func(r *CreateAppRequest) { r.RootDir = "/etc" },
		func(r *CreateAppRequest) { r.HealthPath = "health" },
		func(r *CreateAppRequest) { r.BuildCommand = "" },
		func(r *CreateAppRequest) { r.GitBranch = "bad..branch" },
	} {
		req := validRequest()
		mutate(&req)
		if err := validateCreateRequest(&req); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("expected invalid input, got %v for %+v", err, req)
		}
	}
}

type fakeAPIService struct{ err error }

func (f fakeAPIService) CreateApp(context.Context, string, CreateAppRequest) (App, error) {
	return App{ID: "app-1", Name: "jumpr", Slug: "jumpr", Status: "idle"}, f.err
}
func (f fakeAPIService) ListApps(context.Context, string) ([]App, error) { return []App{}, f.err }
func (f fakeAPIService) GetApp(context.Context, string, string) (App, error) {
	return App{}, f.err
}
func (f fakeAPIService) UpdateAppSettings(_ context.Context, _, _ string, req UpdateAppSettingsRequest) (App, error) {
	app := App{ID: "app-1", Name: "jumpr", Slug: "jumpr", Status: "idle"}
	if req.StartCommand != nil {
		app.StartCommand = *req.StartCommand
	}
	return app, f.err
}

func TestHandlerBindsJSONAndMapsErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		body string
		err  error
		code int
	}{
		{`{"github_installation_id":"` + installationID + `","github_repo_id":42,"build_command":"b","start_command":"s","git_url":"https://evil.example/x.git"}`, nil, 201}, // unknown fields are ignored by Gin binding; git_url is never accepted into the request type
		{`{"github_installation_id":"` + installationID + `","github_repo_id":42}`, nil, 400},
		{`{"github_installation_id":"` + installationID + `","github_repo_id":42,"build_command":"b","start_command":"s"}`, ErrDuplicateRepository, 409},
		{`{"github_installation_id":"` + installationID + `","github_repo_id":42,"build_command":"b","start_command":"s"}`, githubapp.ErrRepositoryNotAccessible, 403},
		{`{"github_installation_id":"` + installationID + `","github_repo_id":42,"build_command":"b","start_command":"s"}`, githubapp.ErrGitHubUnavailable, 502},
		{`{"github_installation_id":"` + installationID + `","github_repo_id":42,"build_command":"b","start_command":"s"}`, nil, 201},
	} {
		h := NewHandler(fakeAPIService{err: tc.err})
		r := gin.New()
		r.POST("/apps", func(c *gin.Context) { c.Set("user_id", userID); h.createAppHandler(c) })
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/apps", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Errorf("body=%s err=%v code=%d want %d response=%s", tc.body, tc.err, rec.Code, tc.code, rec.Body.String())
		}
	}
}

func TestGetAppOtherOwnerIsNotFound(t *testing.T) {
	svc := testService(&fakeStore{getErr: pgx.ErrNoRows}, fakeVerifier{})
	_, err := svc.GetApp(context.Background(), userID, installationID)
	if !errors.Is(err, ErrAppNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	_ = uuid(userID)
}

func strPtr(value string) *string { return &value }

func TestUpdateAppSettingsMergesAndKeepsImmutable(t *testing.T) {
	store := &fakeStore{}
	svc := testService(store, fakeVerifier{})
	app, err := svc.UpdateAppSettings(context.Background(), userID, installationID, UpdateAppSettingsRequest{
		StartCommand: strPtr("py -m http.server %PORT%"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if app.StartCommand != "py -m http.server %PORT%" || app.Slug != "jumpr" {
		t.Fatalf("unexpected app %+v", app)
	}
	if len(store.updated) != 1 {
		t.Fatalf("updated = %+v", store.updated)
	}
	got := store.updated[0]
	// Untouched fields merge from the saved app, not from zero values.
	if got.Name != "jumpr" || got.GitBranch != "main" || got.RootDir != "." ||
		got.BuildCommand != "go build ./..." || got.HealthPath != "/" {
		t.Fatalf("merge lost saved settings: %+v", got)
	}
}

func TestUpdateAppSettingsOtherOwnerAndValidation(t *testing.T) {
	svc := testService(&fakeStore{getErr: pgx.ErrNoRows}, fakeVerifier{})
	_, err := svc.UpdateAppSettings(context.Background(), userID, installationID, UpdateAppSettingsRequest{
		StartCommand: strPtr("./api"),
	})
	if !errors.Is(err, ErrAppNotFound) {
		t.Fatalf("other owner: %v", err)
	}

	svc = testService(&fakeStore{}, fakeVerifier{})
	for name, req := range map[string]UpdateAppSettingsRequest{
		"empty":           {},
		"blank name":      {Name: strPtr("  ")},
		"blank branch":    {GitBranch: strPtr("")},
		"bad branch":      {GitBranch: strPtr("bad..branch")},
		"root escape":     {RootDir: strPtr("../secret")},
		"root absolute":   {RootDir: strPtr("/etc")},
		"blank build":     {BuildCommand: strPtr("")},
		"blank start":     {StartCommand: strPtr(" ")},
		"relative health": {HealthPath: strPtr("health")},
		"long name":       {Name: strPtr(strings.Repeat("a", maxNameLength+1))},
	} {
		if _, err := svc.UpdateAppSettings(context.Background(), userID, installationID, req); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: expected invalid input, got %v", name, err)
		}
	}
}

func TestUpdateAppSettingsHandlerIgnoresImmutableFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(fakeAPIService{})
	r := gin.New()
	r.PATCH("/apps/:id", func(c *gin.Context) { c.Set("user_id", userID); h.updateAppSettingsHandler(c) })
	rec := httptest.NewRecorder()
	// slug/owner/repo fields are not in the request type: Gin ignores them,
	// exactly like create, so they can never reach the service.
	body := `{"start_command":"npx --yes serve -l %PORT% .","slug":"hacked","owner_id":"x","github_repo_id":1}`
	req := httptest.NewRequest(http.MethodPatch, "/apps/"+installationID, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"slug":"jumpr"`) {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}

	h = NewHandler(fakeAPIService{err: ErrAppNotFound})
	r = gin.New()
	r.PATCH("/apps/:id", func(c *gin.Context) { c.Set("user_id", userID); h.updateAppSettingsHandler(c) })
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/apps/"+installationID, strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other owner code=%d body=%s", rec.Code, rec.Body.String())
	}
}
