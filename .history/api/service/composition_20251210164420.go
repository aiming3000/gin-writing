package service

import (
	"context"
	"fmt"
	"gin-writing/api/conf"
	"gin-writing/api/utils/deepseek/agent"
	deepseek "gin-writing/api/utils/deepseek/client"
	"gin-writing/common/logger"

	"go.uber.org/zap"
)

var essayAgent *agent.EssayAgent

func Init() {
	// 初始化 DeepSeek 客户端
	logger.Info("Initializing DeepSeek client",
		zap.String("api_url", conf.DeepseekAPIURL),
		zap.String("model", conf.DeepseekModel),
	)
	
	// 检查必要配置是否存在
	if conf.DeepseekApikey == "" {
		logger.Error("DeepSeek API key is missing")
		return
	}
	
	if conf.DeepseekAPIURL == "" {
		logger.Error("DeepSeek API URL is missing")
		return
	}
	
	if conf.DeepseekModel == "" {
		logger.Error("DeepSeek model is missing")
		return
	}
	
	client := deepseek.NewClient(
		conf.DeepseekApikey,
		conf.DeepseekAPIURL,
		conf.DeepseekModel,
	)
	// Create essay agent
	essayAgent = agent.NewEssayAgent(client)
	
	logger.Info("DeepSeek client initialized successfully")
}

// generateEssay generates an essay based on the given theme and requirements
func GenerateEssay(ctx context.Context, theme string, requirements string) (string, error) {
	if essayAgent == nil {
		logger.Error("Essay agent is not initialized")
		return "", fmt.Errorf("essay agent is not initialized")
	}
	
	essay, err := essayAgent.GenerateEssay(ctx, theme, requirements)
	if err != nil {
		logger.Error("essayAgent.GenerateEssay failed",
			zap.String("theme", theme),
			zap.String("requirements", requirements),
			zap.Error(err),
		)
		return "", err
	}
	return essay, nil
}

func ModifyEssay(ctx context.Context, essay string, feedback string) (string, error) {
	if essayAgent == nil {
		logger.Error("Essay agent is not initialized")
		return "", fmt.Errorf("essay agent is not initialized")
	}
	
	modifiedEssay, err := essayAgent.ModifyEssay(ctx, essay, feedback)
	if err != nil {
		logger.Error("essayAgent.ModifyEssay failed",
			zap.String("essay", essay),
			zap.String("feedback", feedback),
			zap.Error(err),
		)
		return "", err
	}
	return modifiedEssay, nil
}

func EvaluateEssay(ctx context.Context, essay string) (string, error) {
	if essayAgent == nil {
		logger.Error("Essay agent is not initialized")
		return "", fmt.Errorf("essay agent is not initialized")
	}
	
	feedback, err := essayAgent.EvaluateEssay(ctx, essay)
	if err != nil {
		logger.Error("essayAgent.EvaluateEssay failed",
			zap.String("essay", essay),
			zap.Error(err),
		)
		return "", err
	}
	return feedback, nil
}

func ExtractOutline(ctx context.Context, essay string) (string, error) {
	if essayAgent == nil {
		logger.Error("Essay agent is not initialized")
		return "", fmt.Errorf("essay agent is not initialized")
	}
	
	outline, err := essayAgent.ExtractOutline(ctx, essay)
	if err != nil {
		logger.Error("essayAgent.ExtractOutline failed",
			zap.String("essay", essay),
			zap.Error(err),
		)
		return "", err
	}
	return outline, nil
}