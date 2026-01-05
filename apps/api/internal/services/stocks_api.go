package services

import (
	"apps/api/config"
	"errors"
	"log"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type StocksResponse struct {
	Items []struct {
		Ticker     string `json:"ticker"`
		TargetFrom string `json:"target_from"`
		TargetTo   string `json:"target_to"`
		Company    string `json:"company"`
		Action     string `json:"action"`
		Brokerage  string `json:"brokerage"`
		RatingFrom string `json:"rating_from"`
		RatingTo   string `json:"rating_to"`
		Time       string `json:"time"`
	} `json:"items"`
	NextPage string `json:"next_page"`
}

func GetStocks(page string) (StocksResponse, error) {
	client := resty.New()
	cfg := config.Get()
	res, err := client.R().SetAuthToken(cfg.APIKey).SetHeader("Content-Type", "application/json").SetQueryParam("next_page", page).SetResult(&StocksResponse{}).Get("https://api.karenai.click/swechallenge/list")

	if err != nil {
		log.Fatalf("failed to get stocks: %v", err)
		return StocksResponse{}, err
	}

	if res.StatusCode() != http.StatusOK {
		log.Fatalf("failed to get stocks: %v", res.RawResponse.StatusCode)
		return StocksResponse{}, errors.New("failed to get stocks")
	}

	return *res.Result().(*StocksResponse), nil
}
