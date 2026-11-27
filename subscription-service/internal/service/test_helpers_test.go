package service

import (
	"context"
	"errors"
	"time"

	"subscription-service/internal/domain"
)

// stubSubscriptionRepository lets service tests exercise repository success and
// failure paths without coupling business-logic tests to SQLite.
type stubSubscriptionRepository struct {
	createFn func(context.Context, domain.Subscription) (domain.Subscription, error)
	getFn    func(context.Context, int64, int64) (domain.Subscription, error)
	listFn   func(context.Context, int64, *domain.SubscriptionStatus) ([]domain.Subscription, error)
	updateFn func(context.Context, domain.Subscription) (domain.Subscription, error)
	cancelFn func(context.Context, int64, int64, time.Time) error
	deleteFn func(context.Context, int64, int64) error
}

func (s stubSubscriptionRepository) Create(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	if s.createFn != nil {
		return s.createFn(ctx, sub)
	}
	return domain.Subscription{}, errors.New("unexpected Create call")
}

func (s stubSubscriptionRepository) GetByID(ctx context.Context, userID, id int64) (domain.Subscription, error) {
	if s.getFn != nil {
		return s.getFn(ctx, userID, id)
	}
	return domain.Subscription{}, errors.New("unexpected GetByID call")
}

func (s stubSubscriptionRepository) List(ctx context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error) {
	if s.listFn != nil {
		return s.listFn(ctx, userID, status)
	}
	return nil, errors.New("unexpected List call")
}

func (s stubSubscriptionRepository) Update(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	if s.updateFn != nil {
		return s.updateFn(ctx, sub)
	}
	return domain.Subscription{}, errors.New("unexpected Update call")
}

func (s stubSubscriptionRepository) Cancel(ctx context.Context, userID, id int64, at time.Time) error {
	if s.cancelFn != nil {
		return s.cancelFn(ctx, userID, id, at)
	}
	return errors.New("unexpected Cancel call")
}

func (s stubSubscriptionRepository) Delete(ctx context.Context, userID, id int64) error {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, userID, id)
	}
	return errors.New("unexpected Delete call")
}

type stubUserRepository struct {
	createFn func(context.Context, string, string) (domain.User, error)
	byEmail  func(context.Context, string) (domain.User, error)
	byID     func(context.Context, int64) (domain.User, error)
}

func (s stubUserRepository) Create(ctx context.Context, email, hash string) (domain.User, error) {
	if s.createFn != nil {
		return s.createFn(ctx, email, hash)
	}
	return domain.User{}, errors.New("unexpected Create call")
}

func (s stubUserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	if s.byEmail != nil {
		return s.byEmail(ctx, email)
	}
	return domain.User{}, errors.New("unexpected GetByEmail call")
}

func (s stubUserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	if s.byID != nil {
		return s.byID(ctx, id)
	}
	return domain.User{}, errors.New("unexpected GetByID call")
}
