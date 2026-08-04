package model

import (
	"time"

	"github.com/google/uuid"
)

type Coupon struct {
	ID               uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;"`
	Code             string     `json:"code" gorm:"uniqueIndex;not null;size:100"`
	DiscountType     string     `json:"discount_type" gorm:"not null;size:20"`
	DiscountValue    float64    `json:"discount_value" gorm:"type:decimal(10,2);not null"`
	MinOrderAmount   float64    `json:"min_order_amount" gorm:"type:decimal(10,2);not null;default:0"`
	MaxDiscountAmount *float64  `json:"max_discount_amount,omitempty" gorm:"type:decimal(10,2)"`
	UsageLimit       int        `json:"usage_limit" gorm:"not null;default:1"`
	UsedCount        int        `json:"used_count" gorm:"not null;default:0"`
	StartsAt         time.Time  `json:"starts_at" gorm:"not null"`
	ExpiresAt        time.Time  `json:"expires_at" gorm:"not null"`
	IsActive         bool       `json:"is_active" gorm:"not null;default:true"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type Campaign struct {
	ID               uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;"`
	Name             string     `json:"name" gorm:"not null"`
	Description      string     `json:"description"`
	DiscountType     string     `json:"discount_type" gorm:"not null;size:20"`
	DiscountValue    float64    `json:"discount_value" gorm:"type:decimal(10,2);not null"`
	MinOrderAmount   float64    `json:"min_order_amount" gorm:"type:decimal(10,2);not null;default:0"`
	MaxDiscountAmount *float64  `json:"max_discount_amount,omitempty" gorm:"type:decimal(10,2)"`
	StartsAt         time.Time  `json:"starts_at" gorm:"not null"`
	ExpiresAt        time.Time  `json:"expires_at" gorm:"not null"`
	IsActive         bool       `json:"is_active" gorm:"not null;default:true"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
