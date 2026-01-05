package middleware

import (
	"my-go-api/common"
	"net/http"
	"net/http/httputil"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CustomRecovery 自定义恢复中间件，使用 Zap 记录 panic
func CustomRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 获取详细的请求信息（方便调试）
				httpRequest, _ := httputil.DumpRequest(c.Request, false)

				// 记录错误日志 (Error 级别)
				common.Log.Error("[Recovery] panic recovered",
					zap.Any("error", err),
					zap.String("request", string(httpRequest)),
					zap.String("stack", string(debug.Stack())),
				)

				// 返回 500 状态码
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "server error",
				})
			}
		}()
		c.Next()
	}
}
