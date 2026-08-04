package repository

import (
	"promotions/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	CreateCoupon(coupon *model.Coupon) error
	GetAllCoupons() ([]model.Coupon, error)
	GetCouponByID(id uuid.UUID) (*model.Coupon, error)
	GetCouponByCode(code string) (*model.Coupon, error)
	UpdateCoupon(coupon *model.Coupon) error
	DeleteCoupon(id uuid.UUID) error

	CreateCampaign(campaign *model.Campaign) error
	GetAllCampaigns() ([]model.Campaign, error)
	GetActiveCampaigns() ([]model.Campaign, error)
	GetCampaignByID(id uuid.UUID) (*model.Campaign, error)
	UpdateCampaign(campaign *model.Campaign) error
	DeleteCampaign(id uuid.UUID) error
}

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) RepositoryInterface {
	return &Repository{DB: db}
}

func (r *Repository) CreateCoupon(coupon *model.Coupon) error {
	return r.DB.Create(coupon).Error
}

func (r *Repository) GetAllCoupons() ([]model.Coupon, error) {
	var coupons []model.Coupon
	if err := r.DB.Order("created_at DESC").Find(&coupons).Error; err != nil {
		return nil, err
	}
	return coupons, nil
}

func (r *Repository) GetCouponByID(id uuid.UUID) (*model.Coupon, error) {
	var coupon model.Coupon
	if err := r.DB.First(&coupon, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *Repository) GetCouponByCode(code string) (*model.Coupon, error) {
	var coupon model.Coupon
	if err := r.DB.Where("code = ?", code).First(&coupon).Error; err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *Repository) UpdateCoupon(coupon *model.Coupon) error {
	return r.DB.Save(coupon).Error
}

func (r *Repository) DeleteCoupon(id uuid.UUID) error {
	return r.DB.Delete(&model.Coupon{}, "id = ?", id).Error
}

func (r *Repository) CreateCampaign(campaign *model.Campaign) error {
	return r.DB.Create(campaign).Error
}

func (r *Repository) GetAllCampaigns() ([]model.Campaign, error) {
	var campaigns []model.Campaign
	if err := r.DB.Order("created_at DESC").Find(&campaigns).Error; err != nil {
		return nil, err
	}
	return campaigns, nil
}

func (r *Repository) GetActiveCampaigns() ([]model.Campaign, error) {
	var campaigns []model.Campaign
	if err := r.DB.Where("is_active = ?", true).Order("created_at DESC").Find(&campaigns).Error; err != nil {
		return nil, err
	}
	return campaigns, nil
}

func (r *Repository) GetCampaignByID(id uuid.UUID) (*model.Campaign, error) {
	var campaign model.Campaign
	if err := r.DB.First(&campaign, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *Repository) UpdateCampaign(campaign *model.Campaign) error {
	return r.DB.Save(campaign).Error
}

func (r *Repository) DeleteCampaign(id uuid.UUID) error {
	return r.DB.Delete(&model.Campaign{}, "id = ?", id).Error
}
