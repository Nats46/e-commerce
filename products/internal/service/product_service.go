package service

import (
	"errors"
	"products/internal/model"
	"products/internal/repository"

	"github.com/google/uuid"
)

type ProductService interface {
	Create(req *CreateProductRequest) (*model.Product, error)
	GetAll() ([]model.Product, error)
	GetByID(id uuid.UUID) (*model.Product, error)
	Update(id uuid.UUID, req *UpdateProductRequest) (*model.Product, error)
	Delete(id uuid.UUID) error
}

type Service struct {
	repo repository.RepositoryInterface
}

func NewProductService(repo repository.RepositoryInterface) ProductService {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(req *CreateProductRequest) (*model.Product, error) {
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	if req.Price <= 0 {
		return nil, errors.New("price must be greater than zero")
	}
	if req.Stock < 0 {
		return nil, errors.New("stock cannot be negative")
	}

	product := &model.Product{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *Service) GetAll() ([]model.Product, error) {
	return s.repo.GetAll()
}

func (s *Service) GetByID(id uuid.UUID) (*model.Product, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Update(id uuid.UUID, req *UpdateProductRequest) (*model.Product, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		if *req.Name == "" {
			return nil, errors.New("name cannot be empty")
		}
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		if *req.Price <= 0 {
			return nil, errors.New("price must be greater than zero")
		}
		product.Price = *req.Price
	}
	if req.Stock != nil {
		if *req.Stock < 0 {
			return nil, errors.New("stock cannot be negative")
		}
		product.Stock = *req.Stock
	}

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *Service) Delete(id uuid.UUID) error {
	// First check if product exists
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
