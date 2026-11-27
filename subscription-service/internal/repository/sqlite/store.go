package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"subscription-service/internal/domain"
	"subscription-service/migrations"
)

type Store struct{ db *sql.DB }

func Open(ctx context.Context, databasePath string) (*Store, error) {
	if strings.TrimSpace(databasePath) == "" {
		databasePath = "subscriptions.db"
	}
	db, err := sql.Open("sqlite3-local", databasePath)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping SQLite: %w", err)
	}
	for _, statement := range strings.Split(migrations.SQL, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("apply database schema: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2)
		 RETURNING id, email, password_hash, created_at`, email, passwordHash,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return domain.User{}, mapDBError(err)
	}
	return user, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, created_at FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, created_at FROM users WHERE id = $1`, id,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

const subscriptionColumns = `id, user_id, name, amount_minor, billing_period, first_payment_date,
	payment_source, status, cancelled_at, created_at, updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func scanSubscription(row rowScanner) (domain.Subscription, error) {
	var sub domain.Subscription
	var paymentSource sql.NullString
	var cancelledAt sql.NullTime
	err := row.Scan(
		&sub.ID, &sub.UserID, &sub.Name, &sub.AmountMinor, &sub.BillingPeriod,
		&sub.FirstPaymentDate, &paymentSource, &sub.Status, &cancelledAt,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		return domain.Subscription{}, err
	}
	if paymentSource.Valid {
		sub.PaymentSource = paymentSource.String
	}
	if cancelledAt.Valid {
		d := dateOnly(cancelledAt.Time)
		sub.CancelledAt = &d
	}
	sub.FirstPaymentDate = dateOnly(sub.FirstPaymentDate)
	return sub, nil
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Store) CreateSubscription(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	query := `INSERT INTO subscriptions
		(user_id, name, amount_minor, billing_period, first_payment_date, payment_source, status)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), 'active')
		RETURNING ` + subscriptionColumns
	created, err := scanSubscription(s.db.QueryRowContext(ctx, query,
		sub.UserID, sub.Name, sub.AmountMinor, sub.BillingPeriod, sub.FirstPaymentDate, sub.PaymentSource,
	))
	if err != nil {
		return domain.Subscription{}, mapDBError(err)
	}
	return created, nil
}

func (s *Store) GetSubscription(ctx context.Context, userID, subscriptionID int64) (domain.Subscription, error) {
	query := `SELECT ` + subscriptionColumns + ` FROM subscriptions WHERE id = $1 AND user_id = $2`
	sub, err := scanSubscription(s.db.QueryRowContext(ctx, query, subscriptionID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Subscription{}, domain.ErrNotFound
	}
	return sub, err
}

func (s *Store) ListSubscriptions(ctx context.Context, userID int64, status *domain.SubscriptionStatus) ([]domain.Subscription, error) {
	query := `SELECT ` + subscriptionColumns + ` FROM subscriptions WHERE user_id = $1`
	args := []any{userID}
	if status != nil {
		query += ` AND status = $2`
		args = append(args, string(*status))
	}
	query += ` ORDER BY id`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Subscription, 0)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, sub)
	}
	return result, rows.Err()
}

func (s *Store) UpdateSubscription(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	query := `UPDATE subscriptions SET name = $1, amount_minor = $2, billing_period = $3,
		first_payment_date = $4, payment_source = NULLIF($5, ''), updated_at = CURRENT_TIMESTAMP
		WHERE id = $6 AND user_id = $7 RETURNING ` + subscriptionColumns
	updated, err := scanSubscription(s.db.QueryRowContext(ctx, query,
		sub.Name, sub.AmountMinor, sub.BillingPeriod, sub.FirstPaymentDate, sub.PaymentSource,
		sub.ID, sub.UserID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Subscription{}, domain.ErrNotFound
	}
	return updated, err
}

func (s *Store) CancelSubscription(ctx context.Context, userID, subscriptionID int64, cancelledAt time.Time) error {
	result, err := s.db.ExecContext(ctx,
		`UPDATE subscriptions SET status = 'cancelled', cancelled_at = $1, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $2 AND user_id = $3 AND status = 'active'`, cancelledAt, subscriptionID, userID,
	)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		_, getErr := s.GetSubscription(ctx, userID, subscriptionID)
		if errors.Is(getErr, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		if getErr != nil {
			return getErr
		}
		return domain.ErrConflict
	}
	return nil
}

func (s *Store) DeleteSubscription(ctx context.Context, userID, subscriptionID int64) error {
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM subscriptions WHERE id = $1 AND user_id = $2`, subscriptionID, userID,
	)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func mapDBError(err error) error {
	if strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return domain.ErrConflict
	}
	return err
}
