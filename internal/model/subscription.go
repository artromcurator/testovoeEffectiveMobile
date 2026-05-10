package model

import (
	"time"

	"github.com/google/uuid"
)

// Subscription represents an online subscription record.
type Subscription struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ServiceName string     `json:"service_name" db:"service_name"`
	Price       int        `json:"price" db:"price"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	StartDate   time.Time  `json:"start_date" db:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// CreateSubscriptionRequest is the payload for creating a subscription.
// @Description Тело запроса для создания подписки
type CreateSubscriptionRequest struct {
	// Name of the service providing the subscription (e.g. "Yandex Plus")
	ServiceName string `json:"service_name" binding:"required" example:"Yandex Plus"`
	// Monthly cost in rubles (whole number, no kopecks)
	Price int `json:"price" binding:"required,min=1" example:"400"`
	// UUID of the user owning the subscription
	UserID string `json:"user_id" binding:"required,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	// Start date in MM-YYYY format
	StartDate string `json:"start_date" binding:"required" example:"07-2025"`
	// End date in MM-YYYY format (optional)
	EndDate *string `json:"end_date,omitempty" example:"12-2025"`
}

// UpdateSubscriptionRequest is the payload for updating a subscription.
// @Description Тело запроса на обновление существующей подпикси
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" example:"Yandex Plus"`
	Price       *int    `json:"price,omitempty" example:"500"`
	StartDate   *string `json:"start_date,omitempty" example:"08-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2025"`
}

// TotalCostRequest is the query input for the total cost endpoint.
// @Description Параметры для получения полной сптимости подписки
type TotalCostRequest struct {
	// Start of the period (MM-YYYY)
	From string `form:"from" binding:"required" example:"01-2025"`
	// End of the period (MM-YYYY)
	To string `form:"to" binding:"required" example:"12-2025"`
	// Filter by user UUID (optional)
	UserID *string `form:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	// Filter by service name (optional)
	ServiceName *string `form:"service_name" example:"Yandex Plus"`
}

// TotalCostResponse contains the computed total cost.
// @Description Ответ, содержащий полную стоимость подписки
type TotalCostResponse struct {
	// Total cost in rubles
	TotalCost int `json:"total_cost" example:"4800"`
	// Period start
	From string `json:"from" example:"01-2025"`
	// Period end
	To string `json:"to" example:"12-2025"`
}

// ErrorResponse represents an API error.
// @Description Вывод ошибки
type ErrorResponse struct {
	Error string `json:"error" example:"subscription not found"`
}
