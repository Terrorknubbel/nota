<template>
  <div class="editor-tabs">
    <button
      :class="{ active: activeMode === 'preview' }"
      @click="$emit('mode-change', 'preview')"
      class="tab-button"
    >
      Preview
    </button>
    <button
      :class="{ active: activeMode === 'edit' }"
      @click="$emit('mode-change', 'edit')"
      class="tab-button"
    >
      Edit
    </button>
  </div>
</template>

<script setup lang="ts">
interface Props {
  activeMode: 'edit' | 'preview';
}

interface Emits {
  (e: 'mode-change', mode: 'edit' | 'preview'): void;
}

defineProps<Props>();
defineEmits<Emits>();
</script>

<style scoped>
.editor-tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 8px;
}

.tab-button {
  padding: 8px 16px;
  border: 1px solid #444;
  background: #333;
  border-radius: 8px 8px 0 0;
  font-size: 14px;
  color: #e5e5e5;
  cursor: pointer;
  transition: all 0.2s;
  border-bottom: none;
}

.tab-button:hover {
  background: #404040;
  border-color: #555;
}

.tab-button.active {
  background: #0066cc;
  color: white;
  border-color: #0066cc;
}
</style>
