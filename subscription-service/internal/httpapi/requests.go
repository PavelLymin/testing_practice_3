package httpapi

// Request DTOs describe the JSON contract accepted by the HTTP API.
// They are deliberately separate from domain models so transport changes do
// not leak into the business layer.

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateSubscriptionRequest struct {
	Name             string `json:"name"`
	AmountMinor      int64  `json:"amount_minor"`
	BillingPeriod    string `json:"billing_period"`
	FirstPaymentDate string `json:"first_payment_date"`
	PaymentSource    string `json:"payment_source"`
}

type UpdateSubscriptionRequest struct {
	Name             *string `json:"name"`
	AmountMinor      *int64  `json:"amount_minor"`
	BillingPeriod    *string `json:"billing_period"`
	FirstPaymentDate *string `json:"first_payment_date"`
	PaymentSource    *string `json:"payment_source"`
}

type CancelSubscriptionRequest struct {
	CancelledAt *string `json:"cancelled_at"`
}
