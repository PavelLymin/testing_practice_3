package repository

import (
	"context"
	"subscription-service/internal/domain"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByID(ctx context.Context, id int64) (domain.User, error)
}

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
	GetByID(ctx context.Context, userID, subscriptionID int64) (domain.Subscription, error)
	List(ctx context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error)
	Update(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
	Cancel(ctx context.Context, userID, subscriptionID int64, cancelledAt time.Time) error
	Delete(ctx context.Context, userID, subscriptionID int64) error
}
