package user

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	CreateUser(user *User) error
	FindByEmail(email string) (*User, error)
	GetAll() ([]User, error)
	UpdateUser(user *User) error
	DeleteUser(user *User) error
	GetUserById(id uuid.UUID) (*User, error)
	CreateRefreshToken(token *RefreshToken) error
	FindRefreshTokenByHash(hash string) (*RefreshToken, error)
	RevokeRefreshToken(id uuid.UUID) error
	RevokeAllRefreshTokensForUser(userID uuid.UUID) error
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

func (r *Repository) CreateRefreshToken(token *RefreshToken) error {
	return r.DB.Create(token).Error
}

func (r *Repository) FindRefreshTokenByHash(hash string) (*RefreshToken, error) {
	var token RefreshToken
	if err := r.DB.Where("token_hash = ?", hash).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *Repository) RevokeRefreshToken(id uuid.UUID) error {
	return r.DB.Model(&RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", time.Now()).Error
}

func (r *Repository) RevokeAllRefreshTokensForUser(userID uuid.UUID) error {
	return r.DB.Model(&RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now()).Error
}
