package repository

import (
	"orders/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	CreateOrder(order *model.Order) error
	GetOrderByID(id uuid.UUID) (*model.Order, error)
	GetOrdersByUserID(userID uuid.UUID) ([]model.Order, error)
	UpdateOrder(order *model.Order) error
	GetAllOrders() ([]model.Order, error)
	CreateOrderItem(item *model.OrderItem) error
	GetOrderItems(orderID uuid.UUID) ([]model.OrderItem, error)

	GetProductByID(id uuid.UUID) (*ProductInfo, error)
	UpdateProductStock(id uuid.UUID, newStock int) error

	GetCouponByCode(code string) (*CouponInfo, error)
	IncrementCouponUsedCount(id uuid.UUID) error
}

type ProductInfo struct {
	ID    uuid.UUID `gorm:"column:id"`
	Name  string    `gorm:"column:name"`
	Price float64   `gorm:"column:price"`
	Stock int       `gorm:"column:stock"`
}

type CouponInfo struct {
	ID               uuid.UUID `gorm:"column:id"`
	Code             string    `gorm:"column:code"`
	DiscountType     string    `gorm:"column:discount_type"`
	DiscountValue    float64   `gorm:"column:discount_value"`
	MinOrderAmount   float64   `gorm:"column:min_order_amount"`
	MaxDiscountAmount *float64 `gorm:"column:max_discount_amount"`
	UsageLimit       int       `gorm:"column:usage_limit"`
	UsedCount        int       `gorm:"column:used_count"`
	StartsAt         string    `gorm:"column:starts_at"`
	ExpiresAt        string    `gorm:"column:expires_at"`
	IsActive         bool      `gorm:"column:is_active"`
}

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) RepositoryInterface {
	return &Repository{DB: db}
}

func (r *Repository) CreateOrder(order *model.Order) error {
	return r.DB.Create(order).Error
}

func (r *Repository) GetOrderByID(id uuid.UUID) (*model.Order, error) {
	var order model.Order
	if err := r.DB.Preload("OrderItems").First(&order, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *Repository) GetOrdersByUserID(userID uuid.UUID) ([]model.Order, error) {
	var orders []model.Order
	if err := r.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *Repository) UpdateOrder(order *model.Order) error {
	return r.DB.Save(order).Error
}

func (r *Repository) GetAllOrders() ([]model.Order, error) {
	var orders []model.Order
	if err := r.DB.Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *Repository) CreateOrderItem(item *model.OrderItem) error {
	return r.DB.Create(item).Error
}

func (r *Repository) GetOrderItems(orderID uuid.UUID) ([]model.OrderItem, error) {
	var items []model.OrderItem
	if err := r.DB.Where("order_id = ?", orderID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) GetProductByID(id uuid.UUID) (*ProductInfo, error) {
	var p ProductInfo
	if err := r.DB.Table("products").Select("id, name, price, stock").Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdateProductStock(id uuid.UUID, newStock int) error {
	return r.DB.Table("products").Where("id = ?", id).Update("stock", newStock).Error
}

func (r *Repository) GetCouponByCode(code string) (*CouponInfo, error) {
	var c CouponInfo
	if err := r.DB.Table("coupons").Where("code = ?", code).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) IncrementCouponUsedCount(id uuid.UUID) error {
	return r.DB.Table("coupons").Where("id = ?", id).Update("used_count", gorm.Expr("used_count + 1")).Error
}
