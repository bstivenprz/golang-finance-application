package dtos

type Stock struct {
	Ticker          string  `json:"ticker"`
	TargetPriceFrom float32 `json:"target_price_from"`
	TargetPriceTo   float32 `json:"target_price_to"`
	Company         string  `json:"company"`
	Action          string  `json:"action"`
	Time            string  `json:"time"`
}
