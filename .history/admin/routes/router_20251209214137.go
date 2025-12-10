package routes

import (
	"gin-writing/admin/handle"

	"github.com/gin-gonic/gin"
)

// 路由配置
func NewRouter() *gin.Engine {
	r := gin.Default()

	//在这里添加路由
	//例如：r.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
	r.GET("/", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Welcome to Gin Writing API"}) })
	
	// 管理员相关路由
	admin := r.Group("/admin")
	{
		admin.POST("/register", handle.AdminRegister)
		admin.POST("/login", handle.AdminLogin)
	}

	return r
}