<template>
  <div class="auth-section">
    <h2>Connect to Google Drive</h2>
    <p>Authenticate with your Google account to save notes to Google Drive.</p>
    <button
      @click="$emit('authenticate')"
      :disabled="isLoading"
      class="auth-button"
    >
      {{ isLoading ? 'Connecting...' : 'Connect Google Drive' }}
    </button>
  </div>
</template>

<script setup lang="ts">
interface Props {
  isLoading: boolean;
}

interface Emits {
  (e: 'authenticate'): void;
}

defineProps<Props>();
defineEmits<Emits>();
</script>

<style scoped>
.auth-section {
  padding: 32px 16px;
  text-align: center;
}

.auth-section h2 {
  margin: 0 0 8px 0;
  font-size: 18px;
  color: #e5e5e5;
}

.auth-section p {
  margin: 0 0 24px 0;
  color: #888;
  line-height: 1.5;
}

.auth-button {
  padding: 12px 24px;
  background: #0066cc;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.auth-button:hover:not(:disabled) {
  background: #0052a3;
  transform: translateY(-1px);
}

.auth-button:disabled {
  background: #555;
  cursor: not-allowed;
  transform: none;
}
</style>
