package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"subscription-service/internal/domain"
)

func TestSubscriptionCreateTrimsFieldsAndSetsNextPayment(t *testing.T) {
	var captured domain.Subscription
	repo := stubSubscriptionRepository{
		createFn: func(_ context.Context, sub domain.Subscription) (domain.Subscription, error) {
			captured = sub
			sub.ID = 42
			return sub, nil
		},
	}
	svc := NewSubscriptionService(repo)
	first := mustDate(t, "2020-01-31").Add(17 * time.Hour)
	got, err := svc.Create(context.Background(), 7, "  Netflix  ", 149900, domain.BillingMonthly, first, "  Main card  ")
	if err != nil {
		t.Fatal(err)
	}
	if captured.UserID != 7 || captured.Name != "Netflix" || captured.PaymentSource != "Main card" {
		t.Fatalf("repository received unexpected subscription: %+v", captured)
	}
	if captured.Status != domain.SubscriptionActive || captured.FirstPaymentDate.Format("2006-01-02") != "2020-01-31" {
		t.Fatalf("subscription defaults/date not applied: %+v", captured)
	}
	wantNext := NextChargeDate(mustDate(t, "2020-01-31"), dateOnly(time.Now().UTC()), domain.BillingMonthly)
	if got.ID != 42 || got.NextPaymentDate == nil || !got.NextPaymentDate.Equal(wantNext) {
		t.Fatalf("unexpected created subscription: %+v; want next %s", got, wantNext.Format("2006-01-02"))
	}
}

func TestSubscriptionCreatePropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	svc := NewSubscriptionService(stubSubscriptionRepository{
		createFn: func(context.Context, domain.Subscription) (domain.Subscription, error) {
			return domain.Subscription{}, wantErr
		},
	})
	_, err := svc.Create(context.Background(), 1, "Netflix", 100, domain.BillingMonthly, mustDate(t, "2025-01-01"), "")
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestSubscriptionCreateRejectsInvalidDataBeforeRepository(t *testing.T) {
	called := false
	svc := NewSubscriptionService(stubSubscriptionRepository{
		createFn: func(context.Context, domain.Subscription) (domain.Subscription, error) {
			called = true
			return domain.Subscription{}, nil
		},
	})
	cases := []struct {
		name   string
		amount int64
		period domain.BillingPeriod
		first  time.Time
		source string
	}{
		{name: "   ", amount: 1, period: domain.BillingMonthly, first: mustDate(t, "2025-01-01")},
		{name: strings.Repeat("n", 121), amount: 1, period: domain.BillingMonthly, first: mustDate(t, "2025-01-01")},
		{name: "Netflix", amount: 0, period: domain.BillingMonthly, first: mustDate(t, "2025-01-01")},
		{name: "Netflix", amount: -1, period: domain.BillingMonthly, first: mustDate(t, "2025-01-01")},
		{name: "Netflix", amount: 1, period: "weekly", first: mustDate(t, "2025-01-01")},
		{name: "Netflix", amount: 1, period: domain.BillingMonthly, first: mustDate(t, "2025-01-01"), source: strings.Repeat("s", 121)},
		{name: "Netflix", amount: 1, period: domain.BillingMonthly},
	}
	for i, tc := range cases {
		_, err := svc.Create(context.Background(), 1, tc.name, tc.amount, tc.period, tc.first, tc.source)
		if !errors.Is(err, domain.ErrValidation) {
			t.Errorf("case %d: error = %v, want validation error", i, err)
		}
	}
	if called {
		t.Fatal("repository must not be called for invalid subscription")
	}
}

func TestSubscriptionGetSuccessAndRepositoryError(t *testing.T) {
	expected := domain.Subscription{ID: 5, UserID: 9, Name: "Netflix", AmountMinor: 100, BillingPeriod: domain.BillingYearly, FirstPaymentDate: mustDate(t, "2020-05-01"), Status: domain.SubscriptionActive}
	svc := NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(_ context.Context, userID, id int64) (domain.Subscription, error) {
			if userID != 9 || id != 5 {
				t.Fatalf("unexpected repository identifiers: user=%d id=%d", userID, id)
			}
			return expected, nil
		},
	})
	got, err := svc.Get(context.Background(), 9, 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.NextPaymentDate == nil {
		t.Fatal("active subscription should have next payment date")
	}

	wantErr := domain.ErrNotFound
	svc = NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{}, wantErr
		},
	})
	if _, err := svc.Get(context.Background(), 9, 5); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestSubscriptionListDecoratesActiveAndCancelled(t *testing.T) {
	cancelledAt := mustDate(t, "2025-02-01")
	items := []domain.Subscription{
		{ID: 1, FirstPaymentDate: mustDate(t, "2020-01-01"), BillingPeriod: domain.BillingMonthly, Status: domain.SubscriptionActive},
		{ID: 2, FirstPaymentDate: mustDate(t, "2020-01-01"), BillingPeriod: domain.BillingMonthly, Status: domain.SubscriptionCancelled, CancelledAt: &cancelledAt},
	}
	var receivedStatus *domain.SubscriptionStatus
	svc := NewSubscriptionService(stubSubscriptionRepository{
		listFn: func(_ context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			if userID != 3 {
				t.Fatalf("userID = %d, want 3", userID)
			}
			receivedStatus = status
			return items, nil
		},
	})
	filter := domain.SubscriptionActive
	got, err := svc.List(context.Background(), 3, &filter)
	if err != nil {
		t.Fatal(err)
	}
	if receivedStatus == nil || *receivedStatus != filter {
		t.Fatalf("status filter was not passed through: %v", receivedStatus)
	}
	if got[0].NextPaymentDate == nil || got[1].NextPaymentDate != nil {
		t.Fatalf("unexpected next payment values: %+v", got)
	}
}

func TestSubscriptionListPropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("read failed")
	svc := NewSubscriptionService(stubSubscriptionRepository{
		listFn: func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error) {
			return nil, wantErr
		},
	})
	if _, err := svc.List(context.Background(), 1, nil); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestSubscriptionUpdateRejectsEmptyPatchBeforeRepository(t *testing.T) {
	svc := NewSubscriptionService(stubSubscriptionRepository{})
	_, err := svc.Update(context.Background(), 1, 2, domain.SubscriptionPatch{})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("error = %v, want validation error", err)
	}
}

func TestSubscriptionUpdateRejectsRepositoryErrorAndCancelledSubscription(t *testing.T) {
	patchName := "New name"
	wantErr := domain.ErrNotFound
	svc := NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{}, wantErr
		},
	})
	if _, err := svc.Update(context.Background(), 1, 2, domain.SubscriptionPatch{Name: &patchName}); !errors.Is(err, wantErr) {
		t.Fatalf("get error = %v, want %v", err, wantErr)
	}

	svc = NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{Status: domain.SubscriptionCancelled}, nil
		},
	})
	if _, err := svc.Update(context.Background(), 1, 2, domain.SubscriptionPatch{Name: &patchName}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("cancelled update error = %v, want validation error", err)
	}
}

func TestSubscriptionUpdateAppliesEveryPatchField(t *testing.T) {
	name := "  Netflix Premium  "
	amount := int64(199900)
	period := domain.BillingYearly
	first := mustDate(t, "2024-02-29").Add(9 * time.Hour)
	source := "  New card  "
	var updated domain.Subscription
	svc := NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{ID: 8, UserID: 4, Name: "Netflix", AmountMinor: 100, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2020-01-01"), Status: domain.SubscriptionActive}, nil
		},
		updateFn: func(_ context.Context, sub domain.Subscription) (domain.Subscription, error) {
			updated = sub
			return sub, nil
		},
	})
	got, err := svc.Update(context.Background(), 4, 8, domain.SubscriptionPatch{
		Name: &name, AmountMinor: &amount, BillingPeriod: &period, FirstPaymentDate: &first, PaymentSource: &source,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Netflix Premium" || updated.AmountMinor != amount || updated.BillingPeriod != period || updated.PaymentSource != "New card" {
		t.Fatalf("patch not applied: %+v", updated)
	}
	if updated.FirstPaymentDate.Format("2006-01-02") != "2024-02-29" {
		t.Fatalf("date was not normalized: %s", updated.FirstPaymentDate)
	}
	if got.NextPaymentDate == nil {
		t.Fatal("active updated subscription should have a next payment date")
	}
}

func TestSubscriptionUpdateValidationAndRepositoryErrors(t *testing.T) {
	badAmount := int64(0)
	svc := NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{ID: 1, Name: "Netflix", AmountMinor: 100, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-01"), Status: domain.SubscriptionActive}, nil
		},
	})
	if _, err := svc.Update(context.Background(), 1, 1, domain.SubscriptionPatch{AmountMinor: &badAmount}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("validation error = %v", err)
	}

	wantErr := errors.New("write failed")
	svc = NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{ID: 1, Name: "Netflix", AmountMinor: 100, BillingPeriod: domain.BillingMonthly, FirstPaymentDate: mustDate(t, "2025-01-01"), Status: domain.SubscriptionActive}, nil
		},
		updateFn: func(context.Context, domain.Subscription) (domain.Subscription, error) {
			return domain.Subscription{}, wantErr
		},
	})
	name := "Updated"
	if _, err := svc.Update(context.Background(), 1, 1, domain.SubscriptionPatch{Name: &name}); !errors.Is(err, wantErr) {
		t.Fatalf("update error = %v, want %v", err, wantErr)
	}
}

