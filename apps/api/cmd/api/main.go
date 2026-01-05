package main

import (
	"apps/api/config"
	"apps/api/internal/routes"
	"apps/api/pkg/db/postgres"
	"log"

	_ "apps/api/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	swagger "github.com/swaggo/gin-swagger"
)

// @title Go Finance REST API
// @version 1.0
func main() {
	log.Print("Starting API...")

	cfg, err := config.Load("./config/")
	if err != nil {
		log.Fatalf("LoadConfig: %v", err)
	}

	db, err := postgres.NewDB(cfg)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	} else {
		log.Println("Connected to database")
		sqlDB, _ := db.DB()
		defer sqlDB.Close()
	}

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
	}))

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	routes.MapRoutes(router.Group("/api"), db)

	router.GET("/swagger/*any", swagger.WrapHandler(swaggerFiles.Handler))

	router.Run(":8080")
}
