package amqp

import (
	v1 "github.com/rojakkurniawan/concertic-notification-service/internal/controller/amqp/v1"
	"github.com/rojakkurniawan/concertic-notification-service/internal/usecase/notification"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/rabbitmq/direct/server"
)

const (
	// Exchange is the direct exchange for notification commands.
	Exchange = v1.Exchange
)

// Queues returns every notification queue that must be declared.
func Queues() []string {
	return v1.Queues()
}

// NewRouter registers notification consumers.
func NewRouter(notifications *notification.UseCase) map[string]server.Route {
	handler := v1.New(notifications)

	return map[string]server.Route{
		v1.QueueOrderPending: {Consumer: "notification-order-pending", Handler: handler.Pending},
		v1.QueueOrderExpired: {Consumer: "notification-order-expired", Handler: handler.Expired},
		v1.QueueOrderPaid:    {Consumer: "notification-order-paid", Handler: handler.Paid},
	}
}
