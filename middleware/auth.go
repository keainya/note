package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// AuthRequired 要求登录态的中间件，未登录返回 401
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")
		if userID == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 2001,
				"msg":  "未登录",
				"data": nil,
			})
			return
		}
		c.Set("user_id", userID)
		c.Set("username", session.Get("username"))
		c.Next()
	}
}
