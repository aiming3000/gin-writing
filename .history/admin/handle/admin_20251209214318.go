package handle

import (
	utils "gin-writing/common/utils"
	response "gin-writing/common/response"
	"gin-writing/model"

	"github.com/gin-gonic/gin"
)

// AdminLoginReq 登录请求参数
type AdminLoginReq struct {
	UserName string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminRegisterReq 注册请求参数
type AdminRegisterReq struct {
	UserName string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6,max=20"`
}

// AdminLogin 管理员登录
func AdminLogin(c *gin.Context) {
	var req AdminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, 400, "参数错误")
		return
	}

	// 查询用户
	var admin model.Admin
	if err := model.DB.Where("user_name = ?", req.UserName).First(&admin).Error; err != nil {
		response.ErrorResponse(c, 400, "用户名或密码错误")
		return
	}

	// 验证密码
	if !admin.CheckPassword(req.Password) {
		response.ErrorResponse(c, 400, "用户名或密码错误")
		return
	}

	// 生成JWT Token
	token, err := utils.GenerateToken(admin.ID, admin.UserName, admin.Authority)
	if err != nil {
		response.ErrorResponse(c, 500, "生成Token失败")
		return
	}

	// 返回Token
	response.SuccessResponse(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":        admin.ID,
			"username":  admin.UserName,
			"authority": admin.Authority,
		},
	})
}

// AdminRegister 管理员注册
func AdminRegister(c *gin.Context) {
	var req AdminRegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, 400, "参数错误")
		return
	}

	// 检查用户名是否已存在
	var admin model.Admin
	if err := model.DB.Where("user_name = ?", req.UserName).First(&admin).Error; err == nil {
		response.ErrorResponse(c, 400, "用户名已存在")
		return
	}

	// 创建新用户
	newAdmin := model.Admin{
		UserName:  req.UserName,
		Authority: 1, // 默认为管理员
	}

	// 设置密码
	if err := newAdmin.SetPassword(req.Password); err != nil {
		response.ErrorResponse(c, 500, "密码加密失败")
		return
	}

	// 保存到数据库
	if err := model.DB.Create(&newAdmin).Error; err != nil {
		response.ErrorResponse(c, 500, "注册失败")
		return
	}

	// 生成JWT Token
	token, err := utils.GenerateToken(newAdmin.ID, newAdmin.UserName, newAdmin.Authority)
	if err != nil {
		response.ErrorResponse(c, 500, "生成Token失败")
		return
	}

	// 返回Token
	response.SuccessResponse(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":        newAdmin.ID,
			"username":  newAdmin.UserName,
			"authority": newAdmin.Authority,
		},
	})
}