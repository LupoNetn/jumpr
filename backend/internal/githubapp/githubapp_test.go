package githubapp

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

func TestVerifyInstallationOwnership(t *testing.T) {
	base := githubInstallationResponse{ID: 42, Account: githubAccount{ID: 1001, Login: "lupo", Type: "User"}}

	if err := verifyInstallationOwnership(base, 42, 1001); err != nil {
		t.Fatalf("owner should pass, got %v", err)
	}
	if err := verifyInstallationOwnership(base, 42, 9999); !errors.Is(err, ErrInstallationNotOwned) {
		t.Fatalf("other user should be rejected, got %v", err)
	}
	if err := verifyInstallationOwnership(base, 43, 1001); err == nil {
		t.Fatal("installation id mismatch should be rejected")
	}
	org := base
	org.Account.Type = "Organization"
	if err := verifyInstallationOwnership(org, 42, 1001); !errors.Is(err, ErrOrganizationUnsupported) {
		t.Fatalf("organization should be rejected for now, got %v", err)
	}
}

type fakeService struct {
	err           error
	installations []InstallationSummary
	repos         []RepositorySummary
}

func (f fakeService) InstallationURL(state string) (string, error) { return "", nil }
func (f fakeService) CompleteInstallation(ctx context.Context, userID string, installationID int64) (sqlc.GithubInstallation, error) {
	return sqlc.GithubInstallation{}, f.err
}

func (f fakeService) ListInstallations(ctx context.Context, userID string) ([]InstallationSummary, error) {
	return f.installations, f.err
}

func (f fakeService) ListRepositories(ctx context.Context, userID string) ([]RepositorySummary, error) {
	return f.repos, f.err
}

func (f fakeService) InstallationToken(context.Context, sqlc.GithubInstallation) (string, error) {
	return "", f.err
}
func (f fakeService) VerifyInstallationRepository(ctx context.Context, installation sqlc.GithubInstallation, githubRepoID int64) (RepositorySummary, error) {
	if f.err != nil {
		return RepositorySummary{}, f.err
	}
	for _, repo := range f.repos {
		if repo.GitHubRepoID == githubRepoID {
			return repo, nil
		}
	}
	return RepositorySummary{}, ErrRepositoryNotAccessible
}

func TestListInstallationsReturnsDashboardSafeFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(fakeService{installations: []InstallationSummary{{
		ID:           "11111111-1111-4111-8111-111111111111",
		AccountLogin: "LupoNetn",
		AccountType:  "User",
	}}}, &config.Config{})
	r := gin.New()
	r.GET("/installations", h.listInstallationsHandler)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/installations", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	installations, ok := body["installations"].([]any)
	if !ok || len(installations) != 1 {
		t.Fatalf("unexpected body %s", rec.Body.String())
	}
	first := installations[0].(map[string]any)
	if first["account_login"] != "LupoNetn" {
		t.Fatalf("unexpected installation %v", first)
	}
	if _, leaked := first["installation_id"]; leaked {
		t.Fatal("numeric installation_id must stay backend-only")
	}
	if _, leaked := first["account_id"]; leaked {
		t.Fatal("numeric account_id must stay backend-only")
	}
}

func callbackRequest(t *testing.T, svc Service, cookieState, query string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := NewHandler(svc, &config.Config{AppEnv: "development", FrontendURL: "http://localhost:3000/dashboard?tab=apps"})
	r := gin.New()
	r.GET("/callback", h.callbackHandler)
	req := httptest.NewRequest(http.MethodGet, "/callback?"+query, nil)
	if cookieState != "" {
		req.AddCookie(&http.Cookie{Name: installStateCookie, Value: cookieState})
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCallbackRejectsBadState(t *testing.T) {
	rec := callbackRequest(t, fakeService{}, "good-state", "state=bad-state&installation_id=42")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for state mismatch, got %d", rec.Code)
	}
}

func TestCallbackRejectsBadInstallationID(t *testing.T) {
	rec := callbackRequest(t, fakeService{}, "s", "state=s&installation_id=abc")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad installation_id, got %d", rec.Code)
	}
}

func TestCallbackOwnershipRejectionIsForbidden(t *testing.T) {
	rec := callbackRequest(t, fakeService{err: ErrInstallationNotOwned}, "s", "state=s&installation_id=42")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unowned installation, got %d", rec.Code)
	}
}

func TestCallbackSuccessRedirectsWithConnectedFlag(t *testing.T) {
	rec := callbackRequest(t, fakeService{}, "s", "state=s&installation_id=42")
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if loc != "http://localhost:3000/dashboard?github=connected&tab=apps" {
		t.Fatalf("unexpected redirect %q", loc)
	}
}

func testService(t *testing.T, apiBaseURL string, installations []sqlc.GithubInstallation) *service {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return &service{
		config:     &config.Config{GithubAppID: "12345", GithubAppPrivateKey: string(pemBytes)},
		httpClient: &http.Client{Timeout: 5 * time.Second},
		apiBaseURL: apiBaseURL,
		installationsByUser: func(context.Context, pgtype.UUID) ([]sqlc.GithubInstallation, error) {
			return installations, nil
		},
	}
}

