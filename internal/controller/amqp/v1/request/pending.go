package request

import "time"

// OrderPending is the order.pending message published by the order service.
type OrderPending struct {
	OrderID       string        `json:"order_id"`
	UserEmail     string        `json:"user_email"`
	PaymentMethod string        `json:"payment_method"`
	PaymentCode   string        `json:"payment_code"`
	TotalPrice    string        `json:"total_price"`
	ExpiresAt     time.Time     `json:"expires_at"`
	Items         []PendingItem `json:"items"`
}

// PendingItem is one ticket line in an order.pending message.
type PendingItem struct {
	TicketName string `json:"ticket_name"`
	EventName  string `json:"event_name"`
	Quantity   int    `json:"quantity"`
	Subtotal   string `json:"subtotal"`
}
