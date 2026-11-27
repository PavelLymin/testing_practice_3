package service

import (
	"context"
	"math"
	"sort"
	"time"

	"subscription-service/internal/domain"
	"subscription-service/internal/repository"
)

type AnalyticsService struct {
	subscriptions repository.SubscriptionRepository
	currency      string
}

func NewAnalyticsService(repo repository.SubscriptionRepository, currency string) *AnalyticsService {
	return &AnalyticsService{subscriptions: repo, currency: currency}
}

func (s *AnalyticsService) Expenses(ctx context.Context, userID int64, from, to time.Time) (domain.ExpenseReport, error) {
	from, to = dateOnly(from), dateOnly(to)
	if to.Before(from) {
		return domain.ExpenseReport{}, domain.Invalid("to must not be earlier than from")
	}
	subs, err := s.subscriptions.List(ctx, userID, nil)
	if err != nil {
		return domain.ExpenseReport{}, err
	}
	items := make([]domain.PlannedCharge, 0)
	var total int64
	for _, sub := range subs {
		first := dateOnly(sub.FirstPaymentDate)
		index := firstOccurrenceIndex(first, from, sub.BillingPeriod)
		for {
			chargeDate := occurrence(first, index, sub.BillingPeriod)
			if chargeDate.After(to) {
				break
			}
			shouldCount := sub.Status != domain.SubscriptionCancelled
			if sub.Status == domain.SubscriptionCancelled && sub.CancelledAt != nil {
				shouldCount = chargeDate.Before(dateOnly(*sub.CancelledAt))
			}
			if shouldCount {
				if total > math.MaxInt64-sub.AmountMinor {
					return domain.ExpenseReport{}, domain.ErrOverflow
				}
				total += sub.AmountMinor
				items = append(items, domain.PlannedCharge{
					SubscriptionID: sub.ID, SubscriptionName: sub.Name,
					ChargeDate: chargeDate, AmountMinor: sub.AmountMinor,
				})
			}
			index++
			// Defensive bound protects against accidental non-advancing date logic.
			if index > 1_000_000 {
				return domain.ExpenseReport{}, domain.Invalid("requested period is too large")
			}
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].ChargeDate.Equal(items[j].ChargeDate) {
			return items[i].SubscriptionID < items[j].SubscriptionID
		}
		return items[i].ChargeDate.Before(items[j].ChargeDate)
	})
	return domain.ExpenseReport{
		From: from, To: to, Currency: s.currency,
		TotalAmountMinor: total, ChargesCount: len(items), Items: items,
	}, nil
}

// NextChargeDate returns the first occurrence on or after from.
func NextChargeDate(first, from time.Time, period domain.BillingPeriod) time.Time {
	first, from = dateOnly(first), dateOnly(from)
	index := firstOccurrenceIndex(first, from, period)
	return occurrence(first, index, period)
}

func firstOccurrenceIndex(first, from time.Time, period domain.BillingPeriod) int {
	if !from.After(first) {
		return 0
	}
	var index int
	switch period {
	case domain.BillingMonthly:
		index = (from.Year()-first.Year())*12 + int(from.Month()-first.Month())
	case domain.BillingYearly:
		index = from.Year() - first.Year()
	default:
		return 0
	}
	if occurrence(first, index, period).Before(from) {
		index++
	}
	return index
}

func occurrence(first time.Time, index int, period domain.BillingPeriod) time.Time {
	first = dateOnly(first)
	year, month, day := first.Date()
	if period == domain.BillingMonthly {
		monthIndex := year*12 + int(month) - 1 + index
		year = monthIndex / 12
		month = time.Month(monthIndex%12 + 1)
	} else if period == domain.BillingYearly {
		year += index
	}
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
