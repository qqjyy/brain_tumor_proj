package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthRequired 身份验证中间件
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取用户ID
		userID := c.GetHeader("X-User-ID")

		// 如果 Header 为空，直接拦截并返回 401
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "未授权，请先登录",
			})
			c.Abort() // 停止执行后续逻辑
			return
		}

		// 将 userID 存入上下文，方便后续 Handler 获取
		c.Set("userID", userID)
		c.Next()
	}
}
