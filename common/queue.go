package common

import (
	"log"

	"github.com/hibiken/asynq"
)

// QueueClient 全局队列客户端 (用来投递任务)
var QueueClient *asynq.Client

// InitQueue 初始化队列客户端
func InitQueue() {
	QueueClient = asynq.NewClient(asynq.RedisClientOpt{
		Addr:     "127.0.0.1:6379",
		Password: "123456",
	})
	log.Println("🚀 队列客户端初始化成功！")
}
