package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/local-room-booking/user-service/internal/auth"
)

const claimsContextKey = "claims"

func authenticate(manager *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}

		claims, err := manager.ParseAccessToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid access token"})
			return
		}
		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func requireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := c.MustGet(claimsContextKey).(*auth.Claims)
		if !ok || !hasRole(claims.Roles, roles) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		}
		c.Next()
	}
}

func hasRole(current, required []string) bool {
	for _, have := range current {
		for _, need := range required {
			if have == need {
				return true
			}
		}
	}
	return false
}
