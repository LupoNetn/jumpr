package githubapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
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
}

func (f fakeService) InstallationURL(state string) (string, error) { return "", nil }
func (f fakeService) CompleteInstallation(ctx context.Context, userID string, installationID int64) (sqlc.GithubInstallation, error) {
	return sqlc.GithubInstallation{}, f.err
}

func (f fakeService) ListInstallations(ctx context.Context, userID string) ([]InstallationSummary, error) {
	return f.installations, f.err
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
