package service

import (
	"errors"
	"math"
	"orders/database"
	"orders/internal/model"
	"orders/internal/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var validTransitions = map[string][]string{
	model.StatusPending:   {model.StatusConfirmed, model.StatusCancelled},
	model.StatusConfirmed: {model.StatusShipped},
	model.StatusShipped:   {model.StatusDelivered},
}

type OrderServiceInterface interface {
	Create(req *CreateOrderRequest, userID uuid.UUID) (*model.Order, error)
	GetByID(id uuid.UUID) (*model.Order, error)
	GetByUserID(userID uuid.UUID) ([]model.Order, error)
	GetAll() ([]model.Order, error)
	Cancel(id uuid.UUID, userID uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string) error
}

type Service struct {
	repo repository.RepositoryInterface
}

func NewOrderService(repo repository.RepositoryInterface) OrderServiceInterface {
	return &Service{repo: repo}
}

func (s *Service) Create(req *CreateOrderRequest, userID uuid.UUID) (*model.Order, error) {
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	subtotal := 0.0
	var orderItems []model.OrderItem
	var productsToUpdate []struct {
		ID    uuid.UUID
		Stock int
	}

	for _, item := range req.Items {
		product, err := s.getProductInTx(tx, item.ProductID)
		if err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("product not found: " + item.ProductID.String())
			}
			return nil, err
		}

		if product.Stock < item.Quantity {
			tx.Rollback()
			return nil, errors.New("insufficient stock for product: " + product.Name)
		}

		orderItem := model.OrderItem{
			ID:          uuid.New(),
			ProductID:   product.ID,
			ProductName: product.Name,
			Price:       product.Price,
			Quantity:    item.Quantity,
		}
		subtotal += product.Price * float64(item.Quantity)
		orderItems = append(orderItems, orderItem)
		productsToUpdate = append(productsToUpdate, struct {
			ID    uuid.UUID
			Stock int
		}{product.ID, product.Stock - item.Quantity})
	}

	discount := 0.0
	var couponCode *string

	if req.CouponCode != nil && *req.CouponCode != "" {
		coupon, err := s.getCouponInTx(tx, *req.CouponCode)
		if err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("invalid coupon code")
			}
			return nil, err
		}

		if !coupon.IsActive {
			tx.Rollback()
			return nil, errors.New("coupon is not active")
		}

		startsAt, _ := time.Parse(time.RFC3339, coupon.StartsAt)
		expiresAt, _ := time.Parse(time.RFC3339, coupon.ExpiresAt)
		now := time.Now()
		if now.Before(startsAt) || now.After(expiresAt) {
			tx.Rollback()
			return nil, errors.New("coupon is expired or not yet active")
		}

		if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
			tx.Rollback()
			return nil, errors.New("coupon usage limit reached")
		}

		if subtotal < coupon.MinOrderAmount {
			tx.Rollback()
			return nil, errors.New("order amount does not meet coupon minimum")
		}

		discount = calculateDiscount(subtotal, coupon.DiscountType, coupon.DiscountValue, coupon.MaxDiscountAmount)
		if err := s.updateCouponInTx(tx, coupon.ID); err != nil {
			tx.Rollback()
			return nil, err
		}
		couponCode = req.CouponCode
	}

	total := subtotal - discount
	if total < 0 {
		total = 0
	}
	total = math.Round(total*100) / 100
	discount = math.Round(discount*100) / 100
	subtotal = math.Round(subtotal*100) / 100

	orderID := uuid.New()
	order := &model.Order{
		ID:         orderID,
		UserID:     userID,
		Status:     model.StatusPending,
		Subtotal:   subtotal,
		Discount:   discount,
		Total:      total,
		CouponCode: couponCode,
	}

	if err := tx.Create(order).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	for i := range orderItems {
		orderItems[i].OrderID = orderID
		if err := tx.Create(&orderItems[i]).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	for _, p := range productsToUpdate {
		if err := tx.Table("products").Where("id = ?", p.ID).Update("stock", p.Stock).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	order.OrderItems = orderItems
	return order, nil
}

func (s *Service) GetByID(id uuid.UUID) (*model.Order, error) {
	return s.repo.GetOrderByID(id)
}

func (s *Service) GetByUserID(userID uuid.UUID) ([]model.Order, error) {
	return s.repo.GetOrdersByUserID(userID)
}

func (s *Service) GetAll() ([]model.Order, error) {
	return s.repo.GetAllOrders()
}

func (s *Service) Cancel(id uuid.UUID, userID uuid.UUID) error {
	order, err := s.repo.GetOrderByID(id)
	if err != nil {
		return err
	}

	if order.UserID != userID {
		return errors.New("you can only cancel your own orders")
	}

	if order.Status != model.StatusPending {
		return errors.New("only pending orders can be cancelled")
	}

	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range order.OrderItems {
		var stock int
		if err := tx.Table("products").Select("stock").Where("id = ?", item.ProductID).Scan(&stock).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Table("products").Where("id = ?", item.ProductID).Update("stock", stock+item.Quantity).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Model(&model.Order{}).Where("id = ?", id).Update("status", model.StatusCancelled).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *Service) UpdateStatus(id uuid.UUID, status string) error {
	order, err := s.repo.GetOrderByID(id)
	if err != nil {
		return err
	}

	allowed, ok := validTransitions[order.Status]
	if !ok {
		return errors.New("cannot transition from current status: " + order.Status)
	}

	valid := false
	for _, s := range allowed {
		if s == status {
			valid = true
			break
		}
	}
	if !valid {
		return errors.New("invalid status transition from " + order.Status + " to " + status)
	}

	order.Status = status
	return s.repo.UpdateOrder(order)
}

func (s *Service) getProductInTx(tx *gorm.DB, id uuid.UUID) (*repository.ProductInfo, error) {
	var p repository.ProductInfo
	if err := tx.Table("products").Select("id, name, price, stock").Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) getCouponInTx(tx *gorm.DB, code string) (*repository.CouponInfo, error) {
	var c repository.CouponInfo
	if err := tx.Table("coupons").Where("code = ?", code).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) updateCouponInTx(tx *gorm.DB, id uuid.UUID) error {
	return tx.Table("coupons").Where("id = ?", id).Update("used_count", gorm.Expr("used_count + 1")).Error
}

func calculateDiscount(subtotal float64, discountType string, value float64, maxDiscount *float64) float64 {
	var discount float64
	switch discountType {
	case "percentage":
		discount = subtotal * (value / 100)
		if maxDiscount != nil {
			discount = math.Min(discount, *maxDiscount)
		}
	case "fixed":
		discount = math.Min(value, subtotal)
	}
	return math.Round(discount*100) / 100
}
