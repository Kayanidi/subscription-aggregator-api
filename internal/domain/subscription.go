package domain

import (
	"time"
)

// Subscription — модель подписки
type Subscription struct {
	ID          string  `json:"id" db:"id"`
	ServiceName string  `json:"service_name" db:"service_name" validate:"required"`
	Price       int     `json:"price" db:"price" validate:"required,gte=0"`
	UserID      string  `json:"user_id" db:"user_id" validate:"required,uuid"`
	StartDate   string  `json:"start_date" db:"start_date" validate:"required,datetime=01-2006"`
	EndDate     *string `json:"end_date,omitempty" db:"end_date" validate:"omitempty,datetime=01-2006"`
}

// SubscriptionFilter — фильтр для получения списка подписок
type SubscriptionFilter struct {
	UserID      string `form:"user_id" validate:"omitempty,uuid"`
	ServiceName string `form:"service_name" validate:"omitempty"`
}

// CostFilter — фильтр для подсчёта стоимости
type CostFilter struct {
	UserID      string `form:"user_id" validate:"required,uuid"`
	ServiceName string `form:"service_name" validate:"required"`
	StartDate   string `form:"start_date" validate:"required,datetime=01-2006"`
	EndDate     string `form:"end_date" validate:"required,datetime=01-2006"`
}

// ParseMonthDate — парсит строку MM-YYYY в time.Time
func ParseMonthDate(s string) (time.Time, error) {
	return time.Parse("01-2006", s)
}

// FormatMonthDate — форматирует time.Time в MM-YYYY
func FormatMonthDate(t time.Time) string {
	return t.Format("01-2006")
}
