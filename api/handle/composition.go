package handle

import (
	response "gin-writing/common/response"

	"github.com/gin-gonic/gin"
)

// CompositionCreate 创建作文
func CompositionCreate(c *gin.Context) {
	response.SuccessResponse(c, "CompositionCreate")
}

// CompositionEdit 作文修改
func CompositionEdit(c *gin.Context) {
	response.SuccessResponse(c, "CompositionEdit")
}

// CompositionReview 作文点评
func CompositionReview(c *gin.Context) {
	response.SuccessResponse(c, "CompositionReview")
}

// CompositionOutline 提取作文大纲
func CompositionOutline(c *gin.Context) {
	response.SuccessResponse(c, "CompositionOutline")
}
