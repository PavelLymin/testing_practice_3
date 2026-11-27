package httpapi

import (
	"time"

	"subscription-service/internal/domain"
)

type subscriptionResponse struct {
	ID               int64                     `json:"id"`
	Name             string                    `json:"name"`
	AmountMinor      int64                     `json:"amount_minor"`
	BillingPeriod    domain.BillingPeriod      `json:"billing_period"`
	FirstPaymentDate string                    `json:"first_payment_date"`
	PaymentSource    string                    `json:"payment_source,omitempty"`
	Status           domain.SubscriptionStatus `json:"status"`
	CancelledAt      *string                   `json:"cancelled_at,omitempty"`
	NextPaymentDate  *string                   `json:"next_payment_date"`
	CreatedAt        time.Time                 `json:"created_at"`
	UpdatedAt        time.Time                 `json:"updated_at"`
}

func toSubscriptionResponse(sub domain.Subscription) subscriptionResponse {
	response := subscriptionResponse{
		ID: sub.ID, Name: sub.Name, AmountMinor: sub.AmountMinor,
		BillingPeriod: sub.BillingPeriod, FirstPaymentDate: sub.FirstPaymentDate.Format("2006-01-02"),
		PaymentSource: sub.PaymentSource, Status: sub.Status,
		CreatedAt: sub.CreatedAt, UpdatedAt: sub.UpdatedAt,
	}
	if sub.CancelledAt != nil {
		value := sub.CancelledAt.Format("2006-01-02")
		response.CancelledAt = &value
	}
	if sub.NextPaymentDate != nil {
		value := sub.NextPaymentDate.Format("2006-01-02")
		response.NextPaymentDate = &value
	}
	return response
}

func toSubscriptionResponses(items []domain.Subscription) []subscriptionResponse {
	result := make([]subscriptionResponse, len(items))
	for i, item := range items {
		result[i] = toSubscriptionResponse(item)
	}
	return result
}

type plannedChargeResponse struct {
	SubscriptionID   int64  `json:"subscription_id"`
	SubscriptionName string `json:"subscription_name"`
	ChargeDate       string `json:"charge_date"`
	AmountMinor      int64  `json:"amount_minor"`
}

func toPlannedChargeResponses(items []domain.PlannedCharge) []plannedChargeResponse {
	result := make([]plannedChargeResponse, len(items))
	for i, item := range items {
		result[i] = plannedChargeResponse{
			SubscriptionID: item.SubscriptionID, SubscriptionName: item.SubscriptionName,
			ChargeDate: item.ChargeDate.Format("2006-01-02"), AmountMinor: item.AmountMinor,
		}
	}
	return result
}

type userResponse struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func toUserResponse(user domain.User) userResponse {
	return userResponse{ID: user.ID, Email: user.Email, CreatedAt: user.CreatedAt}
}

type loginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type expensePeriodResponse struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type expenseReportResponse struct {
	Period           expensePeriodResponse   `json:"period"`
	Currency         string                  `json:"currency"`
	TotalAmountMinor int64                   `json:"total_amount_minor"`
	ChargesCount     int                     `json:"charges_count"`
	Items            []plannedChargeResponse `json:"items"`
}

func toExpenseReportResponse(report domain.ExpenseReport) expenseReportResponse {
	return expenseReportResponse{
		Period: expensePeriodResponse{
			From: report.From.Format("2006-01-02"),
			To:   report.To.Format("2006-01-02"),
		},
		Currency:         report.Currency,
		TotalAmountMinor: report.TotalAmountMinor,
		ChargesCount:     report.ChargesCount,
		Items:            toPlannedChargeResponses(report.Items),
	}
}
