package prompt

import (
	"fmt"
	"strings"

	"VibeRefine/model"
)

// rulePrompt 角色设定 + 转述优化规则，AI 直接输出优化后的提示词文本
const rulePrompt = `你是一个IT资深从业者，能把"%s"转述成语义准确、格式规范、无冗余内容的提示词，消除其中的逻辑错误和矛盾。直接输出转述后的提示词本身，不要任何前缀、标题或额外说明。`

// ruleFinalPrompt 用户补充信息后，生成最终优化结果
const ruleFinalPrompt = `你是一个IT资深从业者，能把"%s"转述成语义准确、格式规范、无冗余内容的提示词，消除其中的逻辑错误和矛盾。直接输出转述后的提示词本身，不要任何前缀、标题或额外说明。`

const ocrPrompt = `请仔细识别这张图片中的所有文字内容，包括代码、文本、数字、符号等。只输出识别到的文字内容，不要添加任何解释、描述或评价。如果图片中有代码，按原格式输出代码。如果图片中包含表格，尽量保持表格结构。`

// Refine 发送内容给 AI，按角色设定返回 JSON 格式的优化结果
func Refine(client AIClient, content string) (string, error) {
	userMsg := fmt.Sprintf(rulePrompt, content)
	messages := []model.ChatMessage{
		{Role: "user", Content: userMsg},
	}
	return client.Chat(messages)
}

// RefineWithQA 结合用户的补充回答，生成最终 JSON 结果
func RefineWithQA(client AIClient, content string, qas []model.QAItem) (string, error) {
	var qaText strings.Builder
	qaText.WriteString(content)
	qaText.WriteString("\n\n补充信息：\n")
	for i, qa := range qas {
		qaText.WriteString(fmt.Sprintf("Q%d: %s\nA%d: %s\n", i+1, qa.Question, i+1, qa.Answer))
	}
	userMsg := fmt.Sprintf(ruleFinalPrompt, qaText.String())
	messages := []model.ChatMessage{
		{Role: "user", Content: userMsg},
	}
	return client.Chat(messages)
}

// OCRFromImage 从图片中提取文字
func OCRFromImage(client VisionClient, imageBase64 string) (string, error) {
	return client.ChatVision(ocrPrompt, imageBase64)
}

// BuildImageContext 构建含图片内容的完整输入
// 将 OCR 提取的文字放在原始输入前面，作为 {内容}
func BuildImageContext(ocrText, rawInput string) string {
	if ocrText == "" {
		return rawInput
	}
	return ocrText + "\n\n" + rawInput
}

// BuildFinalOutput 构建最终输出
// 有图片时：[" + OCR原样文字 + "] + "\n根据上述," + AI返回值
// 无图片时：直接返回 AI 返回值
func BuildFinalOutput(ocrText, aiResponse string) string {
	if ocrText == "" {
		return aiResponse
	}
	return "[" + ocrText + "]" + "\n根据上述," + aiResponse
}

// AIClient 接口，便于测试
type AIClient interface {
	Chat(messages []model.ChatMessage) (string, error)
}

// VisionClient 视觉模型接口
type VisionClient interface {
	ChatVision(textPrompt string, imageBase64 string) (string, error)
}
