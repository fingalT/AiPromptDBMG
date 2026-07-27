package config

import (
	"os"
	"path/filepath"

	"VibeRefine/model"

	"gopkg.in/yaml.v3"
)

var defaultConfig = model.Config{
	App: model.AppConfig{
		Language:       "zh-CN",
		AlwaysOnTop:    false,
		Hotkey:         "Win+Shift+V",
		MinimizeToTray: true,
		RefineMode:     "one-shot",
	},
	AI: model.AIConfig{
		Endpoint:    "http://localhost:1234",
		Model:       "unsloth/qwen3-vl-8b-instruct",
		Temperature: 0.3,
		MaxTokens:   2048,
	},
	DB: model.DBConfig{
		Path: "./vibe.db",
	},
}

// CommentedDefaultYAML 由 app.go 通过 //go:embed 注入，保持与项目根目录 config.yaml 完全一致
var CommentedDefaultYAML = ``

func getDefaultConfigPath() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "config.yaml")
}

// DefaultPath 返回默认配置文件路径
func DefaultPath() string {
	return getDefaultConfigPath()
}

func Load(path string) (*model.Config, error) {
	if path == "" {
		path = getDefaultConfigPath()
	}
	cfg := defaultConfig
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，创建带注释的默认配置
			if saveErr := writeCommentedConfig(path); saveErr != nil {
				return &cfg, nil
			}
			return &cfg, nil
		}
		return &cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return &cfg, err
	}
	return &cfg, nil
}

// Save 保存配置到文件（注意：yaml.Marshal 会丢失注释）
func Save(cfg *model.Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// writeCommentedConfig 写出带完整注释的默认配置文件
// 使用由 app.go 注入的 CommentedDefaultYAML（来自 //go:embed config.yaml）
func writeCommentedConfig(path string) error {
	content := CommentedDefaultYAML
	if content == "" {
		// fallback: 如果嵌入失败（如测试环境），用 yaml.Marshal 兜底
		data, _ := yaml.Marshal(defaultConfig)
		content = string(data)
	}
	return os.WriteFile(path, []byte(content), 0644)
}
