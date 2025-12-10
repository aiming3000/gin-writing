package model

import (
	"gin-writing/common/utils"
	"github.com/jinzhu/gorm"
)

type Admin struct {
	gorm.Model
	UserName       string
	PasswordDigest string
	Avatar         string `gorm:"size:1000"`
	Authority      int    `gorm:"default:0"` // 0:普通用户 1:管理员
}

// SetPassword 设置密码并加密
func (admin *Admin) SetPassword(password string) error {
	hashedPassword, err := utils.HashAndSalt(password)
	if err != nil {
		return err
	}
	admin.PasswordDigest = hashedPassword
	return nil
}

// CheckPassword 验证密码
func (admin *Admin) CheckPassword(password string) bool {
	err := utils.ComparePasswords(admin.PasswordDigest, password)
	return err == nil
}