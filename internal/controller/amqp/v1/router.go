package v1

const (
	// Exchange is the direct exchange for notification commands.
	Exchange = "concertic.notification"

	// QueueOrderPending receives a payment instruction.
	QueueOrderPending = "order.pending"

	// QueueOrderExpired receives an elapsed payment window.
	QueueOrderExpired = "order.expired"

	// QueueOrderPaid receives a paid order.
	QueueOrderPaid = "order.paid"
)

// Queues returns every notification queue that must be declared.
func Queues() []string {
	return []string{QueueOrderPending, QueueOrderExpired, QueueOrderPaid}
}
