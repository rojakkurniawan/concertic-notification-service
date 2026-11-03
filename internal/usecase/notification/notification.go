package notification

import (
	"context"
	"fmt"
	"strings"

	"github.com/rojakkurniawan/concertic-notification-service/internal/entity"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/mail"
)

// UseCase sends payment instructions, invoices, and ticket emails.
type UseCase struct {
	mail *mail.Client
}

// New creates a notification use case.
func New(mailClient *mail.Client) *UseCase {
	return &UseCase{mail: mailClient}
}

// OrderPending sends the payment instruction to the account owner.
func (uc *UseCase) OrderPending(ctx context.Context, order entity.PendingOrder) error {
	owner := strings.TrimSpace(order.UserEmail)
	if owner == "" {
		return fmt.Errorf("notification.UseCase.OrderPending: order %s has no user email", order.OrderID)
	}

	body, err := paymentBody(order)
	if err != nil {
		return fmt.Errorf("notification.UseCase.OrderPending: paymentBody: %w", err)
	}

	if err := uc.mail.SendHTML(ctx, owner, paymentSubject(order), body, nil); err != nil {
		return fmt.Errorf("notification.UseCase.OrderPending: payment: %w", err)
	}

	return nil
}

// OrderExpired tells the account owner that the payment window elapsed.
func (uc *UseCase) OrderExpired(ctx context.Context, order entity.ExpiredOrder) error {
	owner := strings.TrimSpace(order.UserEmail)
	if owner == "" {
		return fmt.Errorf("notification.UseCase.OrderExpired: order %s has no user email", order.OrderID)
	}

	body, err := expiredBody(order)
	if err != nil {
		return fmt.Errorf("notification.UseCase.OrderExpired: expiredBody: %w", err)
	}

	if err := uc.mail.SendHTML(ctx, owner, expiredSubject(order), body, nil); err != nil {
		return fmt.Errorf("notification.UseCase.OrderExpired: expired: %w", err)
	}

	return nil
}

// OrderPaid sends the invoice and every ticket to the account owner, and one ticket email to each other attendee.
func (uc *UseCase) OrderPaid(ctx context.Context, order entity.PaidOrder) error {
	owner := strings.TrimSpace(order.UserEmail)
	if owner == "" {
		return fmt.Errorf("notification.UseCase.OrderPaid: order %s has no user email", order.OrderID)
	}

	invoice, err := invoiceBody(order)
	if err != nil {
		return fmt.Errorf("notification.UseCase.OrderPaid: invoiceBody: %w", err)
	}

	if err := uc.mail.SendHTML(ctx, owner, paidSubject(order), invoice, nil); err != nil {
		return fmt.Errorf("notification.UseCase.OrderPaid: invoice: %w", err)
	}

	tickets, images, err := ticketsBody(order)
	if err != nil {
		return fmt.Errorf("notification.UseCase.OrderPaid: ticketsBody: %w", err)
	}

	if err := uc.mail.SendHTML(ctx, owner, ticketsSubject(order), tickets, images); err != nil {
		return fmt.Errorf("notification.UseCase.OrderPaid: tickets: %w", err)
	}

	for _, item := range order.Items {
		for _, attendee := range item.Attendees {
			email := strings.TrimSpace(attendee.Email)
			if email == "" || strings.EqualFold(email, owner) || strings.TrimSpace(attendee.Code) == "" {
				continue
			}

			body, images, err := ticketBody(order, item, attendee)
			if err != nil {
				return fmt.Errorf("notification.UseCase.OrderPaid: ticketBody: %w", err)
			}

			if err := uc.mail.SendHTML(ctx, email, attendeeSubject(order, item, attendee), body, images); err != nil {
				return fmt.Errorf("notification.UseCase.OrderPaid: ticket %s: %w", attendee.Code, err)
			}
		}
	}

	return nil
}

func paymentSubject(order entity.PendingOrder) string {
	return withOrder("Menunggu Pembayaran untuk Pesanan "+eventNames(pendingEvents(order.Items)), order.OrderID)
}

func expiredSubject(order entity.ExpiredOrder) string {
	return withOrder("Pesanan Kedaluwarsa untuk "+eventNames(pendingEvents(order.Items)), order.OrderID)
}

func paidSubject(order entity.PaidOrder) string {
	return withOrder("Pembayaran Berhasil untuk Pesanan "+eventNames(paidEvents(order.Items)), order.OrderID)
}

func ticketsSubject(order entity.PaidOrder) string {
	return withOrder("Tiket untuk Pesanan "+eventNames(paidEvents(order.Items)), order.OrderID)
}

func attendeeSubject(order entity.PaidOrder, item entity.PaidItem, attendee entity.PaidAttendee) string {
	return withOrder("Tiket untuk "+strings.TrimSpace(attendee.Name)+" - "+strings.TrimSpace(item.EventName), order.OrderID)
}

