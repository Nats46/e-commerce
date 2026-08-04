package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "pending"
	StatusConfirmed = "confirmed"
	StatusShipped   = "shipped"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
)

type Order struct {
	ID           uuid.UUID   `json:"id" gorm:"type:uuid;primaryKey;"`
	UserID       uuid.UUID   `json:"user_id" gorm:"type:uuid;not null;index"`
	Status       string      `json:"status" gorm:"not null;default:'pending'"`
	Subtotal     float64     `json:"subtotal" gorm:"type:decimal(10,2);not null"`
	Discount     float64     `json:"discount" gorm:"type:decimal(10,2);not null;default:0"`
	Total        float64     `json:"total" gorm:"type:decimal(10,2);not null"`
	CouponCode   *string     `json:"coupon_code,omitempty" gorm:"size:100"`
	OrderItems   []OrderItem `json:"order_items,omitempty" gorm:"foreignKey:OrderID"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;"`
	OrderID     uuid.UUID `json:"order_id" gorm:"type:uuid;not null;index"`
	ProductID   uuid.UUID `json:"product_id" gorm:"type:uuid;not null"`
	ProductName string    `json:"product_name" gorm:"not null"`
	Price       float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	Quantity    int       `json:"quantity" gorm:"not null"`
}
