package main

import (
	"fmt"
	"net/http"

	"gin-writing/admin/conf"
	"gin-writing/admin/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	conf.InitConfig()
	
	// 打印一些配置信息来验证
	fmt.Printf("App Mode: %s\n", conf.Config.Service.AppMode)
	fmt.Printf("HTTP Port: %d\n", conf.Config.Service.HttpPort)
	fmt.Printf("MySQL DB Name: %s\n", conf.Config.Mysql.DbName)
	
	// 演示如何使用配置工具
	fmt.Printf("MySQL Connection String: %s\n", utils.GetMysqlConnectionString())
	fmt.Printf("Redis Address: %s\n", utils.GetRedisAddress())
	
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello World",
			"appMode": conf.Config.Service.AppMode,
			"httpPort": conf.Config.Service.HttpPort,
		})
	})
	
	router.GET("/config", func(c *gin.Context) {
		c.JSON(http.StatusOK, conf.Config)
	})
	
	router.Run(fmt.Sprintf(":%d", conf.Config.Service.HttpPort))
}