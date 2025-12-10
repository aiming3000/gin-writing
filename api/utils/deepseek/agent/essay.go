package agent

import (
	"context"
	"fmt"

	deepseek "gin-writing/api/utils/deepseek/client"
)

// EssayAgent represents an agent for essay-related tasks
type EssayAgent struct {
	client *deepseek.Client
}

// NewEssayAgent creates a new essay agent
func NewEssayAgent(client *deepseek.Client) *EssayAgent {
	return &EssayAgent{
		client: client,
	}
}

// GenerateEssay generates a new essay based on the given prompt and requirements
func (a *EssayAgent) GenerateEssay(ctx context.Context, prompt string, requirements string) (string, error) {
	messages := []deepseek.Message{
		{
			Role:    "system",
			Content: "你是一位专业的作文生成助手。根据用户提供的主题和要求，生成一篇结构清晰、内容丰富、语言流畅的作文。",
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("主题：%s\n要求：%s", prompt, requirements),
		},
	}

	return a.client.ChatCompletion(ctx, messages)
}

// ModifyEssay modifies an existing essay based on the given feedback
func (a *EssayAgent) ModifyEssay(ctx context.Context, essay string, feedback string) (string, error) {
	messages := []deepseek.Message{
		{
			Role:    "system",
			Content: "你是一位专业的作文修改助手。根据用户提供的作文和修改意见，对作文进行修改，保持原意的同时提升质量。",
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("作文内容：%s\n修改意见：%s", essay, feedback),
		},
	}

	return a.client.ChatCompletion(ctx, messages)
}

// EvaluateEssay evaluates an existing essay and provides feedback
func (a *EssayAgent) EvaluateEssay(ctx context.Context, essay string) (string, error) {
	messages := []deepseek.Message{
		{
			Role:    "system",
			Content: "你是一位专业的作文点评专家。对用户提供的作文进行全面点评，包括优点、不足和改进建议。",
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("请点评以下作文：%s", essay),
		},
	}

	return a.client.ChatCompletion(ctx, messages)
}

// ExtractOutline extracts an outline from an existing essay
func (a *EssayAgent) ExtractOutline(ctx context.Context, essay string) (string, error) {
	messages := []deepseek.Message{
		{
			Role:    "system",
			Content: "你是一位专业的文本分析助手。请从用户提供的作文中提取出清晰的大纲结构。",
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("请从以下作文中提取大纲：%s", essay),
		},
	}

	return a.client.ChatCompletion(ctx, messages)
}
