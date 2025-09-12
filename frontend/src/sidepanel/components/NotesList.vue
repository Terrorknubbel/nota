<template>
  <div class="notes-list-container">
    <h2>All Notes</h2>
    <div class="notes-list">
      <div v-if="notes.length === 0" class="empty-state">
        No notes yet. Create your first note on a page!
      </div>
      <div
        v-for="note in notes"
        :key="note.id"
        class="note-item"
        @click="$emit('select-note', note)"
      >
        <div class="note-name">{{ note.name }}</div>
        <div class="note-url">{{ note.url }}</div>
        <div class="note-preview">{{ note.content.substring(0, 100) }}...</div>
        <div class="note-date">{{ formatDate(note.updatedAt) }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
type Note = {
  id: string;
  url: string;
  content: string;
  name: string;
  updatedAt?: number;
};

interface Props {
  notes: Note[];
}

interface Emits {
  (e: 'select-note', note: Note): void;
}

defineProps<Props>();
defineEmits<Emits>();

const formatDate = (timestamp?: number): string => {
  if (!timestamp) return 'Unknown date';
  return new Date(timestamp).toLocaleDateString();
};
</script>

<style scoped>
.notes-list-container {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
  overflow-x: hidden;
  width: 100%;
  box-sizing: border-box;
}

.notes-list-container h2 {
  margin: 0 0 16px 0;
  font-size: 16px;
  color: #e5e5e5;
  word-break: break-all;
  line-height: 1.4;
}

.notes-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.empty-state {
  text-align: center;
  color: #888;
  padding: 32px;
  font-style: italic;
}

.note-item {
  padding: 12px;
  border: 1px solid #444;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  background: #2a2a2a;
  width: 100%;
  box-sizing: border-box;
}

.note-item:hover {
  background: #333;
  border-color: #555;
  transform: translateY(-1px);
}

.note-name {
  font-size: 14px;
  font-weight: 600;
  color: #e5e5e5;
  margin-bottom: 4px;
  word-break: break-all;
  line-height: 1.3;
}

.note-url {
  font-size: 12px;
  color: #888;
  margin-bottom: 4px;
  word-break: break-all;
  line-height: 1.3;
}

.note-preview {
  font-size: 14px;
  color: #ccc;
  margin-bottom: 4px;
  line-height: 1.4;
  word-break: break-word;
  overflow-wrap: break-word;
}

.note-date {
  font-size: 12px;
  color: #666;
}
</style>
