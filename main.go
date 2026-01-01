package main

import (
	"log"
	"my-go-api/common"
	"my-go-api/models"
	"my-go-api/routes"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. 加载 .env 文件
	err := godotenv.Load()
	if err != nil {
		log.Println("注意: 未找到 .env 文件，将使用系统环境变量")
	}

	// 2. 初始化数据库
	db := common.InitDB()
	db.AutoMigrate(&models.User{})

	// 2. 初始化 Redis
	common.InitRedis()

	// 3. 初始化gin
	r := gin.Default()

	// 4. 加载路由
	routes.SetupRoutes(r)

	// 5. 启动服务
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}
	r.Run(port)
}
