package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/kuohu233/alert-system/internal/auth"
	"github.com/kuohu233/alert-system/internal/model"
)

func Auth(tm *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				model.ErrorResponse(401, "missing or malformed authorization header"))
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := tm.Parse(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				model.ErrorResponse(401, "invalid or expired token"))
			return
		}

		c.Set("username", claims.Username)
		c.Next()
	}
}
