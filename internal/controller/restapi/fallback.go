package restapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func routeNotFound(ctx *gin.Context) {
	ctx.AbortWithStatus(http.StatusNotFound)
}

func methodNotAllowed(ctx *gin.Context) {
	ctx.AbortWithStatus(http.StatusMethodNotAllowed)
}
