package middleware

import (
	"fmt"
	"io"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-notification-service/pkg/logger"
)

func logPanic(l logger.Interface) gin.RecoveryFunc {
	return func(ctx *gin.Context, recovered any) {
		err := fmt.Errorf("%s %s: panic recovered: %v\n%s", ctx.Request.Method, ctx.Request.URL.Path, recovered, debug.Stack())

		l.Error(err, "middleware.logPanic: panic recovered")

		ctx.AbortWithStatus(http.StatusInternalServerError)
	}
}

// Recovery creates middleware that logs panics and returns an internal server error.
func Recovery(l logger.Interface) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, logPanic(l))
}
