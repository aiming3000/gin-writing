package handle

import (
	"fmt"
	"gin-writing/api/service"
	"gin-writing/common/logger"
	response "gin-writing/common/response"
	"gin-writing/model"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CompositionCreate 创建作文
func CompositionCreate(c *gin.Context) {
	var req model.CompositionGenerateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("创建作文参数错误", zap.Error(err))
		logger.Debug("请求参数", zap.Any("request", req))
		response.ErrorResponse(c, 400, "参数错误")
		return
	}
	
	logger.Info("开始生成作文", 
		zap.String("prompt", req.Prompt),
		zap.String("requirements", req.Requirements),
		zap.Uint("user_id", req.UserID),
	)
	
	resp, err := service.GenerateEssay(c, req.Prompt, req.Requirements)
	if err != nil {
		logger.Error("作文生成失败", 
			zap.String("prompt", req.Prompt),
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "作文创建失败: "+err.Error())
		return
	}
	
	// 构造返回数据
	result := model.CompositionGenerateResponse{
		Title:   req.Prompt, // 使用提示词作为标题
		Content: resp,       // 使用生成的作文作为内容
	}
	
	logger.Info("作文生成成功", 
		zap.String("prompt", req.Prompt),
		zap.Uint("user_id", req.UserID),
	)
	
	response.SuccessResponse(c, result)
}

// CompositionEdit 作文修改
func CompositionEdit(c *gin.Context) {
	var req model.CompositionModifyContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("修改作文参数错误", zap.Error(err))
		response.ErrorResponse(c, 400, "参数错误")
		return
	}
	
	logger.Info("开始修改作文", 
		zap.Int("essay_length", len(req.Essay)),
		zap.String("feedback", req.Feedback),
		zap.Uint("user_id", req.UserID),
	)
	
	resp, err := service.ModifyEssay(c, req.Essay, req.Feedback)
	if err != nil {
		logger.Error("作文修改失败", 
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "修改作文失败: "+err.Error())
		return
	}
	
	// 构造返回数据
	result := model.CompositionModifyContentResponse{
		ModifiedEssay: resp,
	}
	
	logger.Info("作文修改成功", 
		zap.Uint("user_id", req.UserID),
	)
	
	response.SuccessResponse(c, result)
}

// CompositionReview 作文点评
func CompositionReview(c *gin.Context) {
	var req model.CompositionEvaluateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("作文点评参数错误", zap.Error(err))
		response.ErrorResponse(c, 400, "参数错误")
		return
	}
	
	logger.Info("开始点评作文", 
		zap.Int("essay_length", len(req.Essay)),
		zap.Uint("user_id", req.UserID),
	)
	
	resp, err := service.EvaluateEssay(c, req.Essay)
	if err != nil {
		logger.Error("作文点评失败", 
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "作文点评失败: "+err.Error())
		return
	}
	
	// 构造返回数据
	result := model.CompositionEvaluateResponse{
		Feedback: resp,
	}
	
	logger.Info("作文点评成功", 
		zap.Uint("user_id", req.UserID),
	)
	
	response.SuccessResponse(c, result)
}

// CompositionOutline 提取作文大纲
func CompositionOutline(c *gin.Context) {
	var req model.CompositionOutlineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("提取作文大纲参数错误", zap.Error(err))
		response.ErrorResponse(c, 400, "参数错误")
		return
	}
	
	logger.Info("开始提取作文大纲", 
		zap.Int("essay_length", len(req.Essay)),
		zap.Uint("user_id", req.UserID),
	)
	
	resp, err := service.ExtractOutline(c, req.Essay)
	if err != nil {
		logger.Error("提取作文大纲失败", 
			zap.Error(err),
		)
		response.ErrorResponse(c, 500, "提取作文大纲失败: "+err.Error())
		return
	}
	
	// 构造返回数据
	result := model.CompositionOutlineResponse{
		Outline: resp,
	}
	
	logger.Info("提取作文大纲成功", 
		zap.Uint("user_id", req.UserID),
	)
	
	response.SuccessResponse(c, result)
}