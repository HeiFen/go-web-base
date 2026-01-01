package routes

import (
	"my-go-api/controllers"
	"my-go-api/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 负责注册所有的路由
// 这相当于 Laravel 的 routes/api.php
func SetupRoutes(r *gin.Engine) {
	// 全局中间件
	r.Use(middleware.Cors())

	// 公开路由组
	authGroup := r.Group("/api/auth")
	{
		authGroup.POST("/register", controllers.Register)
		authGroup.POST("/login", controllers.Login)
	}

	// 受保护路由组 (使用中间件)
	protectedGroup := r.Group("/api/user")
	protectedGroup.Use(middleware.AuthMiddleware())
	{
		protectedGroup.GET("/profile", controllers.Info)        // 获取详情
		protectedGroup.GET("/list", controllers.GetUsers)       // 列表（分页）
		protectedGroup.PUT("update", controllers.UpdateUser)    // 更新
		protectedGroup.DELETE("delete", controllers.DeleteUser) // 删除
	}
}
