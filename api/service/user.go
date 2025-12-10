package service

import (
	"gin-writing/common/utils"
	we "gin-writing/common/wechat"
	"gin-writing/model"
)

// UserLogin 用户登录逻辑
func UserLogin(code string) (*model.UserLoginResponse, error) {
	// 调用微信接口获取session
	wechatResp, err := we.GetWechatSession(code)
	if err != nil {
		return nil, err
	}

	// 查找用户是否存在
	var user model.User
	result := model.DB.Where("open_id = ?", wechatResp.OpenID).First(&user)

	// 如果用户不存在，则创建新用户
	if result.Error != nil {
		// 创建新用户
		user = model.User{
			OpenID: wechatResp.OpenID,
			// Nickname:  wechatResp.Nickname,
			// AvatarURL: wechatResp.AvatarURL,
		}

		// 保存到数据库
		if err := model.DB.Create(&user).Error; err != nil {
			return nil, err
		}
	}

	// 生成JWT Token
	token, err := utils.GenerateToken(user.ID, "", 0)
	if err != nil {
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
	// 检查用户是否已存在
	var user model.User
	result := model.DB.Where("open_id = ?", openID).First(&user)

	// 如果用户已存在，返回错误
	if result.Error == nil {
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
		return nil, err
	}

	return newUser, nil
}

// GetUserByID 根据ID获取用户信息逻辑
func GetUserByID(id uint) (*model.User, error) {
	var user model.User
	result := model.DB.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// CheckUserExists 检查用户是否存在
func CheckUserExists(openID string) (bool, error) {
	var user model.User
	result := model.DB.Where("open_id = ?", openID).First(&user)
	if result.Error != nil {
		// 如果是记录未找到错误，说明用户不存在
		if result.Error.Error() == "record not found" {
			return false, nil
		}
		// 其他错误返回错误信息
		return false, result.Error
	}
	// 用户存在
	return true, nil
}