func withOrder(prefix, orderID string) string {
	return prefix + " - No. Pesanan " + strings.ToUpper(strings.TrimSpace(orderID))
}

func pendingEvents(items []entity.PendingItem) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.EventName)
	}
	return names
}

func paidEvents(items []entity.PaidItem) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.EventName)
	}
	return names
}

func eventNames(names []string) string {
	seen := map[string]struct{}{}
	unique := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		unique = append(unique, name)
	}
	return strings.Join(unique, ", ")
}

func paymentBody(order entity.PendingOrder) (string, error) {
	items := make([]paymentItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, paymentItem{
			Event:    item.EventName,
			Name:     item.TicketName,
			Quantity: item.Quantity,
			Subtotal: rupiah(item.Subtotal),
		})
	}

	var body strings.Builder
	err := paymentTemplate.Execute(&body, paymentData{
		OrderID:       order.OrderID,
		Events:        eventNames(pendingEvents(order.Items)),
		ExpiresAt:     jakartaTime(order.ExpiresAt),
		PaymentMethod: strings.ToUpper(strings.TrimSpace(order.PaymentMethod)),
		PaymentCode:   order.PaymentCode,
		TotalPrice:    rupiah(order.TotalPrice),
		Items:         items,
	})
	if err != nil {
		return "", err
	}

	return body.String(), nil
}

func expiredBody(order entity.ExpiredOrder) (string, error) {
	items := make([]paymentItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, paymentItem{
			Event:    item.EventName,
			Name:     item.TicketName,
			Quantity: item.Quantity,
			Subtotal: rupiah(item.Subtotal),
		})
	}

	var body strings.Builder
	err := expiredTemplate.Execute(&body, paymentData{
		Title:         "Pembayaran Kedaluwarsa",
		Heading:       "Pembayaran Kedaluwarsa",
		WhenLabel:     "Batas akhir pembayaran",
		AmountLabel:   "Jumlah yang harus dibayar",
		OrderID:       order.OrderID,
		Events:        eventNames(pendingEvents(order.Items)),
		ExpiresAt:     jakartaTime(order.ExpiresAt),
		PaymentMethod: strings.ToUpper(strings.TrimSpace(order.PaymentMethod)),
		PaymentCode:   order.PaymentCode,
		TotalPrice:    rupiah(order.TotalPrice),
		Items:         items,
	})
	if err != nil {
		return "", err
	}

	return body.String(), nil
}

func invoiceBody(order entity.PaidOrder) (string, error) {
	items := make([]paymentItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, paymentItem{
			Event:    item.EventName,
			Name:     item.TicketName,
			Quantity: item.Quantity,
			Subtotal: rupiah(item.Subtotal),
		})
	}

	var body strings.Builder
	err := invoiceTemplate.Execute(&body, paymentData{
		Title:         "Bukti Pembayaran Pesanan",
		Heading:       "Bukti Pembayaran Pesanan",
		WhenLabel:     "Waktu pembayaran",
		AmountLabel:   "Total pembayaran",
		OrderID:       order.OrderID,
		Events:        eventNames(paidEvents(order.Items)),
		ExpiresAt:     jakartaTime(order.PaidAt),
		PaymentMethod: strings.ToUpper(strings.TrimSpace(order.PaymentMethod)),
		PaymentCode:   order.PaymentCode,
		TotalPrice:    rupiah(order.TotalPrice),
		Items:         items,
	})
	if err != nil {
		return "", err
	}

	return body.String(), nil
}

func ticketsBody(order entity.PaidOrder) (string, map[string][]byte, error) {
	groups, images, err := ticketGroups(order)
	if err != nil {
		return "", nil, err
	}

	var body strings.Builder
	err = ticketsTemplate.Execute(&body, ticketsData{
		OrderID: order.OrderID,
		Groups:  groups,
	})
	if err != nil {
		return "", nil, err
	}

	return body.String(), images, nil
}

func ticketBody(order entity.PaidOrder, item entity.PaidItem, attendee entity.PaidAttendee) (string, map[string][]byte, error) {
	code := strings.TrimSpace(attendee.Code)
	png, err := qrPNG(code)
	if err != nil {
		return "", nil, err
	}

	id := "ticket-" + code
	var body strings.Builder
	err = oneTicketTemplate.Execute(&body, oneTicketData{
		EventName:  item.EventName,
		TicketName: item.TicketName,
		ValidOn:    jakartaDate(item.ValidOn),
		Name:       attendee.Name,
		Code:       code,
		ContentID:  id,
		OrderID:    order.OrderID,
	})
	if err != nil {
		return "", nil, err
	}

	return body.String(), map[string][]byte{id: png}, nil
}
