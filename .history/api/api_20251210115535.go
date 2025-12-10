package main

import (
	"gin-writing/api/conf"
	"gin-writing/api/routes"
	"gin-writing/common/logger"
	"go.uber.org/zap"
)

func main() {
	conf.Init()
	
	// 初始化日志系统
	logger.InitLogger(conf.LogPath, conf.LogLevel)
	logger.Info("API service started", 
		zap.String("app_mode", conf.AppMode),
		zap.String("http_port", conf.HttpPort),
	)
	
	r := routes.NewRouter()
	r.Run(conf.HttpPort)
}