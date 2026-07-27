package model

import "time"

// HistoryRecord 历史记录
type HistoryRecord struct {
	ID        string    `json:"id"`
	RawInput  string    `json:"raw_input"`
	Refined   string    `json:"refined"`
	ModelUsed string    `json:"model_used"`
	CreatedAt time.Time `json:"created_at"`
	Tags      string    `json:"tags"`
}

// QAItem AI追问与用户回答
type QAItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// RefineRequest 优化请求（从前端传入）
type RefineRequest struct {
	RawInput     string   `json:"raw_input"`
	Mode         string   `json:"mode"`          // "one-shot" | "qa"
	ImageBase64s []string `json:"image_base64s"` // 粘贴的图片 Base64 列表（不含 data:image 前缀）
}

// RefineResponse 优化响应（返回给前端）
type RefineResponse struct {
	Refined   string   `json:"refined"`
	Questions []QAItem `json:"questions,omitempty"`  // Q&A 模式下的追问列表
	HistoryID string   `json:"history_id,omitempty"` // 保存后的历史记录 ID
}

// Config 应用配置
type Config struct {
	App AppConfig `yaml:"app"`
	AI  AIConfig  `yaml:"ai"`
	DB  DBConfig  `yaml:"database"`
}

type AppConfig struct {
	Language       string `yaml:"language"`
	AlwaysOnTop    bool   `yaml:"always_on_top"`
	Hotkey         string `yaml:"hotkey"`
	MinimizeToTray bool   `yaml:"minimize_to_tray"`
	RefineMode     string `yaml:"prompt_refine_mode"`
}

type AIConfig struct {
	Endpoint    string  `yaml:"endpoint"`
	Model       string  `yaml:"model"`
	Temperature float64 `yaml:"temperature"`
	MaxTokens   int     `yaml:"max_tokens"`
}

type DBConfig struct {
	Path string `yaml:"path"`
}

// ChatMessage OpenAI 兼容消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
