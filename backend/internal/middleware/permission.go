package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kubendorphin/midware-mgmt/internal/repository"
)

// RequireAdmin ensures the user has admin role
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin role required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequirePermission checks if user has the required permission
func RequirePermission(permissionCode string, userRepo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")

		// Admin has all permissions
		if role == "admin" {
			c.Next()
			return
		}

		userID := c.GetUint("user_id")
		hasPermission, err := userRepo.HasPermission(userID, permissionCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check permission"})
			c.Abort()
			return
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireOwnerOrPermission checks if user is the owner of a resource or has the required permission
func RequireOwnerOrPermission(ownerIDGetter func(*gin.Context) (uint, error), permissionCode string, userRepo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")

		// Admin has all permissions
		if role == "admin" {
			c.Next()
			return
		}

		userID := c.GetUint("user_id")

		// Check if user is the owner
		ownerID, err := ownerIDGetter(c)
		if err == nil && ownerID == userID {
			c.Next()
			return
		}

		// Check if user has the required permission
		hasPermission, err := userRepo.HasPermission(userID, permissionCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check permission"})
			c.Abort()
			return
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}
