package common

import (
	"fmt"
	"my-go-api/config"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Config 全局配置变量
var Config config.Configuration

// InitConfig 初始化配置
func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	// 读取配置
	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Errorf("致命错误：无法读取配置文件: %s", err))
	}

	// 将配置映射到结构体
	if err := viper.Unmarshal(&Config); err != nil {
		panic(fmt.Errorf("无法将配置解析到结构体: %s", err))
	}

	// 监听配置文件变动 (热加载！)
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("检测到配置文件已修改:", e.Name)
		if err := viper.Unmarshal(&Config); err != nil {
			fmt.Println("配置文件更新解析失败:", err)
		}
	})

	fmt.Println("✅ 配置加载成功")
}
