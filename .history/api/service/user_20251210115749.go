package service

import (
	"gin-writing/common/logger"
	"gin-writing/common/utils"
	"gin-writing/model"
	we "gin-writing/api/utils/wechat"

	"go.uber.org/zap"
)

// UserLogin 用户登录逻辑
func UserLogin(code string) (*model.UserLoginResponse, error) {
	// 调用微信接口获取session
	wechatResp, err := we.GetWechatSession(code)
	if err != nil {
		logger.Error("WeChat session retrieval failed", 
			zap.String("code", code),
			zap.Error(err),
		)
		return nil, err
	}

	// 查找用户是否存在
	var user model.User
	result := model.DB.Where("open_id = ?", wechatResp.OpenID).First(&user)
	
	// 如果用户不存在，则创建新用户
	if result.Error != nil {
		logger.Info("User not found, creating new user", 
			zap.String("open_id", wechatResp.OpenID),
		)
		
		// 创建新用户
		user = model.User{
			OpenID: wechatResp.OpenID,
		}
		
		// 保存到数据库
		if err := model.DB.Create(&user).Error; err != nil {
			logger.Error("User creation failed", 
				zap.String("open_id", wechatResp.OpenID),
				zap.Error(err),
			)
			return nil, err
		}
		
		logger.Info("User created successfully", 
			zap.Uint("user_id", user.ID),
			zap.String("open_id", wechatResp.OpenID),
		)
	} else {
		logger.Info("User login successful", 
			zap.Uint("user_id", user.ID),
			zap.String("open_id", wechatResp.OpenID),
		)
	}
	
	// 生成JWT Token
	token, err := utils.GenerateToken(user.ID, "", 0)
	if err != nil {
		logger.Error("JWT token generation failed", 
			zap.Uint("user_id", user.ID),
			zap.Error(err),
		)
		return nil, err
	}
	
	// 构建响应
	userInfo := model.UserInfoResponse{
		ID:        user.ID,
		Nickname:  user.Nickname,
		AvatarURL: user.AvatarURL,
		Gender:    user.Gender,
		Country:   user.Country,
		Province:  user.Province,
		City:      user.City,
	}
	
	resp := &model.UserLoginResponse{
		UserInfo: userInfo,
		Token:    token,
	}

	return resp, nil
}

// UserRegister 用户注册逻辑
func UserRegister(openID, nickname, avatarURL string, gender int, country, province, city, language string) (*model.User, error) {
	logger.Info("User registration started", 
		zap.String("open_id", openID),
	)
	
	// 检查用户是否已存在
	var user model.User
	result := model.DB.Where("open_id = ?", openID).First(&user)
	
	// 如果用户已存在，返回错误
	if result.Error == nil {
		logger.Warn("User already exists", 
			zap.String("open_id", openID),
		)
		return nil, nil // 用户已存在
	}
	
	// 创建新用户
	newUser := &model.User{
		OpenID:    openID,
		Nickname:  nickname,
		AvatarURL: avatarURL,
		Gender:    gender,
		Country:   country,
		Province:  province,
		City:      city,
		Language:  language,
	}
	
	// 保存到数据库
	if err := model.DB.Create(newUser).Error; err != nil {
		logger.Error("User registration failed", 
			zap.String("open_id", openID),
			zap.Error(err),
		)
		return nil, err
	}
	
	logger.Info("User registered successfully", 
		zap.Uint("user_id", newUser.ID),
		zap.String("open_id", openID),
	)
	
	return newUser, nil
}

// GetUserByID 根据ID获取用户信息逻辑
func GetUserByID(id uint) (*model.User, error) {
	logger.Debug("Getting user by ID", 
		zap.Uint("user_id", id),
	)
	
	var user model.User
	result := model.DB.First(&user, id)
	if result.Error != nil {
		logger.Warn("User not found", 
			zap.Uint("user_id", id),
			zap.Error(result.Error),
		)
		return nil, result.Error
	}
	
	logger.Debug("User found", 
		zap.Uint("user_id", user.ID),
	)
	
	return &user, nil
}

// CheckUserExists 检查用户是否存在
func CheckUserExists(openID string) (bool, error) {
	logger.Debug("Checking if user exists", 
		zap.String("open_id", openID),
	)
	
	var user model.User
	result := model.DB.Where("open_id = ?", openID).First(&user)
	if result.Error != nil {
		// 如果是记录未找到错误，说明用户不存在
		if result.Error.Error() == "record not found" {
			logger.Debug("User does not exist", 
				zap.String("open_id", openID),
			)
			return false, nil
		}
		// 其他错误返回错误信息
		logger.Error("Database query error", 
			zap.String("open_id", openID),
			zap.Error(result.Error),
		)
		return false, result.Error
	}
	
	// 用户存在
	logger.Debug("User exists", 
		zap.Uint("user_id", user.ID),
		zap.String("open_id", openID),
	)
	
	return true, nil
}