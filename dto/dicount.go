package dto

import (
	"encoding/json"
)

type DiscountRequest struct {
	Product  []Product         `json:"products" binding:"required,dive"`
	Campaign []json.RawMessage `json:"campaigns" binding:"required,dive"`
}

type Product struct {
	ID       int     `json:"id" binding:"required"`
	Name     string  `json:"name" binding:"required"`
	Category string  `json:"category" binding:"required"`
	Amount   int64   `json:"amount" binding:"required,min=1"`
	Price    float64 `json:"price" binding:"required,gt=0" `
}

type CampaignBase struct {
	Type DiscountType `json:"type"`
}

type CouponFixedRequest struct {
	Type   DiscountType `json:"type"`
	Amount float64      `json:"amount" binding:"required"`
}

type CouponPercentageRequest struct {
	Type       DiscountType `json:"type"`
	Percentage float64      `json:"percentage" binding:"required"`
}

type OnTopCategoryRequest struct {
	Type       DiscountType `json:"type"`
	Category   string       `json:"category" binding:"required"`
	Percentage float64      `json:"percentage" binding:"required"`
}

type OnTopPointsRequest struct {
	Type   DiscountType `json:"type"`
	Points int64        `json:"points" binding:"required"`
}

type SeasonalRequest struct {
	Type     DiscountType `json:"type"`
	Every    float64      `json:"every" binding:"required"`
	Discount float64      `json:"discount" binding:"required"`
}

type DiscountType string

const (
	CouponFixed      DiscountType = "COUPON_FIXED"
	CouponPercentage DiscountType = "COUPON_PERCENTAGE"
	OnTopCategory    DiscountType = "ON_TOP_CATEGORY"
	OnTopPoints      DiscountType = "ON_TOP_POINTS"
	Seasonal         DiscountType = "SEASONAL"
)
