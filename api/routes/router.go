package routes

import (
	"gin-writing/api/handle"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()
	//在这里添加路由
	//例如：r.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
	api := r.Group("/api")
	{
		api.GET("ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
		// 用户操作
		api.POST("user/login", handle.UserLogin)

		api.POST("user/register", func(c *gin.Context) { c.JSON(200, gin.H{"message": "UserRegister"}) })

		api.GET("user/info/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "GetUserByID"}) })

		// 作文操作
		api.POST("composition/create", handle.CompositionCreate)
		api.POST("composition/edit", handle.CompositionEdit)
		api.POST("composition/review", handle.CompositionReview)
		api.POST("composition/outline", handle.CompositionOutline)

	}

	return r
}
