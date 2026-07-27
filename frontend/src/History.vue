<template>
  <div class="history-page">
    <div class="history-toolbar">
      <input
        class="search-input"
        v-model="keyword"
        placeholder="🔍 搜索历史记录..."
        @input="onSearch"
      />
    </div>
    <div class="batch-bar">
      <label class="checkbox-label">
        <input type="checkbox" v-model="selectAll" @change="onSelectAll" />
        全选
      </label>
      <button class="btn btn-sm" @click="batchDelete" :disabled="selectedIds.length === 0">🗑 删除</button>
      <button class="btn btn-sm" @click="exportHistory">📤 导出</button>
      <button class="btn btn-sm" @click="triggerImport">📥 导入</button>
      <input type="file" ref="fileInput" accept=".json" style="display:none" @change="importHistory" />
      <button class="btn btn-sm btn-danger" @click="clearAll" :disabled="records.length === 0">🧹 清空</button>
    </div>

    <!-- 记录列表 -->
    <div v-if="records.length === 0" class="empty-state">暂无历史记录</div>
    <div v-for="rec in records" :key="rec.id" class="history-item" :class="{ selected: selectedIds.includes(rec.id) }">
      <div class="item-check">
        <input type="checkbox" :checked="selectedIds.includes(rec.id)" @change="toggleSelect(rec.id)" />
      </div>
      <div class="item-content" @click="showDetail(rec)">
        <div class="item-title">{{ truncate(rec.raw_input, 60) }}</div>
        <div class="item-meta">
          <span class="item-time">{{ formatTime(rec.created_at) }}</span>
          <span v-if="rec.tags && rec.tags.includes('favorite')" class="item-fav">⭐</span>
          <span v-if="rec.tags" class="item-tags">{{ rec.tags }}</span>
        </div>
      </div>
    </div>

    <!-- 详情弹窗 -->
    <div v-if="detailRecord" class="modal-overlay" @click.self="detailRecord = null">
      <div class="modal">
        <div class="modal-header">
          <span>记录详情</span>
          <button class="close-btn" @click="detailRecord = null">×</button>
        </div>
        <div class="modal-body">
          <div class="detail-section">
            <div class="detail-label">原始输入</div>
            <pre class="detail-code">{{ detailRecord.raw_input }}</pre>
          </div>
          <div class="detail-section">
            <div class="detail-label">优化结果</div>
            <pre class="detail-code">{{ detailRecord.refined }}</pre>
          </div>
          <div class="detail-section">
            <div class="detail-label">标签</div>
            <div class="tag-row">
              <input class="tag-input" v-model="editTags" placeholder="逗号分隔的标签" />
              <button class="btn btn-sm" @click="saveTags">保存标签</button>
            </div>
          </div>
          <div class="detail-actions">
            <button class="btn btn-primary" @click="copyDetail">📋 复制优化结果</button>
            <button class="btn" @click="toggleFavorite">⭐ {{ isFav ? '取消收藏' : '收藏' }}</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'History',
  data() {
    return {
      records: [],
      keyword: '',
      selectedIds: [],
      selectAll: false,
      detailRecord: null,
      editTags: '',
      page: 1,
    }
  },
  mounted() {
    this.loadHistory()
  },
  computed: {
    isFav() {
      return this.detailRecord && this.detailRecord.tags && this.detailRecord.tags.includes('favorite')
    }
  },
  methods: {
    async loadHistory() {
      try {
        const data = await window.go.main.App.GetHistory(this.page, 50)
        this.records = data.records || []
      } catch (e) {
        console.error(e)
      }
    },
    async onSearch() {
      if (!this.keyword.trim()) {
        this.loadHistory()
        return
      }
      try {
        const data = await window.go.main.App.SearchHistory(this.keyword, 1, 50)
        this.records = data.records || []
      } catch (e) {
        console.error(e)
      }
    },
    toggleSelect(id) {
      const idx = this.selectedIds.indexOf(id)
      if (idx >= 0) {
        this.selectedIds.splice(idx, 1)
      } else {
        this.selectedIds.push(id)
      }
      this.selectAll = this.selectedIds.length === this.records.length
    },
    onSelectAll() {
      if (this.selectAll) {
        this.selectedIds = this.records.map(r => r.id)
      } else {
        this.selectedIds = []
      }
    },
    async batchDelete() {
      if (this.selectedIds.length === 0) return
      try {
        await window.go.main.App.DeleteHistory(this.selectedIds)
        this.selectedIds = []
        this.loadHistory()
      } catch (e) {
        console.error(e)
      }
    },
    async clearAll() {
      try {
        await window.go.main.App.ClearAllHistory()
        this.records = []
        this.selectedIds = []
      } catch (e) {
        console.error(e)
      }
    },
    async exportHistory() {
      try {
        const jsonStr = await window.go.main.App.ExportHistory()
        const blob = new Blob([jsonStr], { type: 'application/json' })
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = 'viberefine_history_' + new Date().toISOString().slice(0, 10) + '.json'
        a.click()
        URL.revokeObjectURL(url)
      } catch (e) {
        console.error(e)
      }
    },
    triggerImport() {
      this.$refs.fileInput.click()
    },
    async importHistory(e) {
      const file = e.target.files[0]
      if (!file) return
      try {
        const text = await file.text()
        const count = await window.go.main.App.ImportHistory(text)
        alert(`✅ 成功导入 ${count} 条记录`)
        this.loadHistory()
      } catch (e) {
        alert('❌ 导入失败: ' + e)
      }
      e.target.value = ''
    },
    async showDetail(rec) {
      try {
        this.detailRecord = await window.go.main.App.GetRecordDetail(rec.id)
        this.editTags = this.detailRecord.tags || ''
      } catch (e) {
        console.error(e)
      }
    },
    async saveTags() {
      try {
        await window.go.main.App.UpdateHistoryTags(this.detailRecord.id, this.editTags)
        this.loadHistory()
      } catch (e) {
        console.error(e)
      }
    },
    async copyDetail() {
      try {
        await window.go.main.App.CopyToClipboard(this.detailRecord.refined)
      } catch (e) {
        console.error(e)
      }
    },
    async toggleFavorite() {
      let tags = this.editTags || ''
      const favTag = 'favorite'
      if (tags.includes(favTag)) {
        tags = tags.split(',').map(t => t.trim()).filter(t => t && t !== favTag).join(',')
      } else {
        tags = tags ? tags + ',' + favTag : favTag
      }
      this.editTags = tags
      await this.saveTags()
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
.history-page {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.search-input {
  width: 100%;
  background: #11111b;
  color: #cdd6f4;
  border: 1px solid #313244;
  border-radius: 6px;
  padding: 8px 12px;
  font-size: 13px;
  box-sizing: border-box;
}

.search-input:focus {
  outline: none;
  border-color: #89b4fa;
}

.batch-bar {
  display: flex;
  gap: 6px;
  align-items: center;
  flex-wrap: wrap;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #a6adc8;
}

.btn {
  padding: 4px 12px;
  border: 1px solid #313244;
  border-radius: 4px;
  background: #181825;
  color: #cdd6f4;
  cursor: pointer;
  font-size: 12px;
}

.btn:hover {
  background: #313244;
}

.btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.btn-sm { padding: 4px 10px; font-size: 12px; }
.btn-primary { background: #89b4fa; color: #1e1e2e; border: none; }
.btn-danger { color: #f38ba8; }

.history-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px;
  border-radius: 6px;
  cursor: pointer;
  border: 1px solid transparent;
}

.history-item:hover {
  background: #181825;
}

.history-item.selected {
  border-color: #89b4fa;
  background: #1e1e30;
}

.item-check {
  padding-top: 2px;
}

.item-content {
  flex: 1;
  min-width: 0;
}

.item-title {
  font-size: 13px;
  color: #cdd6f4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-meta {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-top: 2px;
}

.item-time {
  font-size: 11px;
  color: #585b70;
}

.item-fav {
  font-size: 12px;
}

.item-tags {
  font-size: 11px;
  color: #89b4fa;
}

.empty-state {
  text-align: center;
  color: #585b70;
  padding: 40px 0;
}

/* Modal */
.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal {
  background: #1e1e2e;
  border: 1px solid #313244;
  border-radius: 10px;
  width: 90%;
  max-width: 460px;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border-bottom: 1px solid #313244;
  font-weight: 600;
}

.close-btn {
  background: none;
  border: none;
  color: #6c7086;
  font-size: 20px;
  cursor: pointer;
}

.modal-body {
  padding: 16px;
  overflow-y: auto;
}

.detail-section {
  margin-bottom: 12px;
}

.detail-label {
  font-size: 11px;
  color: #a6adc8;
  font-weight: 600;
  text-transform: uppercase;
  margin-bottom: 4px;
}

.detail-code {
  background: #11111b;
  border: 1px solid #313244;
  border-radius: 4px;
  padding: 8px;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 150px;
  overflow-y: auto;
  margin: 0;
}

.tag-row {
  display: flex;
  gap: 6px;
  align-items: center;
}

.tag-input {
  flex: 1;
  background: #11111b;
  color: #cdd6f4;
  border: 1px solid #313244;
  border-radius: 4px;
  padding: 6px 8px;
  font-size: 12px;
}

.detail-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}
</style>
