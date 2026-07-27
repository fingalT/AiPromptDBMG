<template>
  <div class="optimize-page">
    <!-- 模式切换 -->
    <ModeSwitch v-model="mode" />

    <!-- 输入区 -->
    <div class="section-label">原始 Prompt</div>
    <div class="code-input-wrapper">
      <textarea
        class="code-input"
        v-model="rawInput"
        placeholder="在此输入你的 Vibe 意图..."
        rows="5"
        @paste="onPaste"
      ></textarea>

      <!-- 图片缩略图条 -->
      <div v-if="images.length > 0" class="image-strip">
        <div
          v-for="(img, idx) in visibleImages"
          :key="idx"
          class="image-thumb"
          @click="previewSrc = img.preview"
        >
          <img :src="img.preview" alt="缩略图" />
          <button class="remove-img" @click.stop="removeImage(idx)">×</button>
        </div>
        <div v-if="images.length > 3" class="image-more">
          ...更多{{ images.length - 3 }}张
        </div>
      </div>

      <!-- 原图预览模态框 -->
      <div v-if="previewSrc" class="image-modal" @click.right.prevent="closePreview">
        <img :src="previewSrc" />
      </div>
    </div>

    <!-- 操作按钮 -->
    <div class="action-row">
      <button
        class="btn btn-primary"
        @click="doRefine"
        :disabled="loading || !rawInput.trim()"
      >
        <span v-if="loading" class="spinner"></span>
        <span v-else>{{ mode === 'qa' ? '🔍 检查并提问' : '✨ 优化提示词' }}</span>
      </button>
    </div>

    <!-- Q&A 区域（仅提问式模式） -->
    <div v-if="mode === 'qa' && questions.length > 0" class="qa-section">
      <div class="section-label">AI 追问与你的回答</div>
      <div v-for="(qa, idx) in questions" :key="idx" class="qa-item">
        <div class="qa-question">❓ AI: {{ qa.question }}</div>
        <textarea
          class="qa-answer"
          v-model="qa.answer"
          :placeholder="'回答 ' + (idx + 1)"
          rows="2"
        ></textarea>
      </div>
      <button
        class="btn btn-primary"
        @click="doRefineWithQA"
        :disabled="loadingQA"
      >
        <span v-if="loadingQA" class="spinner"></span>
        <span v-else>✨ 补充完善</span>
      </button>
    </div>

    <!-- 结果显示区 -->
    <div v-if="result" class="result-section">
      <div class="section-label">优化结果</div>
      <div class="code-output-wrapper">
        <textarea
          class="code-output"
          v-model="result"
          rows="8"
        ></textarea>
        <button class="btn btn-copy" @click="copyResult">📋 复制到剪贴板</button>
      </div>
      <div v-if="copySuccess" class="copy-toast">✅ 已复制到剪贴板</div>
    </div>

    <!-- 错误提示 -->
    <div v-if="error" class="error-msg">{{ error }}</div>

    <!-- 最近历史 -->
    <div class="recent-history">
      <div class="section-label">最近历史</div>
      <div v-if="recentRecords.length === 0" class="empty-hint">暂无记录</div>
      <div
        v-for="rec in recentRecords"
        :key="rec.id"
        class="recent-item"
        @click="loadFromHistory(rec)"
      >
        <div class="recent-text">{{ truncate(rec.raw_input, 50) }}</div>
        <div class="recent-time">{{ formatTime(rec.created_at) }}</div>
      </div>
    </div>
  </div>
</template>

<script>
import ModeSwitch from './components/ModeSwitch.vue'

export default {
  name: 'Optimize',
  components: { ModeSwitch },
  data() {
    return {
      mode: 'one-shot',
      rawInput: '',
      images: [],        // [{preview: dataURL, base64: string}, ...]
      previewSrc: null,  // 原图预览的 dataURL
      loading: false,
      loadingQA: false,
      questions: [],
      result: '',
      error: '',
      copySuccess: false,
      recentRecords: []
    }
  },
  computed: {
    visibleImages() {
      return this.images.slice(0, 3)
    }
  },
  mounted() {
    this.loadRecentHistory()
    this.loadConfig()
  },
  watch: {
    mode(newVal) {
      this.saveMode(newVal)
    }
  },
  methods: {
    async saveMode(mode) {
      try {
        await window.go.main.App.UpdateRefineMode(mode)
      } catch (e) {
        console.error('save mode error:', e)
      }
    },
    async loadConfig() {
      try {
        const cfg = await window.go.main.App.GetConfig()
        if (cfg && cfg.App && cfg.App.RefineMode) {
          this.mode = cfg.App.RefineMode
        }
      } catch (e) {
        console.error('load config error:', e)
      }
    },
    async loadRecentHistory() {
      try {
        const data = await window.go.main.App.GetHistory(1, 5)
        this.recentRecords = data.records || []
      } catch (e) {
        console.error('load history error:', e)
      }
    },
    onPaste(e) {
      const items = e.clipboardData.items
      for (const item of items) {
        if (item.type.startsWith('image/')) {
          e.preventDefault()
          const file = item.getAsFile()
          const reader = new FileReader()
          reader.onload = (ev) => {
            const dataURL = ev.target.result
            this.images.push({
              preview: dataURL,
              base64: dataURL.split(',')[1]
            })
          }
          reader.readAsDataURL(file)
          return
        }
      }
    },
    removeImage(idx) {
      this.images.splice(idx, 1)
    },
    closePreview() {
      this.previewSrc = null
    },
    async doRefine() {
      if (!this.rawInput.trim()) return

      // 每次点击均检测连接状态
      const conn = await window.go.main.App.CheckConnection()
      if (!conn.connected) {
        this.error = '❌ LM Studio 未连接' + (conn.error ? ': ' + conn.error : '')
        return
      }

      this.loading = true
      this.error = ''
      this.result = ''
      this.questions = []

      try {
        const resp = await window.go.main.App.RefinePrompt({
          raw_input: this.rawInput,
          mode: this.mode,
          image_base64s: this.images.map(i => i.base64)
        })
        if (this.mode === 'qa') {
          this.questions = resp.questions || []
        } else {
          this.result = resp.refined || ''
          this.loadRecentHistory()
        }
      } catch (e) {
        this.error = '❌ ' + e
      } finally {
        this.loading = false
      }
    },
    async doRefineWithQA() {
      this.loadingQA = true
      this.error = ''
      try {
        const resp = await window.go.main.App.RefineWithQA(this.rawInput, this.questions)
        this.result = resp.refined || ''
        this.loadRecentHistory()
      } catch (e) {
        this.error = '❌ ' + e
      } finally {
        this.loadingQA = false
      }
    },
    async copyResult() {
      try {
        await window.go.main.App.CopyToClipboard(this.result)
        this.copySuccess = true
        setTimeout(() => { this.copySuccess = false }, 2000)
      } catch (e) {
        this.error = '❌ 复制失败: ' + e
      }
    },
    loadFromHistory(rec) {
      this.rawInput = rec.raw_input
      this.result = rec.refined
    },
    truncate(text, len) {
      if (!text) return ''
      return text.length > len ? text.substring(0, len) + '...' : text
    },
    formatTime(t) {
      if (!t) return ''
      const d = new Date(t)
      return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
    }
  }
}
</script>

