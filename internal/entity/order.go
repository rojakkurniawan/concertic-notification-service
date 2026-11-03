package entity

import "time"

// PendingOrder is a checkout waiting for payment.
type PendingOrder struct {
	OrderID       string
	UserEmail     string
	PaymentMethod string
	PaymentCode   string
	TotalPrice    string
	ExpiresAt     time.Time
	Items         []PendingItem
}

// PendingItem is one ticket line the buyer still has to pay.
type PendingItem struct {
	TicketName string
	EventName  string
	Quantity   int
	Subtotal   string
}

// ExpiredOrder is a checkout whose payment window elapsed.
type ExpiredOrder struct {
	OrderID       string
	UserEmail     string
	PaymentMethod string
	PaymentCode   string
	TotalPrice    string
	ExpiresAt     time.Time
	Items         []PendingItem
}

// PaidOrder is a paid checkout that needs invoice and ticket emails.
type PaidOrder struct {
	OrderID       string
	UserEmail     string
	PaymentMethod string
	PaymentCode   string
	TotalPrice    string
	PaidAt        time.Time
	Items         []PaidItem
}

// PaidItem is one ticket line on a paid order.
type PaidItem struct {
	EventID    string
	TicketID   string
	TicketName string
	EventName  string
	Quantity   int
	Price      string
	Subtotal   string
	ValidOn    *time.Time
	Attendees  []PaidAttendee
}

// PaidAttendee is one person who receives a ticket email.
type PaidAttendee struct {
	Name  string
	Email string
	Phone string
	Code  string
}
