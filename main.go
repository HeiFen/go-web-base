package main

import (
	"log"
	"my-go-api/common"
	"my-go-api/middleware"
	"my-go-api/models"
	"my-go-api/routes"
	"my-go-api/tasks"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/joho/godotenv"
)

func main() {
	// 1. 加载 .env 文件
	err := godotenv.Load()
	if err != nil {
		log.Println("注意: 未找到 .env 文件，将使用系统环境变量")
	}

	common.InitValidator()

	// 1. 初始化日志 (最先执行)
	common.InitLogger()
	defer common.Log.Sync()

	// 2. 初始化数据库
	db := common.InitDB()
	db.AutoMigrate(&models.User{})

	// 2. 初始化 Redis
	common.InitRedis()

	// 2. 初始化 queue
	common.InitQueue()
	defer common.QueueClient.Close()
	go runWorkerServer()

	// 3. 初始化gin
	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(middleware.CustomRecovery())

	// 4. 加载路由
	routes.SetupRoutes(r)

	// 5. 启动服务
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}
	r.Run(port)
}

// runWorkerServer 启动队列处理服务
func runWorkerServer() {
	// 配置 Redis 连接
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     "127.0.0.1:6379",
			Password: "123456",
		},
		asynq.Config{
			// 并发数：同时处理多少个任务
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	// 注册任务处理器
	mux := asynq.NewServeMux()
	// 绑定 任务类型 -> 处理函数
	mux.HandleFunc(tasks.TypeEmailDelivery, tasks.HandleEmailDeliveryTask)

	log.Println("👷 队列 Worker 已启动...")

	// Run 会阻塞，所以我们在 main 里用 go runWorkerServer() 调用
	if err := srv.Run(mux); err != nil {
		log.Fatalf("无法启动队列服务器: %v", err)
	}
}
