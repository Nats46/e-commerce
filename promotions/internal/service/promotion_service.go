package service

import (
	"errors"
	"math"
	"promotions/internal/model"
	"promotions/internal/repository"
	"time"

	"github.com/google/uuid"
)

type PromotionServiceInterface interface {
	CreateCoupon(req *CreateCouponRequest) (*model.Coupon, error)
	GetAllCoupons() ([]model.Coupon, error)
	GetCouponByCode(code string) (*model.Coupon, error)
	GetCouponByID(id uuid.UUID) (*model.Coupon, error)
	UpdateCoupon(id uuid.UUID, req *UpdateCouponRequest) (*model.Coupon, error)
	DeleteCoupon(id uuid.UUID) error
	ValidateCoupon(code string, subtotal float64) (*DiscountResult, error)

	CreateCampaign(req *CreateCampaignRequest) (*model.Campaign, error)
	GetAllCampaigns() ([]model.Campaign, error)
	GetActiveCampaigns() ([]model.Campaign, error)
	GetCampaignByID(id uuid.UUID) (*model.Campaign, error)
	UpdateCampaign(id uuid.UUID, req *UpdateCampaignRequest) (*model.Campaign, error)
	DeleteCampaign(id uuid.UUID) error

	CalculateDiscount(subtotal float64, couponCode *string) (*DiscountResult, error)
}

type Service struct {
	repo repository.RepositoryInterface
}

func NewPromotionService(repo repository.RepositoryInterface) PromotionServiceInterface {
	return &Service{repo: repo}
}

func (s *Service) CreateCoupon(req *CreateCouponRequest) (*model.Coupon, error) {
	startsAt, err := time.Parse(time.RFC3339, req.StartsAt)
	if err != nil {
		return nil, errors.New("invalid starts_at format, use RFC3339")
	}
	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		return nil, errors.New("invalid expires_at format, use RFC3339")
	}
	if !expiresAt.After(startsAt) {
		return nil, errors.New("expires_at must be after starts_at")
	}

	coupon := &model.Coupon{
		ID:               uuid.New(),
		Code:             req.Code,
		DiscountType:     req.DiscountType,
		DiscountValue:    req.DiscountValue,
		MinOrderAmount:   req.MinOrderAmount,
		MaxDiscountAmount: req.MaxDiscountAmount,
		UsageLimit:       req.UsageLimit,
		StartsAt:         startsAt,
		ExpiresAt:        expiresAt,
		IsActive:         true,
	}

	if err := s.repo.CreateCoupon(coupon); err != nil {
		return nil, err
	}
	return coupon, nil
}

func (s *Service) GetAllCoupons() ([]model.Coupon, error) {
	return s.repo.GetAllCoupons()
}

func (s *Service) GetCouponByCode(code string) (*model.Coupon, error) {
	return s.repo.GetCouponByCode(code)
}

func (s *Service) GetCouponByID(id uuid.UUID) (*model.Coupon, error) {
	return s.repo.GetCouponByID(id)
}

func (s *Service) UpdateCoupon(id uuid.UUID, req *UpdateCouponRequest) (*model.Coupon, error) {
	coupon, err := s.repo.GetCouponByID(id)
	if err != nil {
		return nil, err
	}

	if req.Code != nil {
		coupon.Code = *req.Code
	}
	if req.DiscountType != nil {
		coupon.DiscountType = *req.DiscountType
	}
	if req.DiscountValue != nil {
		coupon.DiscountValue = *req.DiscountValue
	}
	if req.MinOrderAmount != nil {
		coupon.MinOrderAmount = *req.MinOrderAmount
	}
	if req.MaxDiscountAmount != nil {
		coupon.MaxDiscountAmount = req.MaxDiscountAmount
	}
	if req.UsageLimit != nil {
		coupon.UsageLimit = *req.UsageLimit
	}
	if req.StartsAt != nil {
		startsAt, err := time.Parse(time.RFC3339, *req.StartsAt)
		if err != nil {
			return nil, errors.New("invalid starts_at format, use RFC3339")
		}
		coupon.StartsAt = startsAt
	}
	if req.ExpiresAt != nil {
		expiresAt, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return nil, errors.New("invalid expires_at format, use RFC3339")
		}
		coupon.ExpiresAt = expiresAt
	}
	if req.IsActive != nil {
		coupon.IsActive = *req.IsActive
	}

	if !coupon.ExpiresAt.After(coupon.StartsAt) {
		return nil, errors.New("expires_at must be after starts_at")
	}

	if err := s.repo.UpdateCoupon(coupon); err != nil {
		return nil, err
	}
	return coupon, nil
}

func (s *Service) DeleteCoupon(id uuid.UUID) error {
	_, err := s.repo.GetCouponByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteCoupon(id)
}

