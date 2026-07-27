package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"VibeRefine/model"
)

type Client struct {
	config *model.AIConfig
	http   *http.Client
}

func NewClient(cfg *model.AIConfig) *Client {
	return &Client{
		config: cfg,
		http:   &http.Client{},
	}
}

// ContentPart OpenAI 多模态消息内容单元
type ContentPart struct {
	Type     string        `json:"type"`
	Text     string        `json:"text,omitempty"`
	ImageURL *ImageURLPart `json:"image_url,omitempty"`
}

// ImageURLPart 图片 URL 内容
type ImageURLPart struct {
	URL string `json:"url"`
}

// VisionMessage 视觉模型消息（content 为数组）
type VisionMessage struct {
	Role    string        `json:"role"`
	Content []ContentPart `json:"content"`
}

// ChatRequest 普通文本聊天请求
type ChatRequest struct {
	Model       string              `json:"model"`
	Messages    []model.ChatMessage `json:"messages"`
	Temperature float64             `json:"temperature"`
	MaxTokens   int                 `json:"max_tokens,omitempty"`
	Stream      bool                `json:"stream"`
}

// VisionChatRequest 视觉模型聊天请求（content 支持多模态）
type VisionChatRequest struct {
	Model       string          `json:"model"`
	Messages    []VisionMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Stream      bool            `json:"stream"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Chat 发送文本聊天请求到 LM Studio
func (c *Client) Chat(messages []model.ChatMessage) (string, error) {
	req := ChatRequest{
		Model:       c.config.Model,
		Messages:    messages,
		Temperature: c.config.Temperature,
		MaxTokens:   c.config.MaxTokens,
		Stream:      false,
	}
	return c.doRequest(req)
}

// ChatVision 发送带图片的聊天请求（OpenAI 视觉 API 格式）
// imageBase64 是纯 Base64 字符串，不包含 "data:image/..." 前缀
func (c *Client) ChatVision(textPrompt string, imageBase64 string) (string, error) {
	// 自动检测图片格式
	imgFormat := "png"
	if len(imageBase64) > 0 {
		// 简单启发式判断格式
		prefix := imageBase64[:min(len(imageBase64), 30)]
		if len(prefix) >= 4 {
			switch {
			case prefix[0] == '/' && prefix[1] == '9' && prefix[2] == 'j':
				imgFormat = "jpeg"
			case prefix[0] == 'i' && prefix[1] == 'V' && prefix[2] == 'B':
				imgFormat = "png"
			case prefix[0] == 'U' && prefix[1] == 'E' && prefix[2] == 'F':
				imgFormat = "webp"
			}
		}
	}

	msg := VisionMessage{
		Role: "user",
		Content: []ContentPart{
			{Type: "text", Text: textPrompt},
			{
				Type: "image_url",
				ImageURL: &ImageURLPart{
					URL: "data:image/" + imgFormat + ";base64," + imageBase64,
				},
			},
		},
	}

	req := VisionChatRequest{
		Model:       c.config.Model,
		Messages:    []VisionMessage{msg},
		Temperature: c.config.Temperature,
		MaxTokens:   c.config.MaxTokens,
		Stream:      false,
	}

	body, _ := json.Marshal(req)
	url := strings.TrimRight(c.config.Endpoint, "/") + "/v1/chat/completions"

	resp, err := c.http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("AI 视觉请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("AI 视觉服务返回错误 (%d): %s", resp.StatusCode, string(respBody))
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("解析视觉响应失败: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("AI 视觉返回结果为空")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// doRequest 执行 HTTP 请求的公共逻辑
func (c *Client) doRequest(req interface{}) (string, error) {
	body, _ := json.Marshal(req)
	url := strings.TrimRight(c.config.Endpoint, "/") + "/v1/chat/completions"

	resp, err := c.http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("AI 请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("AI 服务返回错误 (%d): %s", resp.StatusCode, string(respBody))
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("AI 返回结果为空")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// CheckConnection 检测 LM Studio 连接状态
func (c *Client) CheckConnection() error {
	url := strings.TrimRight(c.config.Endpoint, "/") + "/v1/models"
	resp, err := c.http.Get(url)
	if err != nil {
		return fmt.Errorf("无法连接到 LM Studio: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("LM Studio 返回状态码: %d", resp.StatusCode)
	}
	return nil
}
