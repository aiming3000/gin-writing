package wechat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// WechatLoginResponse 微信登录返回结果
type WechatLoginResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid,omitempty"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// WechatUserInfo 微信用户信息
type WechatUserInfo struct {
	OpenID    string `json:"openId"`
	NickName  string `json:"nickName"`
	Gender    int    `json:"gender"`
	City      string `json:"city"`
	Province  string `json:"province"`
	Country   string `json:"country"`
	AvatarURL string `json:"avatarUrl"`
	Language  string `json:"language"`
}

// WechatConfig 微信配置结构体
type WechatConfig struct {
	AppID     string
	AppSecret string
}

var wechatConfig *WechatConfig

// InitWechat 初始化微信配置
func InitWechat(appID, appSecret string) {
	wechatConfig = &WechatConfig{
		AppID:     appID,
		AppSecret: appSecret,
	}
}

// GetWechatSession 根据code获取微信会话信息
func GetWechatSession(code string) (*WechatLoginResponse, error) {
	if wechatConfig == nil {
		return nil, fmt.Errorf("wechat config not initialized")
	}
	
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		wechatConfig.AppID,
		wechatConfig.AppSecret,
		code)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var wechatResp WechatLoginResponse
	err = json.Unmarshal(body, &wechatResp)
	if err != nil {
		return nil, err
	}

	if wechatResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat login error: %s", wechatResp.ErrMsg)
	}

	return &wechatResp, nil
}

// GetWechatAccessToken 获取微信全局访问令牌
func GetWechatAccessToken() (string, error) {
	if wechatConfig == nil {
		return "", fmt.Errorf("wechat config not initialized")
	}
	
	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		wechatConfig.AppID,
		wechatConfig.AppSecret)
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	err = json.Unmarshal(body, &tokenResp)
	if err != nil {
		return "", err
	}
	if tokenResp.ErrCode != 0 {
		return "", fmt.Errorf("wechat get access token error: %s", tokenResp.ErrMsg)
	}
	return tokenResp.AccessToken, nil
}

// GetWechatUserInfo 获取微信用户信息
func GetWechatUserInfo(accessToken, openID string) (*WechatUserInfo, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/userinfo?access_token=%s&openid=%s&lang=zh_CN", accessToken, openID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var userInfo WechatUserInfo
	err = json.Unmarshal(body, &userInfo)
	if err != nil {
		return nil, err
	}
	return &userInfo, nil
}

// GetWechatUserPhoneNumber 获取微信用户手机号
func GetWechatUserPhoneNumber(accessToken, code string) (*WechatUserInfo, error) {
	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s", accessToken)
	payload := map[string]string{
		"code": code,
	}
	payloadBytes, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", io.NopCloser(bytes.NewReader(payloadBytes)))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var phoneResp WechatUserInfo
	err = json.Unmarshal(body, &phoneResp)
	if err != nil {
		return nil, err
	}
	return &phoneResp, nil
}

// GenerateToken 生成用户token（简单实现，实际项目中应使用JWT等更安全的方式）
func GenerateToken(openID string) string {
	// 这里只是一个示例，实际项目中应该使用JWT或其他安全的token生成方式
	return fmt.Sprintf("token_%s_%d", openID, len(openID))
}