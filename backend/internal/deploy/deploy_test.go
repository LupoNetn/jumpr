package deploy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/luponetn/jumpr/internal/auth"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

type fakeAuthService struct {
	userID string
}

func (f fakeAuthService) GithubLoginURL(string) (string, error) { return "", nil }
func (f fakeAuthService) CompleteGithubLogin(context.Context, string) (auth.Tokens, sqlc.User, error) {
	return auth.Tokens{}, sqlc.User{}, nil
}
func (f fakeAuthService) RefreshSession(context.Context, string) (auth.Tokens, sqlc.User, error) {
	return auth.Tokens{}, sqlc.User{}, nil
}
func (f fakeAuthService) ParseAccessToken(token string) (auth.Claims, error) {
	if token == "valid-token" {
		return auth.Claims{Subject: f.userID, GithubLogin: "LupoNetn", Type: "access"}, nil
	}
	return auth.Claims{}, pgx.ErrNoRows
}
func (f fakeAuthService) GetUserByID(context.Context, string) (sqlc.User, error) {
	return sqlc.User{}, nil
}

type fakeDeployService struct {
	fn     func(ctx context.Context, userID, appID string, req CreateDeploymentRequest) (Deployment, error)
	listFn func(ctx context.Context, userID, appID string, limit, offset int32) ([]Deployment, error)
	getFn  func(ctx context.Context, userID, appID, deploymentID string) (Deployment, error)
	logsFn func(ctx context.Context, userID, appID, deploymentID string, afterSeq, limit int32) ([]DeploymentLog, error)
}

func (f *fakeDeployService) CreateDeployment(ctx context.Context, userID, appID string, req CreateDeploymentRequest) (Deployment, error) {
	return f.fn(ctx, userID, appID, req)
}

func (f *fakeDeployService) ListDeployments(ctx context.Context, userID, appID string, limit, offset int32) ([]Deployment, error) {
	if f.listFn == nil {
		return []Deployment{}, nil
	}
	return f.listFn(ctx, userID, appID, limit, offset)
}

func (f *fakeDeployService) GetDeployment(ctx context.Context, userID, appID, deploymentID string) (Deployment, error) {
	if f.getFn == nil {
		return Deployment{}, ErrDeploymentNotFound
	}
	return f.getFn(ctx, userID, appID, deploymentID)
}

func (f *fakeDeployService) ListDeploymentLogs(ctx context.Context, userID, appID, deploymentID string, afterSeq, limit int32) ([]DeploymentLog, error) {
	if f.logsFn == nil {
		return []DeploymentLog{}, nil
	}
	return f.logsFn(ctx, userID, appID, deploymentID, afterSeq, limit)
}

func (f *fakeDeployService) Start(context.Context)    {}
func (f *fakeDeployService) Shutdown(context.Context) {}

func setupTestRouter(svc Service, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := engine.Group("/api/v1")
	NewRouter(api, NewHandler(svc, &config.Config{}), fakeAuthService{userID: userID}).SetupRoutes()
	return engine
}

func TestCreateDeploymentRequiresAuth(t *testing.T) {
	engine := setupTestRouter(&fakeDeployService{}, "11111111-1111-4111-8111-111111111111")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/apps/22222222-2222-4222-8222-222222222222/deployments", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", rec.Code)
	}
}

