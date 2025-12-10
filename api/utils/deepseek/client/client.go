package client

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-resty/resty/v2"
)

// Message represents a message in the chat completion request
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionRequest represents a request to the DeepSeek chat completion API
type ChatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	TopP        float64   `json:"top_p,omitempty"`
}

// Choice represents a single completion choice in the response
type Choice struct {
	Index   int     `json:"index"`
	Message Message `json:"message"`
}

// ChatCompletionResponse represents a response from the DeepSeek chat completion API
type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Choices []Choice `json:"choices"`
}

// Client represents a DeepSeek API client
type Client struct {
	apiKey string
	apiURL string
	model  string
	client *resty.Client
}

// NewClient creates a new DeepSeek API client
func NewClient(apiKey, apiURL, model string) *Client {
	return &Client{
		apiKey: apiKey,
		apiURL: apiURL,
		model:  model,
		client: resty.New(),
	}
}

// ChatCompletion sends a chat completion request to the DeepSeek API
func (c *Client) ChatCompletion(ctx context.Context, messages []Message, opts ...func(*ChatCompletionRequest)) (string, error) {
	// 检查必要参数
	if c.apiKey == "" {
		return "", fmt.Errorf("deepseek API key is empty")
	}
	
	if c.apiURL == "" {
		return "", fmt.Errorf("deepseek API URL is empty")
	}
	
	if c.model == "" {
		return "", fmt.Errorf("deepseek model is empty")
	}
	
	req := &ChatCompletionRequest{
		Model:       c.model,
		Messages:    messages,
		MaxTokens:   1000,
		Temperature: 0.7,
		TopP:        0.9,
	}

	// Apply options
	for _, opt := range opts {
		opt(req)
	}

	// Prepare the request
	response, err := c.client.R().
		SetContext(ctx).
		SetHeader("Authorization", fmt.Sprintf("Bearer %s", c.apiKey)).
		SetHeader("Content-Type", "application/json").
		SetBody(req).
		Post(c.apiURL)

	if err != nil {
		return "", fmt.Errorf("deepseek API request failed: %w", err)
	}

	// Check response status
	if response.StatusCode() != 200 {
		return "", fmt.Errorf("deepseek API returned non-200 status: %d, body: %s",
			response.StatusCode(), response.String())
	}

	// Parse the response
	var completionResponse ChatCompletionResponse
	if err := json.Unmarshal(response.Body(), &completionResponse); err != nil {
		return "", fmt.Errorf("failed to parse deepseek API response: %w", err)
	}

	// Return the first choice's message content
	if len(completionResponse.Choices) > 0 {
		return completionResponse.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("no choices returned from deepseek API")
}