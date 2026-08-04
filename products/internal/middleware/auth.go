package middleware

import (
	"net/http"
	"strings"
	"products/database"
	"products/internal/utilities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AuthMiddleware verifies the access token on every request:
// valid signature (HS256 only), not expired, then exposes the
// user id to handlers via c.Get("userID").
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or malformed authorization header"})
			return
		}

		claims, err := utilities.ParseAccessToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}

// RequireAdminOrSales verifies if the authenticated user has
// either is_admin = true or is_sales = true in the database.
func RequireAdminOrSales() gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, exists := c.Get("userID")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid user ID format"})
			return
		}

		var user struct {
			IsSales bool `gorm:"column:is_sales"`
			IsAdmin bool `gorm:"column:is_admin"`
		}

		if err := database.DB.Table("users").Select("is_sales", "is_admin").Where("id = ?", userID).First(&user).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		if !user.IsAdmin && !user.IsSales {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied: require admin or sales role"})
			return
		}

		c.Next()
	}
}