func (s *Service) ValidateCoupon(code string, subtotal float64) (*DiscountResult, error) {
	coupon, err := s.repo.GetCouponByCode(code)
	if err != nil {
		return &DiscountResult{
			Applicable:  false,
			Description: "invalid coupon code",
		}, nil
	}

	if !coupon.IsActive {
		return &DiscountResult{
			Applicable:  false,
			Description: "coupon is not active",
		}, nil
	}

	now := time.Now()
	if now.Before(coupon.StartsAt) {
		return &DiscountResult{
			Applicable:  false,
			Description: "coupon is not yet active",
		}, nil
	}
	if now.After(coupon.ExpiresAt) {
		return &DiscountResult{
			Applicable:  false,
			Description: "coupon has expired",
		}, nil
	}

	if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
		return &DiscountResult{
			Applicable:  false,
			Description: "coupon usage limit reached",
		}, nil
	}

	if subtotal < coupon.MinOrderAmount {
		return &DiscountResult{
			Applicable:  false,
			Description: "order amount does not meet coupon minimum",
		}, nil
	}

	amount := calculateDiscount(subtotal, coupon.DiscountType, coupon.DiscountValue, coupon.MaxDiscountAmount)
	codeCopy := code

	return &DiscountResult{
		Applicable:  true,
		Code:        &codeCopy,
		Type:        coupon.DiscountType,
		Value:       coupon.DiscountValue,
		Amount:      amount,
		Description: "coupon applied",
	}, nil
}

func (s *Service) CreateCampaign(req *CreateCampaignRequest) (*model.Campaign, error) {
	startsAt, err := time.Parse(time.RFC3339, req.StartsAt)
	if err != nil {
		return nil, errors.New("invalid starts_at format, use RFC3339")
	}
	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		return nil, errors.New("invalid expires_at format, use RFC3339")
	}
	if !expiresAt.After(startsAt) {
		return nil, errors.New("expires_at must be after starts_at")
	}

	campaign := &model.Campaign{
		ID:               uuid.New(),
		Name:             req.Name,
		Description:      req.Description,
		DiscountType:     req.DiscountType,
		DiscountValue:    req.DiscountValue,
		MinOrderAmount:   req.MinOrderAmount,
		MaxDiscountAmount: req.MaxDiscountAmount,
		StartsAt:         startsAt,
		ExpiresAt:        expiresAt,
		IsActive:         true,
	}

	if err := s.repo.CreateCampaign(campaign); err != nil {
		return nil, err
	}
	return campaign, nil
}

func (s *Service) GetAllCampaigns() ([]model.Campaign, error) {
	return s.repo.GetAllCampaigns()
}

func (s *Service) GetActiveCampaigns() ([]model.Campaign, error) {
	return s.repo.GetActiveCampaigns()
}

func (s *Service) GetCampaignByID(id uuid.UUID) (*model.Campaign, error) {
	return s.repo.GetCampaignByID(id)
}

func (s *Service) UpdateCampaign(id uuid.UUID, req *UpdateCampaignRequest) (*model.Campaign, error) {
	campaign, err := s.repo.GetCampaignByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		campaign.Name = *req.Name
	}
	if req.Description != nil {
		campaign.Description = *req.Description
	}
	if req.DiscountType != nil {
		campaign.DiscountType = *req.DiscountType
	}
	if req.DiscountValue != nil {
		campaign.DiscountValue = *req.DiscountValue
	}
	if req.MinOrderAmount != nil {
		campaign.MinOrderAmount = *req.MinOrderAmount
	}
	if req.MaxDiscountAmount != nil {
		campaign.MaxDiscountAmount = req.MaxDiscountAmount
	}
	if req.StartsAt != nil {
		startsAt, err := time.Parse(time.RFC3339, *req.StartsAt)
		if err != nil {
			return nil, errors.New("invalid starts_at format, use RFC3339")
		}
		campaign.StartsAt = startsAt
	}
	if req.ExpiresAt != nil {
		expiresAt, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return nil, errors.New("invalid expires_at format, use RFC3339")
		}
		campaign.ExpiresAt = expiresAt
	}
	if req.IsActive != nil {
		campaign.IsActive = *req.IsActive
	}

	if !campaign.ExpiresAt.After(campaign.StartsAt) {
		return nil, errors.New("expires_at must be after starts_at")
	}

	if err := s.repo.UpdateCampaign(campaign); err != nil {
		return nil, err
	}
	return campaign, nil
}

func (s *Service) DeleteCampaign(id uuid.UUID) error {
	_, err := s.repo.GetCampaignByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteCampaign(id)
}

func (s *Service) CalculateDiscount(subtotal float64, couponCode *string) (*DiscountResult, error) {
	if couponCode != nil && *couponCode != "" {
		result, err := s.ValidateCoupon(*couponCode, subtotal)
		if err != nil {
			return nil, err
		}
		if result.Applicable {
			return result, nil
		}
	}

	campaigns, err := s.repo.GetActiveCampaigns()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var bestMatch *model.Campaign
	for i := range campaigns {
		c := &campaigns[i]
		if now.Before(c.StartsAt) || now.After(c.ExpiresAt) {
			continue
		}
		if subtotal < c.MinOrderAmount {
			continue
		}
		if bestMatch == nil || c.DiscountValue > bestMatch.DiscountValue {
			bestMatch = c
		}
	}

	if bestMatch != nil {
		amount := calculateDiscount(subtotal, bestMatch.DiscountType, bestMatch.DiscountValue, bestMatch.MaxDiscountAmount)
		return &DiscountResult{
			Applicable:  true,
			Type:        bestMatch.DiscountType,
			Value:       bestMatch.DiscountValue,
			Amount:      amount,
			Description: "campaign applied: " + bestMatch.Name,
		}, nil
	}

	return &DiscountResult{
		Applicable:  false,
		Description: "no applicable discounts",
	}, nil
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
