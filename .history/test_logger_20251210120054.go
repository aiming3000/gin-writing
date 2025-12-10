package main

import (
	"gin-writing/common/logger"
	"go.uber.org/zap"
)

func main() {
	// 初始化日志系统
	logger.InitLogger("./logs/test.log", "debug")
	
	// 测试不同级别的日志
	logger.Debug("This is a debug message")
	logger.Info("This is an info message", zap.String("key", "value"))
	logger.Warn("This is a warning message", zap.Int("count", 42))
	logger.Error("This is an error message", zap.Error(nil))
	
	// 同步日志
	logger.Sync()
}