func TestCreateDeploymentStatusCodes(t *testing.T) {
	ownerID := "11111111-1111-4111-8111-111111111111"
	appID := "22222222-2222-4222-8222-222222222222"
	otherAppID := "33333333-3333-4333-8333-333333333333"

	deployed := false
	svc := &fakeDeployService{
		fn: func(_ context.Context, userID, id string, _ CreateDeploymentRequest) (Deployment, error) {
			if id != appID {
				return Deployment{}, ErrAppNotFound
			}
			if deployed {
				return Deployment{}, ErrActiveDeployment
			}
			deployed = true
			return Deployment{
				ID:           "44444444-4444-4444-8444-444444444444",
				AppID:        appID,
				TriggeredBy:  &userID,
				Status:       "queued",
				Trigger:      "manual",
				GitBranch:    "main",
				RootDir:      ".",
				BuildCommand: "npm run build",
				StartCommand: "npm start",
				QueuedAt:     time.Now(),
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}, nil
		},
	}

	engine := setupTestRouter(svc, ownerID)

	// 1. First deploy -> 201
	req := httptest.NewRequest(http.MethodPost, "/api/v1/apps/"+appID+"/deployments", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer valid-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Deployment Deployment `json:"deployment"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Deployment.Status != "queued" || resp.Deployment.Trigger != "manual" {
		t.Fatalf("expected queued/manual, got %s/%s", resp.Deployment.Status, resp.Deployment.Trigger)
	}

	// 2. Second deploy while queued -> 409
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/apps/"+appID+"/deployments", nil)
	req2.Header.Set("Authorization", "Bearer valid-token")
	rec2 := httptest.NewRecorder()
	engine.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec2.Code)
	}

	// 3. Other user's app -> 404
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/apps/"+otherAppID+"/deployments", nil)
	req3.Header.Set("Authorization", "Bearer valid-token")
	rec3 := httptest.NewRecorder()
	engine.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec3.Code)
	}
}

func TestDeploymentReadEndpoints(t *testing.T) {
	ownerID := "11111111-1111-4111-8111-111111111111"
	appID := "22222222-2222-4222-8222-222222222222"
	deploymentID := "44444444-4444-4444-8444-444444444444"

	svc := &fakeDeployService{
		listFn: func(_ context.Context, _, id string, limit, offset int32) ([]Deployment, error) {
			if id != appID {
				return nil, ErrAppNotFound
			}
			if limit != 50 || offset != 0 {
				t.Errorf("default limit/offset = %d/%d, want 50/0", limit, offset)
			}
			return []Deployment{{ID: deploymentID, AppID: appID, Status: "live"}}, nil
		},
		getFn: func(_ context.Context, _, id, depID string) (Deployment, error) {
			if id != appID {
				return Deployment{}, ErrAppNotFound
			}
			if depID != deploymentID {
				return Deployment{}, ErrDeploymentNotFound
			}
			return Deployment{ID: deploymentID, AppID: appID, Status: "live"}, nil
		},
		logsFn: func(_ context.Context, _, id, depID string, afterSeq, limit int32) ([]DeploymentLog, error) {
			if id != appID || depID != deploymentID {
				return nil, ErrDeploymentNotFound
			}
			if afterSeq != 2 {
				t.Errorf("after_seq = %d, want 2", afterSeq)
			}
			return []DeploymentLog{
				{ID: 3, DeploymentID: deploymentID, Seq: 3, Phase: "build", Stream: "stdout", Message: "build-ok"},
				{ID: 4, DeploymentID: deploymentID, Seq: 4, Phase: "system", Stream: "system", Message: "deployment live"},
			}, nil
		},
	}
	engine := setupTestRouter(svc, ownerID)
	get := func(path string, auth bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if auth {
			req.Header.Set("Authorization", "Bearer valid-token")
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	if rec := get("/api/v1/apps/"+appID+"/deployments", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("list without auth = %d, want 401", rec.Code)
	}
	if rec := get("/api/v1/apps/"+appID+"/deployments", true); rec.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := get("/api/v1/apps/33333333-3333-4333-8333-333333333333/deployments", true); rec.Code != http.StatusNotFound {
		t.Fatalf("list other app = %d, want 404", rec.Code)
	}
	if rec := get("/api/v1/apps/"+appID+"/deployments/"+deploymentID, true); rec.Code != http.StatusOK {
		t.Fatalf("get = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := get("/api/v1/apps/"+appID+"/deployments/55555555-5555-4555-8555-555555555555", true); rec.Code != http.StatusNotFound {
		t.Fatalf("get unknown deployment = %d, want 404", rec.Code)
	}

	rec := get("/api/v1/apps/"+appID+"/deployments/"+deploymentID+"/logs?after_seq=2", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("logs = %d: %s", rec.Code, rec.Body.String())
	}
	var logsResp struct {
		Logs         []DeploymentLog `json:"logs"`
		NextAfterSeq int32           `json:"next_after_seq"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &logsResp); err != nil {
		t.Fatal(err)
	}
	if len(logsResp.Logs) != 2 || logsResp.NextAfterSeq != 4 {
		t.Fatalf("logs response = %+v, want 2 logs and next_after_seq 4", logsResp)
	}
	if rec := get("/api/v1/apps/"+appID+"/deployments/"+deploymentID+"/logs?after_seq=nope", true); rec.Code != http.StatusBadRequest {
		t.Fatalf("logs invalid after_seq = %d, want 400", rec.Code)
	}
}
