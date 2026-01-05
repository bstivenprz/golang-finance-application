package models

import "gorm.io/gorm"

type Stock struct {
	gorm.Model
	Ticker          string  `json:"ticker" gorm:"column:ticker"`
	Company         string  `json:"company" gorm:"column:company"`
	TargetPriceFrom float32 `json:"target_price_from" gorm:"column:target_price_from"`
	TargetPriceTo   float32 `json:"target_price_to" gorm:"column:target_price_to"`
	Action          string  `json:"actual_rating_action" gorm:"column:action"`
	Time            string  `json:"time" gorm:"column:time"`
}

func (Stock) TableName() string {
	return "stocks"
}
