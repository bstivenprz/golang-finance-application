package handlers

import (
	"apps/api/internal/dtos"
	"apps/api/internal/models"
	"apps/api/internal/repositories"
	"apps/api/internal/services"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	stockRepo repositories.Repository
}

func NewHandler(stockRepo repositories.Repository) *Handler {
	return &Handler{
		stockRepo: stockRepo,
	}
}

// @Summary Get stocks
// @Description Get stocks
// @Accept json
// @Produce json
// @Success 200 {object} dtos.Response
// @Router /api/stocks [get]
func (h *Handler) Get(c *gin.Context) {
	page := c.Query("page")
	fmt.Println("page", page)
	stocks, err := services.GetStocks(page)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = h.saveInDatabase(c.Request.Context(), stocks)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := h.toDTO(stocks)
	c.JSON(http.StatusOK, response)
}

func parsePrice(priceStr string) float32 {
	cleaned := strings.TrimSpace(strings.TrimPrefix(priceStr, "$"))
	price, err := strconv.ParseFloat(cleaned, 32)
	if err != nil {
		return 0
	}
	return float32(price)
}

func (h *Handler) saveInDatabase(ctx context.Context, resp services.StocksResponse) error {
	stocks := []models.Stock{}
	for _, stock := range resp.Items {
		s := models.Stock{
			Ticker:          stock.Ticker,
			TargetPriceFrom: parsePrice(stock.TargetFrom),
			TargetPriceTo:   parsePrice(stock.TargetTo),
			Company:         stock.Company,
			Action:          stock.RatingTo,
			Time:            stock.Time,
		}
		stocks = append(stocks, s)
	}

	// Use batch insert
	return h.stockRepo.CreateBatch(ctx, stocks)
}

func (h *Handler) toDTO(resp services.StocksResponse) dtos.Response {
	items := make([]dtos.Stock, 0, len(resp.Items))
	for _, stock := range resp.Items {
		items = append(items, dtos.Stock{
			Ticker:          stock.Ticker,
			TargetPriceFrom: parsePrice(stock.TargetFrom),
			TargetPriceTo:   parsePrice(stock.TargetTo),
			Company:         stock.Company,
			Action:          stock.RatingTo,
			Time:            stock.Time,
		})
	}

	return dtos.Response{
		Items:    items,
		NextPage: resp.NextPage,
	}
}
