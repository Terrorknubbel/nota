<template>
  <div class="note-form">
    <h2>Notes for: {{ getUrlWithoutQuery(currentUrl) }}</h2>
    <div class="note-name-section">
      <label for="note-name">Note Name:</label>
      <input
        id="note-name"
        v-model="noteName"
        type="text"
        placeholder="Enter note name..."
        class="note-name-input"
      />
    </div>
    <div class="note-editor">
      <MarkdownEditor
        v-model="noteContent"
        placeholder="Start writing your note..."
      />
    </div>
    <div class="actions">
      <button @click="$emit('save')" :disabled="!noteContent.trim() || isLoading">
        {{ isLoading ? 'Saving...' : 'Save Note' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import MarkdownEditor from './MarkdownEditor.vue';

interface Props {
  currentUrl: string;
  noteName: string;
  noteContent: string;
  isLoading: boolean;
}

interface Emits {
  (e: 'update:noteName', value: string): void;
  (e: 'update:noteContent', value: string): void;
  (e: 'save'): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const noteName = computed({
  get: () => props.noteName,
  set: (value: string) => emit('update:noteName', value)
});

const noteContent = computed({
  get: () => props.noteContent,
  set: (value: string) => emit('update:noteContent', value)
});

const getUrlWithoutQuery = (url: string): string => {
  try {
    const urlObj = new URL(url);
    urlObj.search = '';
    urlObj.hash = '';
    return urlObj.toString();
  } catch {
    return url;
  }
};
</script>

<style scoped>
.note-form {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
  overflow-x: hidden;
  width: 100%;
  box-sizing: border-box;
}

.note-form h2 {
  margin: 0 0 16px 0;
  font-size: 16px;
  color: #e5e5e5;
  word-break: break-all;
  line-height: 1.4;
}

.note-name-section {
  margin-bottom: 16px;
  width: 100%;
  box-sizing: border-box;
}

.note-name-section label {
  display: block;
  margin-bottom: 6px;
  font-size: 14px;
  font-weight: 500;
  color: #e5e5e5;
}

.note-name-input {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #444;
  border-radius: 8px;
  font-size: 14px;
  background: #333;
  color: #e5e5e5;
  transition: all 0.2s;
  box-sizing: border-box;
}

.note-name-input:focus {
  outline: none;
  border-color: #0066cc;
  box-shadow: 0 0 0 3px rgba(0, 102, 204, 0.2);
}

.note-name-input::placeholder {
  color: #888;
}

.note-editor {
  flex: 1;
  margin-bottom: 16px;
  height: 400px;
  width: 100%;
  box-sizing: border-box;
}

.actions {
  display: flex;
  gap: 8px;
}

.actions button {
  padding: 10px 20px;
  background: #0066cc;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.actions button:hover:not(:disabled) {
  background: #0052a3;
  transform: translateY(-1px);
}

.actions button:disabled {
  background: #555;
  cursor: not-allowed;
  transform: none;
}
</style>
