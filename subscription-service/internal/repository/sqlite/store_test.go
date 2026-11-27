package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"subscription-service/internal/domain"
)

func TestStorePersistsUsersAndSubscriptions(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "service.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	user, err := store.CreateUser(ctx, "person@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID <= 0 || user.Email != "person@example.com" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if _, err := store.CreateUser(ctx, "person@example.com", "another-hash"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate email error = %v, want conflict", err)
	}

	firstDate, _ := time.Parse("2006-01-02", "2025-01-31")
	sub, err := store.CreateSubscription(ctx, domain.Subscription{
		UserID: user.ID, Name: "Netflix", AmountMinor: 149900,
		BillingPeriod: domain.BillingMonthly, FirstPaymentDate: firstDate,
		PaymentSource: "Main card", Status: domain.SubscriptionActive,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sub.ID <= 0 || sub.FirstPaymentDate.Format("2006-01-02") != "2025-01-31" {
		t.Fatalf("unexpected subscription: %+v", sub)
	}

	loaded, err := store.GetSubscription(ctx, user.ID, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.PaymentSource != "Main card" || loaded.AmountMinor != 149900 {
		t.Fatalf("unexpected loaded subscription: %+v", loaded)
	}
	if _, err := store.GetSubscription(ctx, user.ID+1, sub.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user's lookup error = %v, want not found", err)
	}

	cancelDate, _ := time.Parse("2006-01-02", "2025-03-10")
	if err := store.CancelSubscription(ctx, user.ID, sub.ID, cancelDate); err != nil {
		t.Fatal(err)
	}
	loaded, err = store.GetSubscription(ctx, user.ID, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != domain.SubscriptionCancelled || loaded.CancelledAt == nil || loaded.CancelledAt.Format("2006-01-02") != "2025-03-10" {
		t.Fatalf("unexpected cancelled subscription: %+v", loaded)
	}
}
