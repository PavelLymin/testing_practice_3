package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"subscription-service/internal/domain"
	"subscription-service/internal/security"
	"subscription-service/internal/service"
)

type API struct {
	auth          *service.AuthService
	subscriptions *service.SubscriptionService
	analytics     *service.AnalyticsService
	tokens        *security.TokenManager
}

func New(auth *service.AuthService, subscriptions *service.SubscriptionService, analytics *service.AnalyticsService, tokens *security.TokenManager) http.Handler {
	a := &API{auth: auth, subscriptions: subscriptions, analytics: analytics, tokens: tokens}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/register", a.register)
	mux.HandleFunc("POST /api/v1/auth/login", a.login)

	mux.Handle("GET /api/v1/users/me", a.requireAuth(http.HandlerFunc(a.me)))
	mux.Handle("POST /api/v1/subscriptions", a.requireAuth(http.HandlerFunc(a.createSubscription)))
	mux.Handle("GET /api/v1/subscriptions", a.requireAuth(http.HandlerFunc(a.listSubscriptions)))
	mux.Handle("GET /api/v1/subscriptions/{id}", a.requireAuth(http.HandlerFunc(a.getSubscription)))
	mux.Handle("PATCH /api/v1/subscriptions/{id}", a.requireAuth(http.HandlerFunc(a.updateSubscription)))
	mux.Handle("POST /api/v1/subscriptions/{id}/cancel", a.requireAuth(http.HandlerFunc(a.cancelSubscription)))
	mux.Handle("DELETE /api/v1/subscriptions/{id}", a.requireAuth(http.HandlerFunc(a.deleteSubscription)))
	mux.Handle("GET /api/v1/analytics/expenses", a.requireAuth(http.HandlerFunc(a.expenses)))

	return recoverMiddleware(mux)
}

type contextKey string

const userIDKey contextKey = "authenticated-user-id"

func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}
		id, err := a.tokens.Parse(strings.TrimSpace(parts[1]))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUserID(r *http.Request) int64 {
	id, _ := r.Context().Value(userIDKey).(int64)
	return id
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	user, err := a.auth.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	user, err := a.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeAppError(w, err)
		return
	}
	token, expiresAt, err := a.tokens.Generate(user.ID)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{
		AccessToken: token, TokenType: "Bearer", ExpiresAt: expiresAt,
	})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	user, err := a.auth.GetUser(r.Context(), currentUserID(r))
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (a *API) createSubscription(w http.ResponseWriter, r *http.Request) {
	var req CreateSubscriptionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	firstDate, err := parseDate(req.FirstPaymentDate)
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "first_payment_date must use YYYY-MM-DD format")
		return
	}
	sub, err := a.subscriptions.Create(r.Context(), currentUserID(r), req.Name, req.AmountMinor, domain.BillingPeriod(req.BillingPeriod), firstDate, req.PaymentSource)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSubscriptionResponse(sub))
}

func (a *API) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	var status *domain.SubscriptionStatus
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		value := domain.SubscriptionStatus(raw)
		if value != domain.SubscriptionActive && value != domain.SubscriptionCancelled {
			writeError(w, 400, "VALIDATION_ERROR", "status must be active or cancelled")
			return
		}
		status = &value
	}
	items, err := a.subscriptions.List(r.Context(), currentUserID(r), status)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSubscriptionResponses(items))
}

func (a *API) getSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}
	sub, err := a.subscriptions.Get(r.Context(), currentUserID(r), id)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSubscriptionResponse(sub))
}

func (a *API) updateSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}
	var req UpdateSubscriptionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	patch := domain.SubscriptionPatch{
		Name: req.Name, AmountMinor: req.AmountMinor, PaymentSource: req.PaymentSource,
	}
	if req.BillingPeriod != nil {
		period := domain.BillingPeriod(*req.BillingPeriod)
		patch.BillingPeriod = &period
	}
	if req.FirstPaymentDate != nil {
		parsed, err := parseDate(*req.FirstPaymentDate)
		if err != nil {
			writeError(w, 400, "VALIDATION_ERROR", "first_payment_date must use YYYY-MM-DD format")
			return
		}
		patch.FirstPaymentDate = &parsed
	}
	sub, err := a.subscriptions.Update(r.Context(), currentUserID(r), id, patch)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSubscriptionResponse(sub))
}

func (a *API) cancelSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}
	cancelledAt := dateOnly(time.Now().UTC())
	if r.Body != nil && r.ContentLength != 0 {
		var req CancelSubscriptionRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		if req.CancelledAt != nil {
			parsed, err := parseDate(*req.CancelledAt)
			if err != nil {
				writeError(w, 400, "VALIDATION_ERROR", "cancelled_at must use YYYY-MM-DD format")
				return
			}
			cancelledAt = parsed
		}
	}
	if err := a.subscriptions.Cancel(r.Context(), currentUserID(r), id, cancelledAt); err != nil {
		writeAppError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}
	if err := a.subscriptions.Delete(r.Context(), currentUserID(r), id); err != nil {
		writeAppError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) expenses(w http.ResponseWriter, r *http.Request) {
	from, err := parseDate(r.URL.Query().Get("from"))
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "from must use YYYY-MM-DD format")
		return
	}
	to, err := parseDate(r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, 400, "VALIDATION_ERROR", "to must use YYYY-MM-DD format")
		return
	}
	report, err := a.analytics.Expenses(r.Context(), currentUserID(r), from, to)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toExpenseReportResponse(report))
}

func parsePathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, 400, "VALIDATION_ERROR", "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeError(w, 400, "INVALID_JSON", "request body must contain valid JSON")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, 400, "INVALID_JSON", "request body must contain a single JSON value")
		return false
	}
	return true
}

func parseDate(raw string) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return time.Time{}, errors.New("date is required")
	}
	return time.Parse("2006-01-02", raw)
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		writeError(w, 400, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, 401, "UNAUTHORIZED", "invalid email or password")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, 404, "NOT_FOUND", "resource not found")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, 409, "CONFLICT", "resource already exists or operation conflicts with current state")
	default:
		log.Printf("internal error: %v", err)
		writeError(w, 500, "INTERNAL_ERROR", "internal server error")
	}
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic while handling request: %v", recovered)
				writeError(w, 500, "INTERNAL_ERROR", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
