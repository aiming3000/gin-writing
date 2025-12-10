package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	OpenID    string    `json:"open_id" gorm:"uniqueIndex;not null"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	Gender    int       `json:"gender"` // 0:未知 1:男 2:女
	Country   string    `json:"country"`
	Province  string    `json:"province"`
	City      string    `json:"city"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 后续添加代码
	Username string `json:"username" gorm:"uniqueIndex;not null;default:''"`
	Password string `json:"password" gorm:"not null;default:''"`
	Mobile   string `json:"mobile" gorm:"uniqueIndex;not null;default:''"`
	Email    string `json:"email" gorm:"not null;default:''"`
	Status   int    `json:"status" gorm:"not null;default:1"` // 0:禁用 1:启用
}

// UserInfoResponse 用户信息响应结构体
type UserInfoResponse struct {
	ID        uint   `json:"id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Gender    int    `json:"gender"`
	Country   string `json:"country"`
	Province  string `json:"province"`
	City      string `json:"city"`
}

// LoginRequest 登录请求结构体
type UserLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// LoginResponse 登录响应结构体
type UserLoginResponse struct {
	UserInfo UserInfoResponse `json:"user_info"`
	Token    string           `json:"token"`
}

// UpdateUserInfoRequest 更新用户信息请求结构体
type UpdateUserInfoRequest struct {
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Gender    int    `json:"gender"`
	Country   string `json:"country"`
	Province  string `json:"province"`
	City      string `json:"city"`
}
