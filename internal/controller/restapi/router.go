package restapi

import (
	"os"

	ginlogger "github.com/gin-contrib/logger"
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-notification-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/metrics"
	"github.com/rs/zerolog"
)

// NewRouter configures the internal HTTP server used for health checks and metrics.
func NewRouter(app *gin.Engine, healthCheckers []HealthChecker, m *metrics.Metrics, l logger.Interface) {
	app.Use(middleware.RequestID())

	app.Use(ginlogger.SetLogger(
		ginlogger.WithUTC(true),
		ginlogger.WithWriter(os.Stdout),
		ginlogger.WithSkipPath([]string{"/healthz", "/readyz", "/metrics"}),
		ginlogger.WithMessage("HTTP request"),
		ginlogger.WithContext(func(ctx *gin.Context, event *zerolog.Event) *zerolog.Event {
			return event.Str("request_id", middleware.GetRequestID(ctx))
		}),
		ginlogger.WithLogger(func(_ *gin.Context, l zerolog.Logger) zerolog.Logger {
			return l.Output(os.Stdout)
		}),
	))

	if m != nil {
		app.GET("/metrics", gin.WrapH(m.Handler()))
		app.Use(middleware.Metrics(m))
	}

	app.Use(middleware.Recovery(l))

	app.HandleMethodNotAllowed = true
	app.NoRoute(routeNotFound)
	app.NoMethod(methodNotAllowed)

	app.GET("/healthz", liveness)
	app.GET("/readyz", readiness(healthCheckers...))
}
