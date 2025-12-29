package main

import (
	"apps/api/pkg/db/postgres"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @title Go Finance REST API
// @version 1.0
func main() {
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	db, err := postgres.NewDB()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	} else {
		log.Println("Connected to database")
		defer db.Close()
	}

	http.ListenAndServe(":8080", router)
}
