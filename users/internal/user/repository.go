package user

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	CreateUser(user *User) error
	FindByEmail(email string) (*User, error)
	GetAll() ([]User, error)
	Login(req LoginRequest) (*User,error)
	UpdateUser(user *User) error
	DeleteUser(user *User) error
	GetUserById(id uuid.UUID) (*User, error)
}

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) RepositoryInterface {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) CreateUser(user *User) error {
	return r.DB.Create(user).Error
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	var user User
	if err := r.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetAll() ([]User, error) {
	var users []User
	if err := r.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *Repository) UpdateUser(user *User) error {
	return r.DB.Save(user).Error
}

func (r *Repository) DeleteUser(user *User) error {
	return r.DB.Delete(user).Error
}

func (r *Repository) GetUserById(id uuid.UUID) (*User, error) {
	var user User
	if err := r.DB.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) Login(req LoginRequest) (*User,error) {
	var user User
	if err := r.DB.Table("user").Where("email = ?", req.Email).Where("password = ?",req.Password).First(&user).Error; err != nil {
		return nil,err
	}
	return &user,nil
}
