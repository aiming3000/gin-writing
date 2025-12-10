package middleware

import (
	"github.com/gin-gonic/gin"
	"gin-writing/common/utils"
	"gin-writing/common/response"
	"time"
)

//JWT token验证中间件
func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		var code int
		var data interface{}
		code = 200
		token := c.GetHeader("Authorization")
		if token == "" {
			code = 401
		} else {
			claims, err := utils.ParseToken(token)
			if err != nil {
				code = 401
			} else if time.Now().Unix() > claims.ExpiresAt.Unix() {
				code = 401
			}
		}
		if code != 200 {
			response.ErrorResponse(c, code, "Token验证失败")
			c.Abort()
			return
		}
		c.Next()
	}
}

//JWTAdmin token验证中间件
func JWTAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var code int
		var data interface{}
		token := c.GetHeader("Authorization")
		if token == "" {
			code = 401
		} else {
			claims, err := utils.ParseToken(token)
			if err != nil {
				code = 401
			} else if time.Now().Unix() > claims.ExpiresAt.Unix() {
				code = 401
			} else if claims.Authority == 0 {
				code = 403
			}
		}
		if code != 200 {
			response.ErrorResponse(c, code, "权限不足")
			c.Abort()
			return
		}
		c.Next()
	}
}