func TestSubscriptionCancelAllPaths(t *testing.T) {
	getErr := errors.New("lookup failed")
	svc := NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) { return domain.Subscription{}, getErr },
	})
	if err := svc.Cancel(context.Background(), 1, 2, mustDate(t, "2025-01-01")); !errors.Is(err, getErr) {
		t.Fatalf("get error = %v", err)
	}

	svc = NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{Status: domain.SubscriptionCancelled}, nil
		},
	})
	if err := svc.Cancel(context.Background(), 1, 2, mustDate(t, "2025-01-01")); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("already cancelled error = %v, want conflict", err)
	}

	var received time.Time
	cancelErr := errors.New("cancel failed")
	svc = NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{Status: domain.SubscriptionActive}, nil
		},
		cancelFn: func(_ context.Context, userID, id int64, at time.Time) error {
			if userID != 1 || id != 2 {
				t.Fatalf("unexpected identifiers: %d/%d", userID, id)
			}
			received = at
			return cancelErr
		},
	})
	inputDate := mustDate(t, "2025-01-15").Add(15 * time.Hour)
	if err := svc.Cancel(context.Background(), 1, 2, inputDate); !errors.Is(err, cancelErr) {
		t.Fatalf("cancel error = %v, want %v", err, cancelErr)
	}
	if received.Format("2006-01-02") != "2025-01-15" || received.Hour() != 0 || received.Location() != time.UTC {
		t.Fatalf("cancel date was not normalized: %v", received)
	}
}

func TestSubscriptionDeletePassesThroughResult(t *testing.T) {
	wantErr := domain.ErrNotFound
	var gotUser, gotID int64
	svc := NewSubscriptionService(stubSubscriptionRepository{
		deleteFn: func(_ context.Context, userID, id int64) error {
			gotUser, gotID = userID, id
			return wantErr
		},
	})
	if err := svc.Delete(context.Background(), 10, 11); !errors.Is(err, wantErr) {
		t.Fatalf("delete error = %v, want %v", err, wantErr)
	}
	if gotUser != 10 || gotID != 11 {
		t.Fatalf("delete identifiers = %d/%d", gotUser, gotID)
	}
}

func TestValidateSubscriptionAllRules(t *testing.T) {
	valid := domain.Subscription{
		Name: "Netflix", AmountMinor: 100, BillingPeriod: domain.BillingMonthly,
		FirstPaymentDate: mustDate(t, "2025-01-01"),
	}
	cases := []struct {
		name string
		edit func(*domain.Subscription)
	}{
		{"empty name", func(s *domain.Subscription) { s.Name = "" }},
		{"name too long", func(s *domain.Subscription) { s.Name = strings.Repeat("x", 121) }},
		{"zero amount", func(s *domain.Subscription) { s.AmountMinor = 0 }},
		{"negative amount", func(s *domain.Subscription) { s.AmountMinor = -1 }},
		{"unknown period", func(s *domain.Subscription) { s.BillingPeriod = "weekly" }},
		{"source too long", func(s *domain.Subscription) { s.PaymentSource = strings.Repeat("x", 121) }},
		{"zero date", func(s *domain.Subscription) { s.FirstPaymentDate = time.Time{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sub := valid
			tc.edit(&sub)
			if err := validateSubscription(sub); !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("error = %v, want validation error", err)
			}
		})
	}
	if err := validateSubscription(valid); err != nil {
		t.Fatalf("valid subscription rejected: %v", err)
	}
}

func TestWithNextPaymentDateClearsCancelledSubscriptions(t *testing.T) {
	svc := NewSubscriptionService(stubSubscriptionRepository{})
	cancelled := domain.Subscription{
		Status:          domain.SubscriptionCancelled,
		NextPaymentDate: func() *time.Time { d := mustDate(t, "2025-01-01"); return &d }(),
	}
	got := svc.withNextPaymentDate(cancelled, mustDate(t, "2025-01-01"))
	if got.NextPaymentDate != nil {
		t.Fatalf("cancelled subscription should not have next payment date: %+v", got)
	}
}

func TestSubscriptionCancelAndDeleteSuccess(t *testing.T) {
	cancelCalled := false
	deleteCalled := false
	svc := NewSubscriptionService(stubSubscriptionRepository{
		getFn: func(context.Context, int64, int64) (domain.Subscription, error) {
			return domain.Subscription{Status: domain.SubscriptionActive}, nil
		},
		cancelFn: func(context.Context, int64, int64, time.Time) error {
			cancelCalled = true
			return nil
		},
		deleteFn: func(context.Context, int64, int64) error {
			deleteCalled = true
			return nil
		},
	})
	if err := svc.Cancel(context.Background(), 1, 2, mustDate(t, "2025-01-01")); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if err := svc.Delete(context.Background(), 1, 2); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if !cancelCalled || !deleteCalled {
		t.Fatalf("expected both repository operations; cancel=%v delete=%v", cancelCalled, deleteCalled)
	}
}
