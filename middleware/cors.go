package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Cors() gin.HandlerFunc {
	config := cors.DefaultConfig()
	// 允许所有来源 (生产环境建议改为具体的域名，如 "https://your-frontend.com")
	config.AllowAllOrigins = true

	// 允许的 Header
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}

	// 暴露的 Header (比如前端需要读取 Authorization 头)
	config.ExposeHeaders = []string{"Content-Length", "Authorization"}

	// 预检请求缓存时间 (减少 OPTIONS 请求次数)
	config.MaxAge = 12 * time.Hour

	return cors.New(config)
}
