package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"VibeRefine/internal/ai"
	"VibeRefine/internal/clipboard"
	"VibeRefine/internal/config"
	"VibeRefine/internal/db"
	"VibeRefine/internal/prompt"
	"VibeRefine/model"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed config.yaml
var configTemplateYAML string

type App struct {
	ctx            context.Context
	cfg            *model.Config
	cfgPath        string
	db             *db.DB
	aiCli          *ai.Client
	pendingContent string // QA 模式：暂存第一次调用时的完整内容（含 OCR）
	pendingOCRText string // QA 模式：暂存 OCR 原样文字，供 RefineWithQA 构建最终输出
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 将嵌入的 config.yaml 注入到 config 包，确保首次自动生成时内容与项目模板完全一致
	config.CommentedDefaultYAML = configTemplateYAML

	// 加载配置
	a.cfgPath = config.DefaultPath()
	cfg, err := config.Load("")
	if err != nil {
		log.Printf("加载配置失败: %v, 使用默认配置", err)
		cfg, _ = config.Load("")
	}
	a.cfg = cfg

	// 初始化数据库
	database, err := db.New(cfg.DB.Path)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	a.db = database

	// 初始化 AI 客户端
	a.aiCli = ai.NewClient(&cfg.AI)

	// 启动时应用置顶设置
	runtime.WindowSetAlwaysOnTop(a.ctx, cfg.App.AlwaysOnTop)
}

func (a *App) shutdown(ctx context.Context) {
	// 关闭数据库
	if a.db != nil {
		a.db.Close()
	}
	// 保存当前配置到文件（确保 config.yaml 中的最新设置不丢失）
	if a.cfg != nil {
		if err := config.Save(a.cfg, a.cfgPath); err != nil {
			log.Printf("保存配置失败: %v", err)
		}
	}
}

// ========== 前端可调用方法 ==========

// GetConfig 获取当前配置
func (a *App) GetConfig() *model.Config {
	return a.cfg
}

// CheckConnection 检测 LM Studio 连接
func (a *App) CheckConnection() map[string]interface{} {
	err := a.aiCli.CheckConnection()
	result := map[string]interface{}{
		"connected": err == nil,
	}
	if err != nil {
		result["error"] = err.Error()
	}
	return result
}

// processImageIfNeeded 如果有图片，逐一 OCR 提取文字
// 返回：全部 OCR 文字拼接（以换行分隔）、是否处理过图片、错误
func (a *App) processImageIfNeeded(imageBase64s []string) (ocrConcat string, hasImage bool, err error) {
	if len(imageBase64s) == 0 {
		return "", false, nil
	}

	var texts []string
	for i, b64 := range imageBase64s {
		t, e := prompt.OCRFromImage(a.aiCli, b64)
		if e != nil {
			return "", false, fmt.Errorf("第%d张图片文字识别失败: %w", i+1, e)
		}
		texts = append(texts, t)
	}

	concat := ""
	for _, t := range texts {
		if concat != "" {
			concat += "\n\n"
		}
		concat += t
	}
	return concat, true, nil
}

// RefinePrompt 优化提示词
func (a *App) RefinePrompt(req model.RefineRequest) (*model.RefineResponse, error) {
	if req.Mode == "" {
		req.Mode = a.cfg.App.RefineMode
	}

	// 逐个 OCR 所有图片
	ocrConcat, hasImage, err := a.processImageIfNeeded(req.ImageBase64s)
	if err != nil {
		return nil, err
	}
	_ = hasImage

	resp := &model.RefineResponse{}

	if req.Mode == "qa" {
		// QA 模式：先发送原始 prompt 给 AI
		aiResponse, err := prompt.Refine(a.aiCli, req.RawInput)
		if err != nil {
			return nil, fmt.Errorf("AI 检查失败: %w", err)
		}

		// 暂存原始 prompt 和 OCR 文字，供 RefineWithQA 使用
		a.pendingContent = req.RawInput
		a.pendingOCRText = ocrConcat

		// 将 AI 返回的文本作为追问，由用户继续补充
		resp.Questions = []model.QAItem{{Question: aiResponse}}
		return resp, nil
	}

	// 一次性模式：直接发送原始 prompt 给 AI
	aiResponse, err := prompt.Refine(a.aiCli, req.RawInput)
	if err != nil {
		return nil, fmt.Errorf("AI 优化失败: %w", err)
	}

	// 按 AI_rule 格式构建最终输出
	refined := prompt.BuildFinalOutput(ocrConcat, aiResponse)
	resp.Refined = refined

	// 自动保存到历史记录（保存原始输入，不保存图片）
	a.saveToHistory(req.RawInput, refined, &resp.HistoryID)
	return resp, nil
}

