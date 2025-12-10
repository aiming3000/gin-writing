package main

import (
	"gin-writing/api/conf"
	"gin-writing/api/routes"
	"gin-writing/api/service"
	"gin-writing/common/logger"
	"gin-writing/common/wechat"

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
	
	// 初始化微信配置
	wechat.InitWechat(conf.WechatAppID, conf.WechatAppSecret)
	logger.Info("WeChat initialized",
		zap.String("app_id", conf.WechatAppID),
	)
	
	// 初始化作文服务
	service.Init()
	logger.Info("Composition service initialized")
	
	r := routes.NewRouter()
	r.Run(conf.HttpPort)
}