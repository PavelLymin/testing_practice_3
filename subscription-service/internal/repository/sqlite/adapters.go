package sqlite

import (
	"context"
	"time"

	"subscription-service/internal/domain"
)

type Users struct{ store *Store }
type Subscriptions struct{ store *Store }

func NewUsers(store *Store) *Users                 { return &Users{store: store} }
func NewSubscriptions(store *Store) *Subscriptions { return &Subscriptions{store: store} }

func (r *Users) Create(ctx context.Context, email, passwordHash string) (domain.User, error) {
	return r.store.CreateUser(ctx, email, passwordHash)
}
func (r *Users) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.store.GetUserByEmail(ctx, email)
}
func (r *Users) GetByID(ctx context.Context, id int64) (domain.User, error) {
	return r.store.GetUserByID(ctx, id)
}
func (r *Subscriptions) Create(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	return r.store.CreateSubscription(ctx, sub)
}
func (r *Subscriptions) GetByID(ctx context.Context, userID, subscriptionID int64) (domain.Subscription, error) {
	return r.store.GetSubscription(ctx, userID, subscriptionID)
}
func (r *Subscriptions) List(ctx context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error) {
	return r.store.ListSubscriptions(ctx, userID, status)
}
func (r *Subscriptions) Update(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	return r.store.UpdateSubscription(ctx, sub)
}
func (r *Subscriptions) Cancel(ctx context.Context, userID, subscriptionID int64, cancelledAt time.Time) error {
	return r.store.CancelSubscription(ctx, userID, subscriptionID, cancelledAt)
}
func (r *Subscriptions) Delete(ctx context.Context, userID, subscriptionID int64) error {
	return r.store.DeleteSubscription(ctx, userID, subscriptionID)
}
