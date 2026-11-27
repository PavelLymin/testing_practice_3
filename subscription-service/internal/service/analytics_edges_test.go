package service

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"subscription-service/internal/domain"
)

func TestExpensesValidatesRangeBeforeRepositoryAccess(t *testing.T) {
	called := false
	svc := NewAnalyticsService(stubSubscriptionRepository{
		listFn: func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			called = true
			return nil, nil
		},
	}, "RUB")
	_, err := svc.Expenses(context.Background(), 1, mustDate(t, "2025-02-01"), mustDate(t, "2025-01-31"))
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("error = %v, want validation error", err)
	}
	if called {
		t.Fatal("repository must not be called for invalid period")
	}
}

func TestExpensesPropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("read failed")
	svc := NewAnalyticsService(stubSubscriptionRepository{
		listFn: func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			return nil, wantErr
		},
	}, "EUR")
	_, err := svc.Expenses(context.Background(), 1, mustDate(t, "2025-01-01"), mustDate(t, "2025-01-31"))
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestExpensesEmptyResultAndNormalizesPeriod(t *testing.T) {
	svc := NewAnalyticsService(stubSubscriptionRepository{
		listFn: func(_ context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			if userID != 19 || status != nil {
				t.Fatalf("unexpected list args: user=%d status=%v", userID, status)
			}
			return nil, nil
		},
	}, "RUB")
	from := mustDate(t, "2025-01-01").Add(21 * time.Hour)
	to := mustDate(t, "2025-01-31").Add(10 * time.Hour)
	got, err := svc.Expenses(context.Background(), 19, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalAmountMinor != 0 || got.ChargesCount != 0 || got.Items == nil || len(got.Items) != 0 {
		t.Fatalf("unexpected empty report: %+v", got)
	}
	if got.From.Format("2006-01-02") != "2025-01-01" || got.To.Format("2006-01-02") != "2025-01-31" || got.Currency != "RUB" {
		t.Fatalf("period/currency not normalized: %+v", got)
	}
}

func TestExpensesCoversActiveYearlyCancellationAndSortedTieBranches(t *testing.T) {
	cancelledOn := mustDate(t, "2025-02-28")
	cancelledWithoutDate := domain.Subscription{
		ID: 4, Name: "Cancelled without date", AmountMinor: 300,
		BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-01"),
		Status: domain.SubscriptionCancelled,
	}
	subs := []domain.Subscription{
		{
			ID: 5, Name: "Monthly", AmountMinor: 100,
			BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-31"),
			Status: domain.SubscriptionActive,
		},
		{
			ID: 2, Name: "Yearly", AmountMinor: 500,
			BillingPeriod: domain.BillingYearly, FirstPaymentDate: mustDate(t, "2025-01-01"),
			Status: domain.SubscriptionActive,
		},
		{
			ID: 3, Name: "Cancelled on Feb 28", AmountMinor: 200,
			BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-31"),
			Status: domain.SubscriptionCancelled, CancelledAt: &cancelledOn,
		},
		cancelledWithoutDate,
		{
			ID: 1, Name: "Same-day second ID", AmountMinor: 50,
			BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-31"),
			Status: domain.SubscriptionActive,
		},
	}
	svc := NewAnalyticsService(stubSubscriptionRepository{
		listFn: func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			return subs, nil
		},
	}, "RUB")
	got, err := svc.Expenses(context.Background(), 1, mustDate(t, "2025-01-01"), mustDate(t, "2025-03-31"))
	if err != nil {
		t.Fatal(err)
	}
	// Monthly active: Jan 31, Feb 28, Mar 31 (3 x 100).
	// Yearly active: Jan 1 only (500).
	// Cancelled on Feb 28: Jan 31 only (200); the cancellation date is excluded.
	// Cancelled without cancellation timestamp and unknown/absent future charges are excluded.
	// Same-day second subscription adds 3 x 50.
	if got.TotalAmountMinor != 1150 || got.ChargesCount != 8 {
		t.Fatalf("total/count = %d/%d, want 1150/8; items=%+v", got.TotalAmountMinor, got.ChargesCount, got.Items)
	}
	var sameDayIDs []int64
	for _, item := range got.Items {
		if item.ChargeDate.Equal(mustDate(t, "2025-01-31")) {
			sameDayIDs = append(sameDayIDs, item.SubscriptionID)
		}
	}
	if len(sameDayIDs) != 3 || sameDayIDs[0] != 1 || sameDayIDs[1] != 3 || sameDayIDs[2] != 5 {
		t.Fatalf("same-day charges should be sorted by subscription ID: %v", sameDayIDs)
	}
	for i := 1; i < len(got.Items); i++ {
		previous, current := got.Items[i-1], got.Items[i]
		if previous.ChargeDate.After(current.ChargeDate) {
			t.Fatalf("charges are not chronological: %+v", got.Items)
		}
		if previous.ChargeDate.Equal(current.ChargeDate) && previous.SubscriptionID > current.SubscriptionID {
			t.Fatalf("same-day charges are not sorted by ID: %+v", got.Items)
		}
	}
}

