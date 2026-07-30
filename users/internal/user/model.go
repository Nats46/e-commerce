package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id       uuid.UUID `json:"id" gorm:"primaryKey"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Password string    `json:"-"`
	IsSales  bool      `json:"is_sales"`
	IsAdmin  bool      `json:"is_admin"`
}

// RefreshToken stores only the SHA-256 hash of an opaque refresh token,
// never the token itself. Access tokens are stateless and never stored.
type RefreshToken struct {
	Id        uuid.UUID  `json:"id" gorm:"primaryKey"`
	UserId    uuid.UUID  `json:"user_id" gorm:"index"`
	TokenHash string     `json:"-" gorm:"uniqueIndex"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
