package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/lanyi1998/DNSlog-GO/internal/config"
	"net/http"
	"strings"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := RequestToken(c.Request.Header)
		_, ok := config.Config.User[token]
		if token == "" || !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": "401",
				"msg":  "Invalid token",
			})
			c.Abort()
			return
		}
		c.Set("token", token)
		c.Next()
	}
}
func RequestToken(header http.Header) string {
	if t := header.Get("token"); t != "" {
		return t
	}
	auth := header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}
