<template>
  <div id="app">
    <div class="status-bar">
      <button class="pin-btn" :class="{ pinned: alwaysOnTop }" @click="togglePin">
        📌 {{ alwaysOnTop ? '已置顶' : '置顶' }}
      </button>
      <StatusIndicator />
    </div>
    <div class="tab-bar">
      <button :class="['tab-btn', { active: activeTab === 'optimize' }]" @click="activeTab = 'optimize'">
        ✨ 优化
      </button>
      <button :class="['tab-btn', { active: activeTab === 'history' }]" @click="activeTab = 'history'">
        📋 历史
      </button>
    </div>
    <div class="tab-content">
      <Optimize v-if="activeTab === 'optimize'" />
      <History v-if="activeTab === 'history'" />
    </div>
  </div>
</template>

<script>
import StatusIndicator from './components/StatusIndicator.vue'
import Optimize from './Optimize.vue'
import History from './History.vue'
import { WindowSetAlwaysOnTop } from '../wailsjs/runtime/runtime'

export default {
  name: 'App',
  components: { StatusIndicator, Optimize, History },
  data() {
    return {
      activeTab: 'optimize',
      alwaysOnTop: false
    }
  },
  async mounted() {
    try {
      const cfg = await window.go.main.App.GetConfig()
      if (cfg && cfg.App && typeof cfg.App.AlwaysOnTop === 'boolean') {
        this.alwaysOnTop = cfg.App.AlwaysOnTop
      }
    } catch (_) {}
  },
  methods: {
    async togglePin() {
      this.alwaysOnTop = !this.alwaysOnTop
      try {
        await WindowSetAlwaysOnTop(this.alwaysOnTop)
        await window.go.main.App.UpdateAlwaysOnTop(this.alwaysOnTop)
      } catch (e) {
        console.error('toggle pin error:', e)
      }
    }
  }
}
</script>

<style>
#app {
  font-family: 'Segoe UI', 'Microsoft YaHei', sans-serif;
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #1e1e2e;
  color: #cdd6f4;
  font-size: 14px;
}

.status-bar {
  padding: 4px 12px;
  display: flex;
  justify-content: flex-end;
  background: #181825;
  border-bottom: 1px solid #313244;
}

.tab-bar {
  display: flex;
  background: #181825;
  border-bottom: 1px solid #313244;
  padding: 0 8px;
}

.tab-btn {
  padding: 8px 20px;
  border: none;
  background: transparent;
  color: #6c7086;
  cursor: pointer;
  font-size: 14px;
  border-bottom: 2px solid transparent;
  transition: all 0.2s;
}

.tab-btn:hover {
  color: #cdd6f4;
  background: #1e1e2e;
}

.tab-btn.active {
  color: #89b4fa;
  border-bottom-color: #89b4fa;
}

.tab-content {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
}

.status-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 12px;
  background: #181825;
  border-bottom: 1px solid #313244;
}

.pin-btn {
  background: transparent;
  border: 1px solid #45475a;
  border-radius: 4px;
  color: #6c7086;
  font-size: 12px;
  padding: 2px 10px;
  cursor: pointer;
  transition: all 0.2s;
}

.pin-btn:hover {
  border-color: #89b4fa;
  color: #89b4fa;
}

.pin-btn.pinned {
  background: #89b4fa;
  color: #1e1e2e;
  border-color: #89b4fa;
}
</style>
