package middleware

import (
	"net/http"
	"strings"

	"github.com/angel/vapt-management-system/internal/dto"
	jwtpkg "github.com/angel/vapt-management-system/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func JWTAuth(jwtManager *jwtpkg.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")
		if authorization == "" || !strings.HasPrefix(authorization, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.APIResponse{Success: false, Message: "missing or invalid token", Error: gin.H{"token": "required"}})
			return
		}

		tokenString := strings.TrimPrefix(authorization, "Bearer ")
		tokenString = strings.TrimSpace(tokenString)
		claims, err := jwtManager.Parse(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.APIResponse{Success: false, Message: "invalid token", Error: gin.H{"token": "invalid"}})
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("user_role")
		if role == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.APIResponse{Success: false, Message: "unauthorized"})
			return
		}
		for _, allowed := range roles {
			if role.(string) == allowed {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, dto.APIResponse{Success: false, Message: "forbidden"})
	}
}
