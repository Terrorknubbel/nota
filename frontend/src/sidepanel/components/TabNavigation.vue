<template>
  <header class="header">
    <div class="tabs">
      <button
        :class="{ active: activeTab === 'current' }"
        @click="$emit('tab-change', 'current')"
      >
        Current Page
      </button>
      <button
        :class="{ active: activeTab === 'all' }"
        @click="$emit('tab-change', 'all')"
      >
        All Notes
      </button>
    </div>
  </header>
</template>

<script setup lang="ts">
interface Props {
  activeTab: 'current' | 'all';
}

interface Emits {
  (e: 'tab-change', tab: 'current' | 'all'): void;
}

defineProps<Props>();
defineEmits<Emits>();
</script>

<style scoped>
.header {
  padding: 16px;
  border-bottom: 1px solid #333;
  background: #2a2a2a;
  width: 100%;
  box-sizing: border-box;
}

.tabs {
  display: flex;
  gap: 8px;
}

.tabs button {
  padding: 8px 16px;
  border: 1px solid #444;
  background: #333;
  border-radius: 8px;
  font-size: 14px;
  color: #e5e5e5;
  cursor: pointer;
  transition: all 0.2s;
}

.tabs button:hover {
  background: #404040;
  border-color: #555;
}

.tabs button.active {
  background: #0066cc;
  color: white;
  border-color: #0066cc;
}
</style>
