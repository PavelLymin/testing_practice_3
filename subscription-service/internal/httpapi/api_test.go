package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"subscription-service/internal/repository/sqlite"
	"subscription-service/internal/security"
	"subscription-service/internal/service"
)

func TestHTTPSubscriptionLifecycleAndAnalytics(t *testing.T) {
	store, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	users := sqlite.NewUsers(store)
	subs := sqlite.NewSubscriptions(store)
	secret := []byte("a-test-secret-that-is-at-least-32-bytes-long")
	tokens := security.NewTokenManager(secret, time.Hour)
	handler := New(service.NewAuthService(users), service.NewSubscriptionService(subs), service.NewAnalyticsService(subs, "RUB"), tokens)

	register := perform(handler, http.MethodPost, "/api/v1/auth/register", `{"email":"person@example.com","password":"strong-pass"}`, "")
	if register.Code != http.StatusCreated {
		t.Fatalf("register: status=%d body=%s", register.Code, register.Body.String())
	}

	login := perform(handler, http.MethodPost, "/api/v1/auth/login", `{"email":"person@example.com","password":"strong-pass"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login: status=%d body=%s", login.Code, login.Body.String())
	}
	var tokenResponse struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &tokenResponse); err != nil {
		t.Fatal(err)
	}
	if tokenResponse.AccessToken == "" {
		t.Fatal("empty access token")
	}

	unauthorized := perform(handler, http.MethodGet, "/api/v1/subscriptions", "", "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d", unauthorized.Code)
	}

	create := perform(handler, http.MethodPost, "/api/v1/subscriptions", `{
		"name":"Netflix","amount_minor":149900,"billing_period":"monthly",
		"first_payment_date":"2025-01-31","payment_source":"Primary card"
	}`, tokenResponse.AccessToken)
	if create.Code != http.StatusCreated {
		t.Fatalf("create: status=%d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID               int64  `json:"id"`
		FirstPaymentDate string `json:"first_payment_date"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID <= 0 || created.FirstPaymentDate != "2025-01-31" {
		t.Fatalf("unexpected create response: %+v", created)
	}

	analytics := perform(handler, http.MethodGet, "/api/v1/analytics/expenses?from=2025-01-01&to=2025-03-31", "", tokenResponse.AccessToken)
	if analytics.Code != http.StatusOK {
		t.Fatalf("analytics: status=%d body=%s", analytics.Code, analytics.Body.String())
	}
	var report struct {
		Total int64 `json:"total_amount_minor"`
		Count int   `json:"charges_count"`
		Items []struct {
			Date string `json:"charge_date"`
		} `json:"items"`
	}
	if err := json.Unmarshal(analytics.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Total != 449700 || report.Count != 3 {
		t.Fatalf("unexpected analytics: %+v", report)
	}
	if report.Items[1].Date != "2025-02-28" {
		t.Fatalf("expected anchored February date, got %+v", report.Items)
	}

	cancel := perform(handler, http.MethodPost, "/api/v1/subscriptions/1/cancel", `{"cancelled_at":"2025-03-31"}`, tokenResponse.AccessToken)
	if cancel.Code != http.StatusNoContent {
		t.Fatalf("cancel: status=%d body=%s", cancel.Code, cancel.Body.String())
	}
	analytics = perform(handler, http.MethodGet, "/api/v1/analytics/expenses?from=2025-01-01&to=2025-03-31", "", tokenResponse.AccessToken)
	if analytics.Code != http.StatusOK {
		t.Fatalf("analytics after cancel: %d %s", analytics.Code, analytics.Body.String())
	}
	if err := json.Unmarshal(analytics.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Total != 299800 || report.Count != 2 {
		t.Fatalf("cancellation date should be excluded: %+v", report)
	}

	// A second account must not be able to read the first user's subscription.
	secondRegister := perform(handler, http.MethodPost, "/api/v1/auth/register", `{"email":"other@example.com","password":"another-pass"}`, "")
	if secondRegister.Code != http.StatusCreated {
		t.Fatalf("second register: %d %s", secondRegister.Code, secondRegister.Body.String())
	}
	secondLogin := perform(handler, http.MethodPost, "/api/v1/auth/login", `{"email":"other@example.com","password":"another-pass"}`, "")
	if secondLogin.Code != http.StatusOK {
		t.Fatalf("second login: %d %s", secondLogin.Code, secondLogin.Body.String())
	}
	var secondToken struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(secondLogin.Body.Bytes(), &secondToken); err != nil {
		t.Fatal(err)
	}
	foreignRead := perform(handler, http.MethodGet, "/api/v1/subscriptions/1", "", secondToken.AccessToken)
	if foreignRead.Code != http.StatusNotFound {
		t.Fatalf("foreign subscription read status=%d, want 404", foreignRead.Code)
	}
}

func perform(handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
