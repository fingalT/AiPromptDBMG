# VibeRefine — 提示词优化工具

**版本**: 0.0.27072026  
**技术栈**: Wails v2 (Go) + Vue 3 + LM Studio AI

## 概述

VibeRefine 是一个桌面 GUI 工具，将用户模糊的自然语言意图转化为精确、可执行的提示词。支持图片 OCR 输入、连接 LM Studio 本地大模型，帮助用户快速打磨高质量的提示词。

## 功能特性

| 功能 | 说明 |
|------|------|
| **提示词转述优化** | 将自然语言描述转为语义准确、格式规范的提示词，自动消除逻辑错误和矛盾 |
| **图片 OCR 支持** | 粘贴图片自动提取文字，作为优化结果的一部分输出（支持多张图片） |
| **双模式** | 一次式（直接出结果） / 提问式（AI 补充追问后生成） |
| **LM Studio 集成** | 连接本地 LLM 服务，无需联网，数据不出本机 |
| **历史记录** | 自动保存优化记录，支持搜索、分类、导出/导入 |
| **一键复制** | 优化结果一键复制到剪贴板 |

## 系统架构

```
┌─────────────────────────────────────────────┐
│            VibeRefine.exe (桌面窗口)          │
│                                              │
│  ┌──────────┐   Wails Bridge   ┌──────────┐ │
│  │ Vue 前端  │◄──────────────►│  Go 后端  │ │
│  │ (Webview) │    JSON RPC     │ (app.go)  │ │
│  └──────────┘                 └────┬─────┘ │
│                                    │        │
│  ┌─────────────────────────────────┴──────┐ │
│  │          内部模块 (internal/)           │ │
│  │  ┌────────┐ ┌──────┐ ┌────┐ ┌──────┐ │ │
│  │  │ prompt │ │ ai   │ │ db │ │clip  │ │ │
│  │  │ 引擎   │ │ 客户端│ │持久│ │剪贴板│ │ │
│  │  └────────┘ └──────┘ └────┘ └──────┘ │ │
│  └─────────────────────────────────────────┘ │
│                    │                          │
│                    ▼                          │
│          ┌──────────────────┐                 │
│          │  LM Studio API    │                 │
│          │  (localhost:1234) │                 │
│          └──────────────────┘                 │
└─────────────────────────────────────────────┘
```

## 项目结构

```
VibeRefine/
├── app.go                    # 应用入口，Wails 绑定方法
├── main.go                   # Go 主入口
├── wails.json                # Wails 构建配置
├── VERSION                   # 版本号
├── AI_rule.md                # AI 提示词优化规则（策略文档）
├── 优化策略.md               # 优化策略说明
├── config.yaml               # 默认配置文件
├── internal/
│   ├── ai/                   # LM Studio API 客户端
│   ├── prompt/               # 提示词优化引擎
│   │   └── engine.go         # 核心优化逻辑（role prompt、OCR、输出格式化）
│   ├── config/               # 配置加载/保存
│   ├── clipboard/            # 剪贴板操作
│   └── db/                   # SQLite 历史数据库
├── model/
│   └── types.go              # 数据模型定义
├── frontend/
│   └── src/
│       ├── App.vue           # 主布局（标签页切换 + 置顶开关）
│       ├── Optimize.vue      # 优化页面（输入/图片/结果）
│       ├── History.vue       # 历史记录页面
│       └── components/
│           ├── ModeSwitch.vue    # 模式切换开关
│           └── StatusIndicator.vue # LM Studio 连接状态指示
└── build/
    ├── appicon.png           # 应用图标
    └── windows/
        ├── icon.ico          # Windows 图标
        └── info.json         # Windows 安装信息
```

## 快速开始

### 前置依赖

- [Go 1.21+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/)
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation)
- [LM Studio](https://lmstudio.ai/)（运行本地模型）

### 安装 & 运行

```bash
# 1. 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. 构建
cd VibeRefine
wails build

# 3. 运行（打包构建后的 exe 在 build/bin/ 目录）
./build/bin/VibeRefine.exe
```

### 配置 LM Studio

1. 启动 LM Studio，加载模型（推荐 `unsloth/qwen3-vl-8b-instruct` 等含视觉能力的模型）
2. 启用本地 API 服务（默认 `http://localhost:1234`）
3. 启动 VibeRefine，状态栏自动检测连接状态

## 配置说明

`config.yaml`（首次启动自动生成）：

```yaml
app:
  language: zh-CN           # 界面语言
  always_on_top: false      # 窗口置顶
  hotkey: Win+Shift+V       # 全局热键（预留）
  minimize_to_tray: true    # 最小化到系统托盘
  prompt_refine_mode: one-shot  # 默认优化模式

ai:
  endpoint: http://localhost:1234   # LM Studio 地址
  model: unsloth/qwen3-vl-8b-instruct  # 模型名称
  temperature: 0.3                   # 生成温度
  max_tokens: 2048                   # 最大 Token

database:
  path: ./vibe.db           # SQLite 数据库路径
```

## 优化工作流

```
用户输入(文本 / 文本+图片)
  ├─ 图片 → 逐张 OCR 提取文字
  │
  ├─ 一次式：发送给 AI → 直接返回优化结果
  │  最终输出：[OCR文字] + "根据上述," + [优化结果]
  │
  └─ 提问式：AI 追问缺失信息 → 用户回答 → 生成最终结果
```

详细策略见 [AI_rule.md](./AI_rule.md)。

## 发布构建

```bash
# 生产构建（含图标、Windows 资源信息）
wails build -clean

# 输出位置
build/bin/VibeRefine.exe
```

## 许可

MIT License