// RefineWithQA 用户回答完追问后生成最终结果
func (a *App) RefineWithQA(rawInput string, qas []model.QAItem) (*model.RefineResponse, error) {
	// 使用暂存的完整内容（含 OCR），如果没有则用 rawInput 兜底
	content := a.pendingContent
	if content == "" {
		content = rawInput
	}
	ocrText := a.pendingOCRText
	a.pendingContent = "" // 使用后清除
	a.pendingOCRText = "" // 使用后清除

	refined, err := prompt.RefineWithQA(a.aiCli, content, qas)
	if err != nil {
		return nil, fmt.Errorf("生成优化结果失败: %w", err)
	}

	// 按 AI_rule 格式构建最终输出
	refined = prompt.BuildFinalOutput(ocrText, refined)

	resp := &model.RefineResponse{Refined: refined}
	a.saveToHistory(rawInput, refined, &resp.HistoryID)
	return resp, nil
}

// CopyToClipboard 复制到剪贴板
func (a *App) CopyToClipboard(text string) error {
	return clipboard.WriteText(text)
}

// ========== 历史记录接口 ==========

func (a *App) GetHistory(page, pageSize int) (map[string]interface{}, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	records, err := a.db.ListRecords(pageSize, offset)
	if err != nil {
		return nil, err
	}
	total, _ := a.db.Count()
	return map[string]interface{}{
		"records": records,
		"total":   total,
		"page":    page,
	}, nil
}

func (a *App) SearchHistory(keyword string, page, pageSize int) (map[string]interface{}, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	records, err := a.db.SearchRecords(keyword, pageSize, offset)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"records": records,
	}, nil
}

func (a *App) DeleteHistory(ids []string) error {
	return a.db.DeleteRecords(ids)
}

func (a *App) ClearAllHistory() error {
	return a.db.ClearAll()
}

func (a *App) ExportHistory() (string, error) {
	records, err := a.db.ExportAll()
	if err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *App) ImportHistory(jsonData string) (int, error) {
	var records []model.HistoryRecord
	if err := json.Unmarshal([]byte(jsonData), &records); err != nil {
		return 0, fmt.Errorf("解析 JSON 失败: %w", err)
	}
	return a.db.ImportRecords(records)
}

func (a *App) UpdateHistoryTags(id, tags string) error {
	return a.db.UpdateTags(id, tags)
}

func (a *App) GetRecordDetail(id string) (*model.HistoryRecord, error) {
	return a.db.GetRecord(id)
}

// UpdateRefineMode 保存优化模式到配置文件
func (a *App) UpdateRefineMode(mode string) error {
	if mode != "one-shot" && mode != "qa" {
		return fmt.Errorf("无效的模式: %s", mode)
	}
	a.cfg.App.RefineMode = mode
	return config.Save(a.cfg, a.cfgPath)
}

// UpdateAlwaysOnTop 保存置顶状态到配置文件
func (a *App) UpdateAlwaysOnTop(v bool) error {
	a.cfg.App.AlwaysOnTop = v
	return config.Save(a.cfg, a.cfgPath)
}

// ========== 辅助方法 ==========

func (a *App) saveToHistory(rawInput, refined string, historyID *string) {
	record := &model.HistoryRecord{
		ID:        uuid.New().String(),
		RawInput:  rawInput,
		Refined:   refined,
		ModelUsed: a.cfg.AI.Model,
		CreatedAt: time.Now(),
	}
	if err := a.db.SaveRecord(record); err != nil {
		log.Printf("保存历史记录失败: %v", err)
	}
	*historyID = record.ID
}
