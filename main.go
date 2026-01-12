package main

import (
	"context"
	"fmt"
	"log"
	"my-go-api/common"
	"my-go-api/middleware"
	"my-go-api/models"
	"my-go-api/routes"
	"my-go-api/tasks"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
)

func main() {
	// 1. 基础设施初始化
	initialize()

	// 2. 启动队列 Worker
	worker := startWorker()

	// 3. 启动 HTTP 服务
	r := setupRouter()
	srv := startHttpServer(r)

	// 4. 阻塞等待退出信号 (优雅关机)
	waitForShutdown(srv, worker)
}

// initialize 统一初始化所有基础设施
func initialize() {
	common.InitConfig()
	common.InitLogger()
	common.InitValidator()
	common.InitRedis()
	common.InitQueue() // 初始化客户端

	// 数据库初始化与迁移
	db := common.InitDB()
	db.AutoMigrate(&models.User{})
}

// setupRouter 初始化 Gin 引擎与路由
func setupRouter() *gin.Engine {
	gin.SetMode(common.Config.Server.Mode)
	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(middleware.CustomRecovery())

	routes.SetupRoutes(r)
	return r
}

// startWorker 启动异步任务消费者
func startWorker() *asynq.Server {
	// 配置 Worker
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     common.Config.Redis.Addr,
			Password: common.Config.Redis.Password,
		},
		asynq.Config{
			Concurrency: 10,
			Queues:      map[string]int{"critical": 6, "default": 3, "low": 1},
		},
	)

	// 注册任务处理器
	mux := asynq.NewServeMux()
	mux.HandleFunc(tasks.TypeEmailDelivery, tasks.HandleEmailDeliveryTask)

	// 非阻塞启动
	if err := srv.Start(mux); err != nil {
		panic(fmt.Errorf("队列启动失败：%w", err))
	}
	log.Println("👷 队列 Worker 已启动...")
	return srv
}

// startHttpServer 启动 HTTP 服务器
func startHttpServer(r *gin.Engine) *http.Server {
	port := fmt.Sprintf(":%d", common.Config.Server.Port)
	srv := &http.Server{
		Addr:    port,
		Handler: r,
	}

	go func() {
		log.Printf("🚀 HTTP 服务启动成功，监听端口 %v\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务启动失败: %s\n", err)
		}
	}()
	return srv
}

// waitForShutdown 监听信号并执行优雅关闭
func waitForShutdown(srv *http.Server, worker *asynq.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // 阻塞在此，直到收到信号
	log.Println("正在关闭服务...")

	// 1. 关闭 HTTP
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("HTTP 服务强制关闭:", err)
	}
	log.Println("HTTP 服务已安全停止")

	// 2. 关闭 Worker
	worker.Shutdown()
	log.Println("队列 Worker 已安全停止")

	// 3. 别忘了关闭 Log 和 Redis/Queue 的客户端连接
	common.Log.Sync()
	common.QueueClient.Close()

	log.Println("✅ 服务完全退出")
}
