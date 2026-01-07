package common

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

// Rdb 全局 Redis 客户端变量
var Rdb *redis.Client

// Ctx 全局 Context (Redis 操作需要)
var Ctx = context.Background()

// InitRedis 初始化连接
func InitRedis() {
	c := Config.Redis
	Rdb = redis.NewClient(&redis.Options{
		Addr:     c.Addr,
		Password: c.Password, // no password set
		DB:       c.Db,       // use default DB
	})

	// 测试链接
	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("Redis 链接失败：", err)
	}
	log.Println("✅ Redis 链接成功")
}
