package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"university-analytics/internal/utils"
)

const ContextUserKey = "user_claims"

func Middleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.JSONError(c, http.StatusUnauthorized, "unauthorized", "missing Authorization header")
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			utils.JSONError(c, http.StatusUnauthorized, "unauthorized", "invalid Authorization header")
			return
		}
		claims, err := ParseToken(secret, parts[1])
		if err != nil {
			utils.JSONError(c, http.StatusUnauthorized, "unauthorized", "invalid token")
			return
		}
		c.Set(ContextUserKey, claims)
		c.Next()
	}
}

func GetClaims(c *gin.Context) *Claims {
	v, ok := c.Get(ContextUserKey)
	if !ok {
		return nil
	}
	claims, _ := v.(*Claims)
	return claims
}
