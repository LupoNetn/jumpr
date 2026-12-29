package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

func testService() *service {
	return &service{config: &config.Config{
		AppEnv:           "development",
		JWTAccessSecret:  "test-access-secret",
		JWTRefreshSecret: "test-refresh-secret",
		FrontendURL:      "http://localhost:3000",
	}}
}

func TestVerifyState(t *testing.T) {
	if !verifyState("abc123", "abc123") {
		t.Fatal("matching state should verify")
	}
	if verifyState("abc123", "xyz789") {
		t.Fatal("mismatched state should not verify")
	}
	if verifyState("", "abc123") || verifyState("abc123", "") {
		t.Fatal("empty state should not verify")
	}
}

func TestCallbackRejectsBadState(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(testService(), testService().config)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/github/callback?code=x&state=wrong", nil)
	req.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "right"})
	ctx.Request = req
	h.callbackHandler(ctx)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad state, got %d", rec.Code)
	}
}

func TestJWTIssueAndParse(t *testing.T) {
	svc := testService()
	var id pgtype.UUID
	if err := id.Scan("11111111-1111-4111-8111-111111111111"); err != nil {
		t.Fatal(err)
	}
	user := sqlc.User{ID: id, GithubLogin: "LupoNetn"}
	tokens, err := svc.issueTokens(user)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := svc.ParseAccessToken(tokens.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != id.String() || claims.GithubLogin != "LupoNetn" || claims.Type != "access" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	// Refresh token must not pass as an access token.
	if _, err := svc.ParseAccessToken(tokens.RefreshToken); err == nil {
		t.Fatal("refresh token should not parse as access token")
	}
	// Tampered token must fail.
	if _, err := svc.ParseAccessToken(tokens.AccessToken + "x"); err == nil {
		t.Fatal("tampered token should fail")
	}
	// Expired token must fail.
	expired, err := svc.signToken(user, "access", -time.Minute, svc.config.JWTAccessSecret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ParseAccessToken(expired); err == nil {
		t.Fatal("expired token should fail")
	}
}

func TestRequireAuthRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/me", RequireAuth(testService()), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}
}

func TestRequireAuthAcceptsBearerToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := testService()
	var id pgtype.UUID
	_ = id.Scan("11111111-1111-4111-8111-111111111111")
	tokens, err := svc.issueTokens(sqlc.User{ID: id, GithubLogin: "LupoNetn"})
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.GET("/me", RequireAuth(svc), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetString(userIDContextKey)})
	})
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with bearer token, got %d", rec.Code)
	}
}
