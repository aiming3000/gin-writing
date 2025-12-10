package main

import (
	"fmt"
	"net/http"

	"gin-writing/admin/conf"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	conf.InitConfig()
	
	// 打印一些配置信息来验证
	fmt.Printf("App Mode: %s\n", conf.Config.Service.AppMode)
	fmt.Printf("HTTP Port: %d\n", conf.Config.Service.HttpPort)
	fmt.Printf("MySQL DB Name: %s\n", conf.Config.Mysql.DbName)
	
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello World")
	})
	router.Run(fmt.Sprintf(":%d", conf.Config.Service.HttpPort))
}