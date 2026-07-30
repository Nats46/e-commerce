package user

import (
	"github.com/google/uuid"
)

type User struct {
	Id        uuid.UUID `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	IsSales   bool      `json:"is_sales"`
	IsAdmin   bool      `json:"is_admin"`
}
