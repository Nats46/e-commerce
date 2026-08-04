package service

type CreateCouponRequest struct {
	Code             string   `json:"code" binding:"required"`
	DiscountType     string   `json:"discount_type" binding:"required,oneof=percentage fixed"`
	DiscountValue    float64  `json:"discount_value" binding:"required,gt=0"`
	MinOrderAmount   float64  `json:"min_order_amount"`
	MaxDiscountAmount *float64 `json:"max_discount_amount,omitempty"`
	UsageLimit       int      `json:"usage_limit"`
	StartsAt         string   `json:"starts_at" binding:"required"`
	ExpiresAt        string   `json:"expires_at" binding:"required"`
}

type UpdateCouponRequest struct {
	Code             *string  `json:"code"`
	DiscountType     *string  `json:"discount_type" binding:"omitempty,oneof=percentage fixed"`
	DiscountValue    *float64 `json:"discount_value" binding:"omitempty,gt=0"`
	MinOrderAmount   *float64 `json:"min_order_amount"`
	MaxDiscountAmount *float64 `json:"max_discount_amount"`
	UsageLimit       *int     `json:"usage_limit" binding:"omitempty,gte=0"`
	StartsAt         *string  `json:"starts_at"`
	ExpiresAt        *string  `json:"expires_at"`
	IsActive         *bool    `json:"is_active"`
}

type CreateCampaignRequest struct {
	Name             string   `json:"name" binding:"required"`
	Description      string   `json:"description"`
	DiscountType     string   `json:"discount_type" binding:"required,oneof=percentage fixed"`
	DiscountValue    float64  `json:"discount_value" binding:"required,gt=0"`
	MinOrderAmount   float64  `json:"min_order_amount"`
	MaxDiscountAmount *float64 `json:"max_discount_amount,omitempty"`
	StartsAt         string   `json:"starts_at" binding:"required"`
	ExpiresAt        string   `json:"expires_at" binding:"required"`
}

type UpdateCampaignRequest struct {
	Name             *string  `json:"name"`
	Description      *string  `json:"description"`
	DiscountType     *string  `json:"discount_type" binding:"omitempty,oneof=percentage fixed"`
	DiscountValue    *float64 `json:"discount_value" binding:"omitempty,gt=0"`
	MinOrderAmount   *float64 `json:"min_order_amount"`
	MaxDiscountAmount *float64 `json:"max_discount_amount"`
	StartsAt         *string  `json:"starts_at"`
	ExpiresAt        *string  `json:"expires_at"`
	IsActive         *bool    `json:"is_active"`
}

type ValidateCouponRequest struct {
	Code       string  `json:"code" binding:"required"`
	Subtotal   float64 `json:"subtotal" binding:"required,gt=0"`
}

type CalculateDiscountRequest struct {
	Subtotal   float64  `json:"subtotal" binding:"required,gt=0"`
	CouponCode *string  `json:"coupon_code,omitempty"`
}

type DiscountResult struct {
	Applicable   bool     `json:"applicable"`
	Code         *string  `json:"code,omitempty"`
	Type         string   `json:"type,omitempty"`
	Value        float64  `json:"value,omitempty"`
	Amount       float64  `json:"amount,omitempty"`
	Description  string   `json:"description"`
}
