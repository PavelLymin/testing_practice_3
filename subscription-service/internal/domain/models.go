package domain

import "time"

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type BillingPeriod string

const (
	BillingMonthly BillingPeriod = "monthly"
	BillingYearly  BillingPeriod = "yearly"
)

type SubscriptionStatus string

const (
	SubscriptionActive    SubscriptionStatus = "active"
	SubscriptionCancelled SubscriptionStatus = "cancelled"
)

type Subscription struct {
	ID               int64              `json:"id"`
	UserID           int64              `json:"-"`
	Name             string             `json:"name"`
	AmountMinor      int64              `json:"amount_minor"`
	BillingPeriod    BillingPeriod      `json:"billing_period"`
	FirstPaymentDate time.Time          `json:"first_payment_date"`
	PaymentSource    string             `json:"payment_source,omitempty"`
	Status           SubscriptionStatus `json:"status"`
	CancelledAt      *time.Time         `json:"cancelled_at,omitempty"`
	NextPaymentDate  *time.Time         `json:"next_payment_date"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

type SubscriptionPatch struct {
	Name             *string
	AmountMinor      *int64
	BillingPeriod    *BillingPeriod
	FirstPaymentDate *time.Time
	PaymentSource    *string
}

type PlannedCharge struct {
	SubscriptionID   int64     `json:"subscription_id"`
	SubscriptionName string    `json:"subscription_name"`
	ChargeDate       time.Time `json:"charge_date"`
	AmountMinor      int64     `json:"amount_minor"`
}

type ExpenseReport struct {
	From             time.Time       `json:"-"`
	To               time.Time       `json:"-"`
	Currency         string          `json:"currency"`
	TotalAmountMinor int64           `json:"total_amount_minor"`
	ChargesCount     int             `json:"charges_count"`
	Items            []PlannedCharge `json:"items"`
}
