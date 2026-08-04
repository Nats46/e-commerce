package repository

import (
	"products/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	Create(product *model.Product) error
	GetAll() ([]model.Product, error)
	GetByID(id uuid.UUID) (*model.Product, error)
	Update(product *model.Product) error
	Delete(id uuid.UUID) error
}

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) RepositoryInterface {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) Create(product *model.Product) error {
	return r.DB.Create(product).Error
}

func (r *Repository) GetAll() ([]model.Product, error) {
	var products []model.Product
	if err := r.DB.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *Repository) GetByID(id uuid.UUID) (*model.Product, error) {
	var product model.Product
	if err := r.DB.First(&product, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *Repository) Update(product *model.Product) error {
	return r.DB.Save(product).Error
}

func (r *Repository) Delete(id uuid.UUID) error {
	return r.DB.Delete(&model.Product{}, "id = ?", id).Error
}
