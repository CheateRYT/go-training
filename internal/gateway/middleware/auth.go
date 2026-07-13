package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const IdentityIDKey = "identity_id"

type TokenValidator func(accessToken string) (identityID string, ok bool)

func Auth(validate TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
		id, ok := validate(token)
		if !ok || id == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set(IdentityIDKey, id)
		c.Next()
	}
}

func IdentityID(c *gin.Context) string {
	v, _ := c.Get(IdentityIDKey)
	s, _ := v.(string)
	return s
}