func TestExpensesDetectsIntegerOverflow(t *testing.T) {
	subs := []domain.Subscription{
		{ID: 1, Name: "Max", AmountMinor: math.MaxInt64, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-01"), Status: domain.SubscriptionActive},
		{ID: 2, Name: "One", AmountMinor: 1, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-01"), Status: domain.SubscriptionActive},
	}
	svc := NewAnalyticsService(stubSubscriptionRepository{
		listFn: func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			return subs, nil
		},
	}, "RUB")
	_, err := svc.Expenses(context.Background(), 1, mustDate(t, "2025-01-01"), mustDate(t, "2025-01-01"))
	if !errors.Is(err, domain.ErrOverflow) {
		t.Fatalf("error = %v, want overflow", err)
	}
}

func TestExpensesDefensiveIterationBound(t *testing.T) {
	// An invalid period never advances its date. This deliberately malformed
	// repository result verifies the defensive loop bound without allocating charges.
	cancelledAt := mustDate(t, "2025-01-01")
	sub := domain.Subscription{
		ID: 1, Name: "Malformed", AmountMinor: 100, BillingPeriod: "unsupported",
		FirstPaymentDate: mustDate(t, "2025-01-01"), Status: domain.SubscriptionCancelled,
		CancelledAt: &cancelledAt,
	}
	svc := NewAnalyticsService(stubSubscriptionRepository{
		listFn: func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			return []domain.Subscription{sub}, nil
		},
	}, "RUB")
	_, err := svc.Expenses(context.Background(), 1, mustDate(t, "2025-01-01"), mustDate(t, "2025-01-01"))
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("error = %v, want oversized-period validation error", err)
	}
}

func TestFirstOccurrenceIndexMonthlyYearlyAndUnsupportedPeriod(t *testing.T) {
	first := mustDate(t, "2024-01-31")
	cases := []struct {
		name   string
		from   time.Time
		period domain.BillingPeriod
		want   int
	}{
		{"before first", mustDate(t, "2024-01-01"), domain.BillingMonthly, 0},
		{"same first", first, domain.BillingMonthly, 0},
		{"monthly candidate still ahead", mustDate(t, "2024-02-27"), domain.BillingMonthly, 1},
		{"monthly candidate passed", mustDate(t, "2024-03-01"), domain.BillingMonthly, 2},
		{"yearly candidate still ahead", mustDate(t, "2025-01-30"), domain.BillingYearly, 1},
		{"yearly candidate passed", mustDate(t, "2025-02-01"), domain.BillingYearly, 2},
		{"unsupported period", mustDate(t, "2025-01-01"), "weekly", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := firstOccurrenceIndex(first, tc.from, tc.period); got != tc.want {
				t.Fatalf("index = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestOccurrenceUnsupportedPeriodKeepsOriginalDate(t *testing.T) {
	first := mustDate(t, "2024-01-31")
	got := occurrence(first, 10, "weekly")
	if !got.Equal(first) {
		t.Fatalf("unsupported billing period should leave date unchanged, got %s", got)
	}
}

func TestNextChargeDateYearlyAndUnsupportedPeriod(t *testing.T) {
	first := mustDate(t, "2024-02-29")
	got := NextChargeDate(first, mustDate(t, "2025-03-01"), domain.BillingYearly)
	if got.Format("2006-01-02") != "2026-02-28" {
		t.Fatalf("yearly next charge = %s, want 2026-02-28", got.Format("2006-01-02"))
	}
	got = NextChargeDate(first, mustDate(t, "2025-03-01"), "unsupported")
	if !got.Equal(first) {
		t.Fatalf("unsupported period should fall back to first date, got %s", got.Format("2006-01-02"))
	}
}
