package common

import (
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Log 全局日志变量
var Log *zap.Logger

// InitLogger 初始化日志
func InitLogger() {
	// 1. 配置日志切割 (Lumberjack)
	writeSyncer := getLogWriter()

	// 2. 配置日志编码 (JSON 格式，更适合机器读)
	encoder := getEncoder()

	// 3. 创建 Core (同时输出到控制台和文件)
	// NewTee 可以把多个 Core 合并，这里我们把文件输出和控制台输出合并
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, writeSyncer, zapcore.DebugLevel),                // 文件
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zapcore.DebugLevel), // 控制台
	)

	// 4. 创建 Logger
	// AddCaller: 记录日志产生的文件和行号
	Log = zap.New(core, zap.AddCaller())

	// 替换全局的 zap 实例 (可选，方便在其他地方用 zap.L() 调用)
	zap.ReplaceGlobals(Log)
}

// getEncoder 设置日志格式
func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	// 修改时间格式为 2006-01-02 15:04:05 (默认是秒级时间戳，不好看)
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	// 日志级别大写 (INFO, ERROR)
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	// 使用 JSON 格式
	return zapcore.NewJSONEncoder(encoderConfig)
	// 如果你想用普通文本格式，用这个:
	// return zapcore.NewConsoleEncoder(encoderConfig)
}

// getLogWriter 设置日志写入方式 (Lumberjack)
func getLogWriter() zapcore.WriteSyncer {
	fileName := time.Now().Format("2006-01-02")

	lumberJackLogger := &lumberjack.Logger{
		Filename:   fmt.Sprintf("./logs/%v.log", fileName), // 日志文件位置
		MaxSize:    10,                                     // 单个文件最大尺寸 (MB)
		MaxBackups: 5,                                      // 最多保留几个旧文件
		MaxAge:     30,                                     // 最多保留多少天
		Compress:   false,                                  // 是否压缩
	}
	return zapcore.AddSync(lumberJackLogger)
}
