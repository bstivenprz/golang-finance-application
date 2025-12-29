package handlers

import (
	"apps/api/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Get stocks
// @Description Get stocks
// @Accept json
// @Produce json
// @Success 200 {object} gin.H
// @Router /stocks [get]
func Get(c *gin.Context) {
	stocks, err := services.GetStocks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stocks)
}
