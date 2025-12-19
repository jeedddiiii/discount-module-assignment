package service

import (
	"discount-module-assignment/dto"
	"encoding/json"
	"errors"
	"log"
	"math"

	"github.com/gin-gonic/gin"
)

func CalculateDiscount(c *gin.Context, req dto.DiscountRequest) (finalPrice float64, err error) {
	var couponCampaign interface{}
	var onTopCampaign interface{}
	var seasonalCampaign interface{}

	var totalPrice int64 = 0
	for _, product := range req.Product {
		totalPrice += product.Amount * float64toInt64(product.Price)
	}

	err = ValidateCampaigns(c, req, &couponCampaign, &onTopCampaign, &seasonalCampaign)
	if err != nil {
		return 0, err
	}

	totalPrice = ApplyCouponCampaign(totalPrice, couponCampaign)
	totalPrice = ApplyOnTopCampaign(totalPrice, req, onTopCampaign)
	totalPrice = ApplySeasonalCampaign(totalPrice, seasonalCampaign)

	if totalPrice < 0 {
		totalPrice = 0
	}

	finalPrice = int64toFloat64Decimal2(totalPrice)

	return finalPrice, nil
}

func ValidateCampaigns(c *gin.Context, req dto.DiscountRequest, couponCampaign *interface{}, onTopCampaign *interface{}, seasonalCampaign *interface{}) error {
	for _, rawCampaign := range req.Campaign {
		var base dto.CampaignBase
		if err := json.Unmarshal(rawCampaign, &base); err != nil {
			return errors.New("invalid campaign format")
		}

		if base.Type == "" {
			return errors.New("campaign type is required")
		}

		switch base.Type {
		case dto.CouponFixed:
			if *couponCampaign == nil {
				var campaign dto.CouponFixedRequest
				if err := json.Unmarshal(rawCampaign, &campaign); err == nil {
					if campaign.Amount <= 0 {
						return errors.New("invalid coupon fixed amount")
					}
					*couponCampaign = campaign
				}
			} else {
				return errors.New("duplicate coupon campaign detected")
			}
		case dto.CouponPercentage:
			if *couponCampaign == nil {
				var campaign dto.CouponPercentageRequest
				if err := json.Unmarshal(rawCampaign, &campaign); err == nil {
					if campaign.Percentage <= 0 || campaign.Percentage > 100 {
						return errors.New("invalid coupon percentage value")
					}
					*couponCampaign = campaign
				}
			} else {
				return errors.New("duplicate coupon campaign detected")
			}
		case dto.OnTopCategory:
			if *onTopCampaign == nil {
				var campaign dto.OnTopCategoryRequest
				if err := json.Unmarshal(rawCampaign, &campaign); err == nil {
					if campaign.Category == "" {
						return errors.New("invalid on top category value")
					}
					if campaign.Percentage <= 0 || campaign.Percentage > 100 {
						return errors.New("invalid on top category percentage value")
					}
					*onTopCampaign = campaign
				}
			} else {
				return errors.New("duplicate on top campaign detected")
			}
		case dto.OnTopPoints:
			if *onTopCampaign == nil {
				var campaign dto.OnTopPointsRequest
				if err := json.Unmarshal(rawCampaign, &campaign); err == nil {
					if campaign.Points <= 0 {
						return errors.New("invalid on top points value")
					}
					*onTopCampaign = campaign
				}
			} else {
				return errors.New("duplicate on top campaign detected")
			}
		case dto.Seasonal:
			if *seasonalCampaign == nil {
				var campaign dto.SeasonalRequest
				if err := json.Unmarshal(rawCampaign, &campaign); err == nil {
					if campaign.Every <= 0 || campaign.Discount <= 0 {
						return errors.New("invalid seasonal campaign values")
					}
					*seasonalCampaign = &campaign
				}
			} else {
				return errors.New("duplicate seasonal campaign detected")

			}
		}
	}
	return nil
}

func ApplyCouponCampaign(totalPrice int64, campaign interface{}) int64 {
	switch c := campaign.(type) {
	case dto.CouponFixedRequest:
		totalPrice -= float64toInt64(c.Amount)
	case dto.CouponPercentageRequest:
		discount := totalPrice * parsePercent(c.Percentage) / 10000
		totalPrice -= discount
	}
	log.Default().Println("Total Price after Coupon Campaign:", int64toFloat64Decimal2(totalPrice))
	return totalPrice
}

func ApplyOnTopCampaign(totalPrice int64, req dto.DiscountRequest, campaign interface{}) int64 {
	switch c := campaign.(type) {
	case dto.OnTopCategoryRequest:
		var categoryTotal int64 = 0
		for _, product := range req.Product {
			if product.Category == c.Category {
				categoryTotal += product.Amount * float64toInt64(product.Price)
			}
		}
		if totalPrice > 0 {
			discount := categoryTotal * (parsePercent(c.Percentage)) / 10000
			totalPrice -= int64(discount)
		}
	case dto.OnTopPointsRequest:
		discount := c.Points * 100

		maxDiscount := totalPrice * 20 / 100
		if discount > maxDiscount {
			discount = maxDiscount
		}

		totalPrice -= discount
	}
	log.Default().Println("Total Price after On Top Campaign:", int64toFloat64Decimal2(totalPrice))
	return totalPrice
}

func ApplySeasonalCampaign(totalPrice int64, campaign interface{}) int64 {
	switch c := campaign.(type) {
	case *dto.SeasonalRequest:
		multiplier := totalPrice / float64toInt64(c.Every)
		totalPrice -= multiplier * float64toInt64(c.Discount)
	}
	log.Default().Println("Total Price after Seasonal Campaign:", int64toFloat64Decimal2(totalPrice))
	return totalPrice
}

func float64toInt64(value float64) int64 {
	return int64(math.Round(value * 100))
}

func int64toFloat64Decimal2(value int64) float64 {
	return float64(value) / 100
}

func parsePercent(p float64) int64 {
	return int64(math.Round(p * 100))
}
