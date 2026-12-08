package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rojakkurniawan/concertic-notification-service/config"
	amqpctrl "github.com/rojakkurniawan/concertic-notification-service/internal/controller/amqp"
	"github.com/rojakkurniawan/concertic-notification-service/internal/controller/restapi"
	"github.com/rojakkurniawan/concertic-notification-service/internal/usecase/notification"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/httpserver"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/mail"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/metrics"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/rabbitmq/direct"
	rmqserver "github.com/rojakkurniawan/concertic-notification-service/pkg/rabbitmq/direct/server"
)

type servers struct {
	http *httpserver.Server
	amqp *rmqserver.Server
}

func initMetrics(cfg *config.Config) *metrics.Metrics {
	if !cfg.Metrics.Enabled {
		return nil
	}

	return metrics.New()
}

// Run initializes application dependencies and manages the server lifecycle.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	rabbitClient, err := direct.New(cfg.RabbitMQ.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: direct.New: %w", err))
	}
	defer rabbitClient.Close()

	mailClient, err := mail.New(
		cfg.SMTP.Host,
		mail.Port(cfg.SMTP.Port),
		mail.From(cfg.SMTP.From),
		mail.Auth(cfg.SMTP.Username, cfg.SMTP.Password),
		mail.TLS(cfg.SMTP.TLS),
	)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: mail.New: %w", err))
	}
	defer mailClient.Close()

	notices := notification.New(mailClient)
	amqpServer, err := rmqserver.New(
		cfg.RabbitMQ.URL,
		amqpctrl.Exchange,
		amqpctrl.Queues(),
		amqpctrl.NewRouter(notices),
		l,
		rmqserver.Prefetch(10),
	)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: rmqserver.New: %w", err))
	}

	httpServer := httpserver.New(l, httpserver.Port(cfg.HTTP.Port))
	restapi.NewRouter(httpServer.App, []restapi.HealthChecker{rabbitClient}, initMetrics(cfg), l)

	s := servers{http: httpServer, amqp: amqpServer}
	s.start()

	l.Info("app.Run: %s version %s started", cfg.App.Name, cfg.App.Version)

	s.waitForShutdown(l)
}

func (s *servers) start() {
	s.amqp.Start()
	s.http.Start()
}

func (s *servers) waitForShutdown(l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupt)

	select {
	case sig := <-interrupt:
		l.Info("app.servers.waitForShutdown: received signal: %s", sig.String())

	case err := <-s.http.Notify():
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.http.Notify: %w", err))

	case err := <-s.amqp.Notify():
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.amqp.Notify: %w", err))
	}

	if err := s.amqp.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.amqp.Shutdown: %w", err))
	}

	if err := s.http.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.http.Shutdown: %w", err))
	}
}