func testInstallation(t *testing.T) sqlc.GithubInstallation {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan("11111111-1111-4111-8111-111111111111"); err != nil {
		t.Fatal(err)
	}
	return sqlc.GithubInstallation{
		ID: id, InstallationID: 987654, AccountID: 176999013,
		AccountLogin: "LupoNetn", AccountType: "User",
	}
}

func TestListRepositoriesPaginatesAndKeepsSecretsBackendOnly(t *testing.T) {
	var tokenCalls, repoCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/vnd.github+json" || r.Header.Get("X-GitHub-Api-Version") != "2022-11-28" {
			t.Errorf("missing GitHub headers: %v", r.Header)
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/app/installations/987654/access_tokens":
			tokenCalls++
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ey") {
				t.Errorf("token request should carry app JWT")
			}
			fmt.Fprint(w, `{"token":"secret-installation-token"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/installation/repositories":
			repoCalls++
			if r.Header.Get("Authorization") != "Bearer secret-installation-token" {
				t.Errorf("repo request should carry installation token")
			}
			if r.URL.Query().Get("per_page") != "100" {
				t.Errorf("per_page = %q", r.URL.Query().Get("per_page"))
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("page") == "1" {
				fmt.Fprint(w, `{"total_count":101,"repositories":[`)
				for i := 0; i < 100; i++ {
					if i > 0 {
						fmt.Fprint(w, ",")
					}
					fmt.Fprintf(w, `{"id":%d,"name":"repo-%03d","full_name":"LupoNetn/repo-%03d","private":true,"default_branch":"main","clone_url":"https://github.com/LupoNetn/repo-%03d.git","html_url":"https://github.com/LupoNetn/repo-%03d","language":"Go","description":null,"pushed_at":"2026-12-29T10:00:00Z"}`, i+1, i, i, i, i)
				}
				fmt.Fprint(w, `]}`)
			} else {
				fmt.Fprint(w, `{"total_count":101,"repositories":[{"id":101,"name":"newest","full_name":"LupoNetn/newest","private":false,"default_branch":"main","clone_url":"https://github.com/LupoNetn/newest.git","html_url":"https://github.com/LupoNetn/newest","language":null,"description":"Latest work","pushed_at":"2026-12-30T10:00:00Z"}]}`)
			}
		default:
			t.Errorf("unexpected GitHub request %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	svc := testService(t, server.URL, []sqlc.GithubInstallation{testInstallation(t)})
	repos, err := svc.ListRepositories(context.Background(), "22222222-2222-4222-8222-222222222222")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 101 || tokenCalls != 1 || repoCalls != 2 {
		t.Fatalf("repos=%d tokenCalls=%d repoCalls=%d", len(repos), tokenCalls, repoCalls)
	}
	if repos[0].FullName != "LupoNetn/newest" || repos[0].GitHubInstallationID != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("unexpected first repo %+v", repos[0])
	}
	encoded, err := json.Marshal(repos)
	if err != nil {
		t.Fatal(err)
	}
	for _, leaked := range []string{"secret-installation-token", "987654", "176999013", "installation_id\":987654", "account_id"} {
		if strings.Contains(string(encoded), leaked) {
			t.Fatalf("response leaked %q", leaked)
		}
	}
}

func TestListRepositoriesEmptyInstallations(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer server.Close()
	svc := testService(t, server.URL, nil)
	repos, err := svc.ListRepositories(context.Background(), "22222222-2222-4222-8222-222222222222")
	if err != nil {
		t.Fatal(err)
	}
	if repos == nil || len(repos) != 0 || called {
		t.Fatalf("repos=%v called=%v", repos, called)
	}
}

func TestListRepositoriesUpstreamFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer server.Close()
	svc := testService(t, server.URL, []sqlc.GithubInstallation{testInstallation(t)})
	_, err := svc.ListRepositories(context.Background(), "22222222-2222-4222-8222-222222222222")
	if !errors.Is(err, ErrGitHubUnavailable) {
		t.Fatalf("expected ErrGitHubUnavailable, got %v", err)
	}
}

func TestListRepositoriesHandlerEmptyAndFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		svc      fakeService
		want     int
		wantBody string
	}{
		{fakeService{repos: []RepositorySummary{}}, http.StatusOK, `{"repos":[]}`},
		{fakeService{err: ErrGitHubUnavailable}, http.StatusBadGateway, "could not load repositories"},
	} {
		h := NewHandler(tc.svc, &config.Config{})
		r := gin.New()
		r.GET("/repos", h.listRepositoriesHandler)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/repos", nil))
		if rec.Code != tc.want || !strings.Contains(rec.Body.String(), tc.wantBody) {
			t.Fatalf("got %d %s, want %d containing %q", rec.Code, rec.Body.String(), tc.want, tc.wantBody)
		}
	}
}
