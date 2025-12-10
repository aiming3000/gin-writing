package handle

import (
	"gin-writing/api/service"
	"gin-writing/model"

	response "gin-writing/common/response"

	"github.com/gin-gonic/gin"
)

// UserLogin 用户登录
func UserLogin(c *gin.Context) {
	var req model.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, 400, "参数错误")
		return
	}

	resp, err := service.UserLogin(req.Code)
	if err != nil {
		response.ErrorResponse(c, 500, "登录失败")
		return
	}

	response.SuccessResponse(c, resp)

}

// UserRegister 用户注册
func UserRegister(c *gin.Context) {

}

// GetUserByID 根据ID获取用户信息
func GetUserByID(c *gin.Context) {

}
