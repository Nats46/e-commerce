package utilities

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)


func IsEmpty (val *string) bool{
	if val == nil || *val == "" {
		return true
	}
	return false
}

func EncryptPassword(password string) string {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	hashBytes := hasher.Sum(nil)

	encryptedPassword := hex.EncodeToString(hashBytes)

	return encryptedPassword
}

type CustomClaims struct {
    UserID string `json:"uid"`
    jwt.RegisteredClaims
}

func GenerateToken(id uuid.UUID) (string, error) {
    claims := &CustomClaims{
        UserID: id.String(),
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
            Issuer:    "my-app",
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte("secret-key"))
}
