package v1

import (
	"context"
	"fmt"

	"github.com/rojakkurniawan/concertic-notification-service/internal/controller/amqp/v1/request"
	"github.com/rojakkurniawan/concertic-notification-service/internal/entity"
	"github.com/rojakkurniawan/concertic-notification-service/internal/usecase/notification"
)

// V1 handles notification commands.
type V1 struct {
	notifications *notification.UseCase
}

// New creates version 1 notification handlers.
func New(notifications *notification.UseCase) *V1 {
	return &V1{notifications: notifications}
}

// Pending sends the payment instruction for one order.pending message.
func (r *V1) Pending(ctx context.Context, body []byte) error {
	var message request.OrderPending
	if err := decode(body, &message); err != nil {
		return fmt.Errorf("v1.Order.Pending: json.Unmarshal: %w", err)
	}

	if err := r.notifications.OrderPending(ctx, pendingOrder(message)); err != nil {
		return fmt.Errorf("v1.Order.Pending: r.notifications.OrderPending: %w", err)
	}

	return nil
}

// Expired sends the payment-timeout notice for one order.expired message.
func (r *V1) Expired(ctx context.Context, body []byte) error {
	var message request.OrderExpired
	if err := decode(body, &message); err != nil {
		return fmt.Errorf("v1.Order.Expired: json.Unmarshal: %w", err)
	}

	if err := r.notifications.OrderExpired(ctx, expiredOrder(message)); err != nil {
		return fmt.Errorf("v1.Order.Expired: r.notifications.OrderExpired: %w", err)
	}

	return nil
}

// Paid sends invoice and ticket emails for one order.paid message.
func (r *V1) Paid(ctx context.Context, body []byte) error {
	var message request.OrderPaid
	if err := decode(body, &message); err != nil {
		return fmt.Errorf("v1.Order.Paid: json.Unmarshal: %w", err)
	}

	if err := r.notifications.OrderPaid(ctx, paidOrder(message)); err != nil {
		return fmt.Errorf("v1.Order.Paid: r.notifications.OrderPaid: %w", err)
	}

	return nil
}

func pendingOrder(message request.OrderPending) entity.PendingOrder {
	items := make([]entity.PendingItem, 0, len(message.Items))
	for _, item := range message.Items {
		items = append(items, entity.PendingItem{
			TicketName: item.TicketName,
			EventName:  item.EventName,
			Quantity:   item.Quantity,
			Subtotal:   item.Subtotal,
		})
	}

	return entity.PendingOrder{
		OrderID:       message.OrderID,
		UserEmail:     message.UserEmail,
		PaymentMethod: message.PaymentMethod,
		PaymentCode:   message.PaymentCode,
		TotalPrice:    message.TotalPrice,
		ExpiresAt:     message.ExpiresAt,
		Items:         items,
	}
}

func expiredOrder(message request.OrderExpired) entity.ExpiredOrder {
	items := make([]entity.PendingItem, 0, len(message.Items))
	for _, item := range message.Items {
		items = append(items, entity.PendingItem{
			TicketName: item.TicketName,
			EventName:  item.EventName,
			Quantity:   item.Quantity,
			Subtotal:   item.Subtotal,
		})
	}

	return entity.ExpiredOrder{
		OrderID:       message.OrderID,
		UserEmail:     message.UserEmail,
		PaymentMethod: message.PaymentMethod,
		PaymentCode:   message.PaymentCode,
		TotalPrice:    message.TotalPrice,
		ExpiresAt:     message.ExpiresAt,
		Items:         items,
	}
}

func paidOrder(message request.OrderPaid) entity.PaidOrder {
	items := make([]entity.PaidItem, 0, len(message.Items))

	for _, item := range message.Items {
		attendees := make([]entity.PaidAttendee, 0, len(item.Attendees))
		for _, attendee := range item.Attendees {
			attendees = append(attendees, entity.PaidAttendee{
				Name:  attendee.Name,
				Email: attendee.Email,
				Phone: attendee.Phone,
				Code:  attendee.Code,
			})
		}

		items = append(items, entity.PaidItem{
			EventID:    item.EventID,
			TicketID:   item.TicketID,
			TicketName: item.TicketName,
			EventName:  item.EventName,
			Quantity:   item.Quantity,
			Price:      item.Price,
			Subtotal:   item.Subtotal,
			ValidOn:    item.ValidOn,
			Attendees:  attendees,
		})
	}

	return entity.PaidOrder{
		OrderID:       message.OrderID,
		UserEmail:     message.UserEmail,
		PaymentMethod: message.PaymentMethod,
		PaymentCode:   message.PaymentCode,
		TotalPrice:    message.TotalPrice,
		PaidAt:        message.PaidAt,
		Items:         items,
	}
}
