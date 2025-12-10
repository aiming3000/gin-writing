package handle

import (
	utils "gin-writing/common/utils"
	response "gin-writing/common/response"
	"gin-writing/model"
	"gin-writing/common/logger"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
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
		logger.Error("Admin login binding error", 
			zap.String("username", req.UserName),
			zap.Error(err),
		)
		response.ErrorResponse(c, 400, "参数错误")
		return
	}

	// 查询用户
	var admin model.Admin
	if err := model.DB.Where("user_name = ?", req.UserName).First(&admin).Error; err != nil {
		logger.Warn("Admin login user not found", 
			zap.String("username", req.UserName),
		)
		response.ErrorResponse(c, 400, "用户名或密码错误")
		return
	}

	// 验证密码
	if !admin.CheckPassword(req.Password) {
		logger.Warn("Admin login password incorrect", 
			zap.String("username", req.UserName),
		)
		response.ErrorResponse(c, 400, "用户名或密码错误")
		return
	}

	// 生成JWT Token
	token, err := utils.GenerateToken(admin.ID, admin.UserName, admin.Authority)
	if err != nil {
		logger.Error("Admin login token generation failed", 
			zap.Uint("admin_id", admin.ID),
			zap.String("username", admin.UserName),
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "生成Token失败")
		return
	}

	logger.Info("Admin login successful", 
		zap.Uint("admin_id", admin.ID),
		zap.String("username", admin.UserName),
	)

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
		logger.Error("Admin register binding error", 
			zap.Error(err),
		)
		response.ErrorResponse(c, 400, "参数错误")
		return
	}

	// 检查用户名是否已存在
	var admin model.Admin
	if err := model.DB.Where("user_name = ?", req.UserName).First(&admin).Error; err == nil {
		logger.Warn("Admin register username already exists", 
			zap.String("username", req.UserName),
		)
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
		logger.Error("Admin register password encryption failed", 
			zap.String("username", req.UserName),
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "密码加密失败")
		return
	}

	// 保存到数据库
	if err := model.DB.Create(&newAdmin).Error; err != nil {
		logger.Error("Admin register database save failed", 
			zap.String("username", req.UserName),
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "注册失败")
		return
	}

	// 生成JWT Token
	token, err := utils.GenerateToken(newAdmin.ID, newAdmin.UserName, newAdmin.Authority)
	if err != nil {
		logger.Error("Admin register token generation failed", 
			zap.Uint("admin_id", newAdmin.ID),
			zap.String("username", newAdmin.UserName),
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "生成Token失败")
		return
	}

	logger.Info("Admin register successful", 
		zap.Uint("admin_id", newAdmin.ID),
		zap.String("username", newAdmin.UserName),
	)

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

// GetAdminInfo 获取管理员详情
func GetAdminInfo(c *gin.Context) {
	// 从上下文中获取当前用户信息
	auth := c.Request.Header.Get("Authorization")
	claims, err := utils.ParseToken(auth)
	if err != nil {
		logger.Warn("Get admin info token parse failed", 
			zap.Error(err),
		)
		response.ErrorResponse(c, 401, "Token解析失败")
		return
	}

	// 查询用户信息
	var admin model.Admin
	if err := model.DB.First(&admin, claims.ID).Error; err != nil {
		logger.Warn("Get admin info user not found", 
			zap.Uint("admin_id", claims.ID),
			zap.Error(err),
		)
		response.ErrorResponse(c, 404, "用户不存在")
		return
	}

	logger.Info("Get admin info successful", 
		zap.Uint("admin_id", admin.ID),
		zap.String("username", admin.UserName),
	)

	// 返回用户信息（不包含密码）
	response.SuccessResponse(c, gin.H{
		"id":        admin.ID,
		"username":  admin.UserName,
		"authority": admin.Authority,
		"avatar":    admin.Avatar,
		"createdAt": admin.CreatedAt,
	})
}

// GetAdminByID 根据ID获取管理员详情
func GetAdminByID(c *gin.Context) {
	// 获取路径参数
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Warn("Get admin by ID invalid ID", 
			zap.String("id", idStr),
			zap.Error(err),
		)
		response.ErrorResponse(c, 400, "无效的用户ID")
		return
	}

	// 查询用户信息
	var admin model.Admin
	if err := model.DB.First(&admin, id).Error; err != nil {
		logger.Warn("Get admin by ID user not found", 
			zap.Int("admin_id", id),
			zap.Error(err),
		)
		response.ErrorResponse(c, 404, "用户不存在")
		return
	}

	logger.Info("Get admin by ID successful", 
		zap.Int("admin_id", id),
		zap.String("username", admin.UserName),
	)

	// 返回用户信息（不包含密码）
	response.SuccessResponse(c, gin.H{
		"id":        admin.ID,
		"username":  admin.UserName,
		"authority": admin.Authority,
		"avatar":    admin.Avatar,
		"createdAt": admin.CreatedAt,
	})
}