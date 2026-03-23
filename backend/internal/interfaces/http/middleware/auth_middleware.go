package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"zynkro-backend/internal/application/services"
)

const AuthClaimsKey = "authClaims"

func RequireAuth(tokenManager services.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawAuth := strings.TrimSpace(c.GetHeader("Authorization"))
		if rawAuth == "" || !strings.HasPrefix(rawAuth, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(rawAuth, "Bearer ")
		claims, err := tokenManager.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set(AuthClaimsKey, claims)
		c.Next()
	}
}
