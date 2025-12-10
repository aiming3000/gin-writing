package main

import (
	"fmt"

	"gin-writing/admin/conf"
	"gin-writing/admin/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置和数据库
	conf.InitConfig()
	
	// 打印一些配置信息来验证
	fmt.Printf("App Mode: %s\n", conf.Config.Service.AppMode)
	fmt.Printf("HTTP Port: %d\n", conf.Config.Service.HttpPort)
	fmt.Printf("MySQL DB Name: %s\n", conf.Config.Mysql.DbName)
	
	// 初始化路由
	r := routes.NewRouter()
	
	// 启动服务
	r.Run(fmt.Sprintf(":%d", conf.Config.Service.HttpPort))
}