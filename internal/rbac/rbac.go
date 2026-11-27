package rbac

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"university-analytics/internal/auth"
	"university-analytics/internal/utils"
)

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		claims := auth.GetClaims(c)
		if claims == nil {
			utils.JSONError(c, http.StatusUnauthorized, "unauthorized", "missing token")
			return
		}
		if !allowed[claims.Role] {
			utils.JSONError(c, http.StatusForbidden, "forbidden", "insufficient role")
			return
		}
		c.Next()
	}
}
