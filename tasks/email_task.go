package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
)

// 任务类型名称 (常量)
const TypeEmailDelivery = "email:delivery"

// EmailPayload 定义任务参数 (存进 Redis 的数据)
type EmailPayload struct {
	UserId  uint
	Subject string
}

// NewEmailDeliveryTask 创建任务的方法 (辅助函数)
// 相当于 Laravel Job 的构造函数
func NewEmailDeliveryTask(id uint, subject string) (*asynq.Task, error) {
	playload := EmailPayload{
		UserId:  id,
		Subject: subject,
	}
	playloadBytes, err := json.Marshal(playload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeEmailDelivery, playloadBytes), nil
}

// HandleEmailDeliveryTask 具体的处理逻辑
// 相当于 Laravel Job 的 handle() 方法
func HandleEmailDeliveryTask(ctx context.Context, t *asynq.Task) error {
	var p EmailPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("解析 Playload 失败：%v", err)
	}

	// --- 模拟耗时操作 ---
	log.Printf("📧 [开始] 给用户 ID:%d 发送邮件: %s", p.UserId, p.Subject)

	// 模拟耗时两秒
	time.Sleep(2 * time.Second)

	log.Printf("✅ [完成] 邮件发送成功！")

	return nil
}
