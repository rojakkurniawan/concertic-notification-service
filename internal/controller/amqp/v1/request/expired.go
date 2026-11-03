package request

import "time"

// OrderExpired is the order.expired message published by the order service.
type OrderExpired struct {
	OrderID       string        `json:"order_id"`
	UserEmail     string        `json:"user_email"`
	PaymentMethod string        `json:"payment_method"`
	PaymentCode   string        `json:"payment_code"`
	TotalPrice    string        `json:"total_price"`
	ExpiresAt     time.Time     `json:"expires_at"`
	Items         []PendingItem `json:"items"`
}
