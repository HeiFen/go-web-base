package middleware

import (
	"my-go-api/common/response"
	"my-go-api/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取 Authorization Header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, response.AuthError)
			c.Abort()
			return
		}

		// 2. 格式通常是 "Bearer <token>"，我们需要去掉前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.Fail(c, response.AuthError)
			c.Abort()
			return
		}

		// 3. 解析token
		userId, err := utils.ParseToken(parts[1])
		if err != nil {
			response.Fail(c, response.AuthError)
			c.Abort()
			return
		}

		// 4. 将用户 ID 存入上下文，供后续 Controller 使用
		c.Set("userId", uint(userId))

		c.Next()
	}
}
