package service

import (
	"encoding/json"
	"testing"

	"discount-module-assignment/dto"
)

func TestCalculateDiscount_SuccessFixedAmountCoupon(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 350},
			{ID: 2, Name: "Hat", Category: "Accessories", Amount: 1, Price: 250},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.CouponFixedRequest{Type: dto.CouponFixed, Amount: 50}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 550 {
		t.Fatalf("expected total 550, got %v", total)
	}
}

func TestCalculateDiscount_SuccessPercentageCoupon(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 350},
			{ID: 2, Name: "Hat", Category: "Accessories", Amount: 1, Price: 250},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.CouponPercentageRequest{Type: dto.CouponPercentage, Percentage: 10}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 540 {
		t.Fatalf("expected total 540, got %v", total)
	}
}

func TestCalculateDiscount_SuccessPercentageByCategory(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 350},
			{ID: 2, Name: "Hoodie", Category: "Clothing", Amount: 1, Price: 700},
			{ID: 3, Name: "Bag", Category: "Accessories", Amount: 1, Price: 850},
			{ID: 4, Name: "Watch", Category: "Accessories", Amount: 1, Price: 640},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.OnTopCategoryRequest{Type: dto.OnTopCategory, Category: "Clothing", Percentage: 15}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2382.5 {
		t.Fatalf("expected total 2382.5, got %v", total)
	}
}

func TestCalculateDiscount_SuccessPoints(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 350},
			{ID: 2, Name: "Hat", Category: "Clothing", Amount: 1, Price: 250},
			{ID: 3, Name: "Belt", Category: "Accessories", Amount: 1, Price: 230},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.OnTopPointsRequest{Type: dto.OnTopPoints, Points: 68}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 762 {
		t.Fatalf("expected total 762, got %v", total)
	}
}

func TestCalculateDiscount_SuccessSeasonal(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 350},
			{ID: 2, Name: "Hat", Category: "Clothing", Amount: 1, Price: 250},
			{ID: 3, Name: "Belt", Category: "Accessories", Amount: 1, Price: 230},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.SeasonalRequest{Type: dto.Seasonal, Every: 300, Discount: 40}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 750 {
		t.Fatalf("expected total 750, got %v", total)
	}
}

func TestCalculateDiscount_SuccessMultipleCampaigns(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 350},
			{ID: 2, Name: "Hat", Category: "Clothing", Amount: 1, Price: 250},
			{ID: 3, Name: "Belt", Category: "Accessories", Amount: 1, Price: 230},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.CouponFixedRequest{Type: dto.CouponFixed, Amount: 20}),
			mustJSON(t, dto.OnTopCategoryRequest{Type: dto.OnTopCategory, Category: "Clothing", Percentage: 10}),
			mustJSON(t, dto.SeasonalRequest{Type: dto.Seasonal, Every: 100, Discount: 5}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 715 {
		t.Fatalf("expected total 715, got %v", total)
	}
}

func TestCalculateDiscount_FloorAtZero(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "Hat", Category: "Clothing", Amount: 1, Price: 10},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.CouponFixedRequest{Type: dto.CouponFixed, Amount: 50}),
		},
	}

	total, err := CalculateDiscount(nil, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 0 {
		t.Fatalf("expected total 0, got %v", total)
	}
}

func TestCalculateDiscount_CouponPercentageDecimal(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "Item", Category: "A", Amount: 1, Price: 200},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.CouponPercentageRequest{
				Type: dto.CouponPercentage, Percentage: 12.5,
			}),
		},
	}

	total, _ := CalculateDiscount(nil, req)
	if total != 175 {
		t.Fatalf("expected 175, got %v", total)
	}
}

func TestCalculateDiscount_OnTopPointsCap20Percent(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "Bag", Category: "Accessories", Amount: 1, Price: 500},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.OnTopPointsRequest{
				Type: dto.OnTopPoints, Points: 200,
			}),
		},
	}

	total, _ := CalculateDiscount(nil, req)
	if total != 400 {
		t.Fatalf("expected 400, got %v", total)
	}
}

func TestCalculateDiscount_OrderMatters(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "Bag", Category: "Accessories", Amount: 1, Price: 300},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.SeasonalRequest{Type: dto.Seasonal, Every: 100, Discount: 10}),
			mustJSON(t, dto.CouponPercentageRequest{Type: dto.CouponPercentage, Percentage: 10}),
		},
	}

	total, _ := CalculateDiscount(nil, req)

	if total != 250 {
		t.Fatalf("expected 250, got %v", total)
	}
}

func TestValidateCampaigns_ErrorDuplicateCoupon(t *testing.T) {
	req := dto.DiscountRequest{
		Product: []dto.Product{
			{ID: 1, Name: "T-Shirt", Category: "Clothing", Amount: 1, Price: 100},
		},
		Campaign: []json.RawMessage{
			mustJSON(t, dto.CouponFixedRequest{Type: dto.CouponFixed, Amount: 10}),
			mustJSON(t, dto.CouponPercentageRequest{Type: dto.CouponPercentage, Percentage: 10}),
		},
	}

	err := ValidateCampaigns(nil, req, new(interface{}), new(interface{}), new(interface{}))
	if err == nil {
		t.Fatalf("expected duplicate coupon error, got nil")
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	return b
}
