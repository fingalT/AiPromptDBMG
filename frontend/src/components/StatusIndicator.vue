<template>
  <div class="status-indicator" :title="statusText">
    <span class="status-dot" :class="connected ? 'connected' : 'disconnected'"></span>
    <span class="status-text">{{ connected ? 'LM Studio 已连接' : 'LM Studio 未连接' }}</span>
  </div>
</template>

<script>
export default {
  name: 'StatusIndicator',
  data() {
    return {
      connected: false,
      statusText: '检测中...'
    }
  },
  mounted() {
    this.check()
  },
  methods: {
    async check() {
      try {
        const result = await window.go.main.App.CheckConnection()
        this.connected = result.connected
        this.statusText = result.connected ? 'LM Studio 已连接' : ('未连接: ' + (result.error || '无法连接'))
      } catch (e) {
        this.connected = false
        this.statusText = '检测失败'
      }
    }
  }
}
</script>

<style scoped>
.status-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: default;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.connected {
  background: #a6e3a1;
  box-shadow: 0 0 4px #a6e3a1;
}

.disconnected {
  background: #f38ba8;
  box-shadow: 0 0 4px #f38ba8;
}

.status-text {
  font-size: 11px;
  color: #6c7086;
}
</style>
