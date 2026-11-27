package service

import (
	"context"
	"testing"
	"time"

	"subscription-service/internal/domain"
)

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestMonthlyDatesRemainAnchoredToOriginalDay(t *testing.T) {
	first := mustDate(t, "2025-01-31")
	cases := []struct {
		index    int
		expected string
	}{
		{0, "2025-01-31"},
		{1, "2025-02-28"},
		{2, "2025-03-31"},
		{3, "2025-04-30"},
		{13, "2026-02-28"},
	}
	for _, tc := range cases {
		got := occurrence(first, tc.index, domain.BillingMonthly).Format("2006-01-02")
		if got != tc.expected {
			t.Errorf("occurrence(%d) = %s, want %s", tc.index, got, tc.expected)
		}
	}
}

func TestYearlyLeapDay(t *testing.T) {
	first := mustDate(t, "2024-02-29")
	got := occurrence(first, 1, domain.BillingYearly).Format("2006-01-02")
	if got != "2025-02-28" {
		t.Fatalf("got %s", got)
	}
	got = occurrence(first, 4, domain.BillingYearly).Format("2006-01-02")
	if got != "2028-02-29" {
		t.Fatalf("got %s", got)
	}
}

func TestNextChargeDate(t *testing.T) {
	first := mustDate(t, "2025-01-31")
	got := NextChargeDate(first, mustDate(t, "2025-02-28"), domain.BillingMonthly)
	if got.Format("2006-01-02") != "2025-02-28" {
		t.Fatalf("got %s", got)
	}
	got = NextChargeDate(first, mustDate(t, "2025-03-01"), domain.BillingMonthly)
	if got.Format("2006-01-02") != "2025-03-31" {
		t.Fatalf("got %s", got)
	}
}

type fakeSubscriptionRepo struct{ subscriptions []domain.Subscription }

func (f fakeSubscriptionRepo) Create(context.Context, domain.Subscription) (domain.Subscription, error) {
	panic("unused")
}
func (f fakeSubscriptionRepo) GetByID(context.Context, int64, int64) (domain.Subscription, error) {
	panic("unused")
}
func (f fakeSubscriptionRepo) List(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
	return f.subscriptions, nil
}
func (f fakeSubscriptionRepo) Update(context.Context, domain.Subscription) (domain.Subscription, error) {
	panic("unused")
}
func (f fakeSubscriptionRepo) Cancel(context.Context, int64, int64, time.Time) error { panic("unused") }
func (f fakeSubscriptionRepo) Delete(context.Context, int64, int64) error            { panic("unused") }

func TestExpensesIncludeBoundsAndExcludeCancellationDate(t *testing.T) {
	cancelled := mustDate(t, "2025-03-31")
	repo := fakeSubscriptionRepo{subscriptions: []domain.Subscription{
		{ID: 1, Name: "Monthly", AmountMinor: 100, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-31"), Status: domain.SubscriptionActive},
		{ID: 2, Name: "Cancelled", AmountMinor: 50, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-15"), Status: domain.SubscriptionCancelled, CancelledAt: &cancelled},
	}}
	service := NewAnalyticsService(repo, "RUB")
	report, err := service.Expenses(context.Background(), 7, mustDate(t, "2025-02-01"), mustDate(t, "2025-03-31"))
	if err != nil {
		t.Fatal(err)
	}
	// Monthly subscription: Feb 28 + Mar 31. Cancelled subscription: Feb 15 + Mar 15; Mar 31 itself is excluded.
	if report.TotalAmountMinor != 300 {
		t.Fatalf("total = %d, want 300", report.TotalAmountMinor)
	}
	if report.ChargesCount != 4 {
		t.Fatalf("count = %d, want 4", report.ChargesCount)
	}
}
