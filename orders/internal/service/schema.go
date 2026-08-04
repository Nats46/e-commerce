package service

import (
	"github.com/google/uuid"
)

type OrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required,gt=0"`
}

type CreateOrderRequest struct {
	Items      []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
	CouponCode *string            `json:"coupon_code,omitempty"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type DiscountResult struct {
	Code        *string  `json:"code,omitempty"`
	Type        string   `json:"type"`
	Value       float64  `json:"value"`
	Amount      float64  `json:"amount"`
	Description string   `json:"description"`
}
