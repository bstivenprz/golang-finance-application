package routes

import (
	"apps/api/internal/handlers"
	"apps/api/internal/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func MapRoutes(router *gin.RouterGroup, db *gorm.DB) {
	stockRepo := repositories.NewStockRespository(db)
	stockHandler := handlers.NewHandler(stockRepo)

	router.GET("/stocks", stockHandler.Get)
}