<style scoped>
.optimize-page {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.section-label {
  font-size: 12px;
  color: #a6adc8;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.code-input-wrapper {
  position: relative;
}

.code-input {
  width: 100%;
  background: #11111b;
  color: #cdd6f4;
  border: 1px solid #313244;
  border-radius: 6px;
  padding: 10px;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  font-size: 13px;
  resize: vertical;
  box-sizing: border-box;
}

.code-input:focus {
  outline: none;
  border-color: #89b4fa;
}

.image-strip {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 8px;
}

.image-thumb {
  position: relative;
  width: 80px;
  height: 60px;
  border-radius: 4px;
  border: 1px solid #313244;
  overflow: hidden;
  cursor: pointer;
  flex-shrink: 0;
}

.image-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.image-thumb:hover {
  border-color: #89b4fa;
}

.remove-img {
  position: absolute;
  top: -6px;
  right: -6px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: none;
  background: #f38ba8;
  color: #1e1e2e;
  cursor: pointer;
  font-size: 12px;
  line-height: 18px;
  text-align: center;
}

.image-more {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 60px;
  border-radius: 4px;
  border: 1px dashed #45475a;
  color: #6c7086;
  font-size: 11px;
  flex-shrink: 0;
}

.image-modal {
  position: fixed;
  inset: 0;
  z-index: 9999;
  background: rgba(0, 0, 0, 0.85);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: default;
}

.image-modal img {
  max-width: 90vw;
  max-height: 90vh;
  object-fit: contain;
  border-radius: 6px;
}

.action-row {
  display: flex;
  gap: 8px;
}

.btn {
  padding: 8px 20px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background: #89b4fa;
  color: #1e1e2e;
}

.btn-primary:hover:not(:disabled) {
  background: #74c7ec;
}

.btn-copy {
  background: #a6e3a1;
  color: #1e1e2e;
  margin-top: 6px;
}

.btn-copy:hover {
  background: #94e2d5;
}

.spinner {
  width: 16px;
  height: 16px;
  border: 2px solid #1e1e2e;
  border-top-color: transparent;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.qa-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.qa-item {
  background: #181825;
  border: 1px solid #313244;
  border-radius: 6px;
  padding: 10px;
}

.qa-question {
  color: #f9e2af;
  font-size: 13px;
  margin-bottom: 6px;
}

.qa-answer {
  width: 100%;
  background: #11111b;
  color: #cdd6f4;
  border: 1px solid #313244;
  border-radius: 4px;
  padding: 8px;
  font-size: 13px;
  font-family: inherit;
  resize: vertical;
  box-sizing: border-box;
}

.qa-answer:focus {
  outline: none;
  border-color: #89b4fa;
}

.result-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.code-output-wrapper {
  position: relative;
}

.code-output {
  width: 100%;
  background: #11111b;
  color: #a6e3a1;
  border: 1px solid #313244;
  border-radius: 6px;
  padding: 10px;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  font-size: 13px;
  resize: vertical;
  box-sizing: border-box;
}

.code-output:focus {
  outline: none;
  border-color: #a6e3a1;
}

.copy-toast {
  text-align: center;
  color: #a6e3a1;
  font-size: 13px;
  padding: 4px;
}

.error-msg {
  color: #f38ba8;
  background: #181825;
  border: 1px solid #f38ba8;
  border-radius: 6px;
  padding: 10px;
  font-size: 13px;
}

.recent-history {
  border-top: 1px solid #313244;
  padding-top: 10px;
}

.recent-item {
  display: flex;
  justify-content: space-between;
  padding: 6px 8px;
  cursor: pointer;
  border-radius: 4px;
}

.recent-item:hover {
  background: #313244;
}

.recent-text {
  font-size: 12px;
  color: #a6adc8;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recent-time {
  font-size: 11px;
  color: #585b70;
  flex-shrink: 0;
  margin-left: 8px;
}

.empty-hint {
  color: #585b70;
  font-size: 12px;
  text-align: center;
  padding: 10px;
}
</style>
