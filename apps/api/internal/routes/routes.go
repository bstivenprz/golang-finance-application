package routes

import (
	"apps/api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func MapRoutes(router *gin.RouterGroup) {
	router.GET("/stocks", handlers.Get)
}
