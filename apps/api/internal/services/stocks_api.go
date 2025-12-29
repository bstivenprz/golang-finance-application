package services

import (
	"errors"
	"net/http"
	"os"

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
}

func GetStocks() (StocksResponse, error) {
	client := resty.New()

	res, err := client.R().SetAuthToken(os.Getenv("API_KEY")).SetResult(&StocksResponse{}).Get("https://api.karenai.click/swechallenge/list")

	if err != nil {
		return StocksResponse{}, err
	}

	if res.StatusCode() != http.StatusOK {
		return StocksResponse{}, errors.New("failed to get stocks")
	}

	return res.Result().(StocksResponse), nil
}
