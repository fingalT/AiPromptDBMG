<template>
  <div class="mode-switch">
    <span class="mode-label">模式：</span>
    <div class="switch-track" @click="toggle">
      <div class="switch-thumb" :style="{ left: modelValue === 'qa' ? '50%' : '0%' }"></div>
      <span
        class="switch-option"
        :class="{ selected: modelValue === 'one-shot' }"
      >一次式</span>
      <span
        class="switch-option"
        :class="{ selected: modelValue === 'qa' }"
      >提问式</span>
    </div>
    <span class="mode-hint">{{ modelValue === 'qa' ? 'AI交互式补充完善' : '输入 → 直接出结果' }}</span>
  </div>
</template>

<script>
export default {
  name: 'ModeSwitch',
  props: {
    modelValue: { type: String, default: 'qa' }
  },
  emits: ['update:modelValue'],
  methods: {
    toggle() {
      const newVal = this.modelValue === 'qa' ? 'one-shot' : 'qa'
      this.$emit('update:modelValue', newVal)
    }
  }
}
</script>

<style scoped>
.mode-switch {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.mode-label {
  font-size: 12px;
  color: #a6adc8;
  font-weight: 600;
}

.switch-track {
  position: relative;
  display: inline-flex;
  background: #181825;
  border: 1px solid #45475a;
  border-radius: 20px;
  cursor: pointer;
  overflow: hidden;
  user-select: none;
}

.switch-option {
  position: relative;
  z-index: 1;
  padding: 5px 16px;
  font-size: 12px;
  font-weight: 500;
  color: #585b70;
  transition: color 0.2s;
}

.switch-option.selected {
  color: #1e1e2e;
}

.switch-thumb {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 50%;
  background: #89b4fa;
  border-radius: 18px;
  transition: left 0.2s ease;
  box-shadow: 0 0 6px rgba(137, 180, 250, 0.3);
}

.mode-hint {
  font-size: 11px;
  color: #585b70;
  flex-basis: 100%;
  margin-left: 44px;
  margin-top: -2px;
}
</style>
