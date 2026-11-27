package service

import (
	"context"
	"strings"
	"time"

	"subscription-service/internal/domain"
	"subscription-service/internal/repository"
)

type SubscriptionService struct {
	subscriptions repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{subscriptions: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, userID int64, name string, amount int64, period domain.BillingPeriod, firstDate time.Time, source string) (domain.Subscription, error) {
	sub := domain.Subscription{
		UserID: userID, Name: strings.TrimSpace(name), AmountMinor: amount,
		BillingPeriod: period, FirstPaymentDate: dateOnly(firstDate), PaymentSource: strings.TrimSpace(source),
		Status: domain.SubscriptionActive,
	}
	if err := validateSubscription(sub); err != nil {
		return domain.Subscription{}, err
	}
	created, err := s.subscriptions.Create(ctx, sub)
	if err != nil {
		return domain.Subscription{}, err
	}
	return s.withNextPaymentDate(created, dateOnly(time.Now().UTC())), nil
}

func (s *SubscriptionService) Get(ctx context.Context, userID, id int64) (domain.Subscription, error) {
	sub, err := s.subscriptions.GetByID(ctx, userID, id)
	if err != nil {
		return domain.Subscription{}, err
	}
	return s.withNextPaymentDate(sub, dateOnly(time.Now().UTC())), nil
}

func (s *SubscriptionService) List(ctx context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error) {
	items, err := s.subscriptions.List(ctx, userID, status)
	if err != nil {
		return nil, err
	}
	today := dateOnly(time.Now().UTC())
	for i := range items {
		items[i] = s.withNextPaymentDate(items[i], today)
	}
	return items, nil
}

func (s *SubscriptionService) Update(ctx context.Context, userID, id int64, patch domain.SubscriptionPatch) (domain.Subscription, error) {
	if patch.Name == nil && patch.AmountMinor == nil && patch.BillingPeriod == nil && patch.FirstPaymentDate == nil && patch.PaymentSource == nil {
		return domain.Subscription{}, domain.Invalid("at least one field must be provided")
	}
	sub, err := s.subscriptions.GetByID(ctx, userID, id)
	if err != nil {
		return domain.Subscription{}, err
	}
	if sub.Status == domain.SubscriptionCancelled {
		return domain.Subscription{}, domain.Invalid("cancelled subscription cannot be edited")
	}
	if patch.Name != nil {
		sub.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.AmountMinor != nil {
		sub.AmountMinor = *patch.AmountMinor
	}
	if patch.BillingPeriod != nil {
		sub.BillingPeriod = *patch.BillingPeriod
	}
	if patch.FirstPaymentDate != nil {
		sub.FirstPaymentDate = dateOnly(*patch.FirstPaymentDate)
	}
	if patch.PaymentSource != nil {
		sub.PaymentSource = strings.TrimSpace(*patch.PaymentSource)
	}
	if err := validateSubscription(sub); err != nil {
		return domain.Subscription{}, err
	}
	updated, err := s.subscriptions.Update(ctx, sub)
	if err != nil {
		return domain.Subscription{}, err
	}
	return s.withNextPaymentDate(updated, dateOnly(time.Now().UTC())), nil
}

func (s *SubscriptionService) Cancel(ctx context.Context, userID, id int64, cancelledAt time.Time) error {
	sub, err := s.subscriptions.GetByID(ctx, userID, id)
	if err != nil {
		return err
	}
	if sub.Status == domain.SubscriptionCancelled {
		return domain.ErrConflict
	}
	return s.subscriptions.Cancel(ctx, userID, id, dateOnly(cancelledAt))
}

func (s *SubscriptionService) Delete(ctx context.Context, userID, id int64) error {
	return s.subscriptions.Delete(ctx, userID, id)
}

func (s *SubscriptionService) withNextPaymentDate(sub domain.Subscription, today time.Time) domain.Subscription {
	sub.NextPaymentDate = nil
	if sub.Status == domain.SubscriptionActive {
		next := NextChargeDate(sub.FirstPaymentDate, today, sub.BillingPeriod)
		sub.NextPaymentDate = &next
	}
	return sub
}

func validateSubscription(sub domain.Subscription) error {
	if sub.Name == "" || len(sub.Name) > 120 {
		return domain.Invalid("name is required and must be at most 120 characters")
	}
	if sub.AmountMinor <= 0 {
		return domain.Invalid("amount_minor must be greater than zero")
	}
	if sub.BillingPeriod != domain.BillingMonthly && sub.BillingPeriod != domain.BillingYearly {
		return domain.Invalid("billing_period must be monthly or yearly")
	}
	if len(sub.PaymentSource) > 120 {
		return domain.Invalid("payment_source must be at most 120 characters")
	}
	if sub.FirstPaymentDate.IsZero() {
		return domain.Invalid("first_payment_date is required")
	}
	return nil
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
