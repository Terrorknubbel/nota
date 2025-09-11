<template>
  <div class="nota-sidepanel">
    <header class="header">
      <div class="tabs">
        <button
          :class="{ active: activeTab === 'current' }"
          @click="activeTab = 'current'"
        >
          Current Page
        </button>
        <button
          :class="{ active: activeTab === 'all' }"
          @click="activeTab = 'all'"
        >
          All Notes
        </button>
      </div>
    </header>

    <main class="content">
      <div v-if="!isAuthenticated" class="auth-section">
        <h2>Connect to Google Drive</h2>
        <p>Authenticate with your Google account to save notes to Google Drive.</p>
        <button
          @click="authenticateWithGoogle"
          :disabled="isLoading"
          class="auth-button"
        >
          {{ isLoading ? 'Connecting...' : 'Connect Google Drive' }}
        </button>
      </div>

      <div v-else>
        <div v-if="activeTab === 'current'" class="tab-content">
          <h2>Notes for: {{ getUrlWithoutQuery(currentUrl) }}</h2>
          <div class="note-name-section">
            <label for="note-name">Note Name:</label>
            <input
              id="note-name"
              v-model="currentNoteName"
              type="text"
              placeholder="Enter note name..."
              class="note-name-input"
            />
          </div>
          <div class="note-editor">
            <MarkdownEditor
              v-model="currentNote"
              placeholder="Start writing your note..."
            />
          </div>
          <div class="actions">
            <button @click="saveCurrentNote" :disabled="!currentNote.trim() || isLoading">
              {{ isLoading ? 'Saving...' : 'Save Note' }}
            </button>
          </div>
        </div>

        <div v-if="activeTab === 'all'" class="tab-content">
          <h2>All Notes</h2>
          <div class="notes-list">
            <div v-if="allNotes.length === 0" class="empty-state">
              No notes yet. Create your first note on a page!
            </div>
            <div
              v-for="note in allNotes"
              :key="note.id"
              class="note-item"
              @click="selectNote(note)"
            >
              <div class="note-name">{{ note.name }}</div>
              <div class="note-url">{{ note.url }}</div>
              <div class="note-preview">{{ note.content.substring(0, 100) }}...</div>
              <div class="note-date">{{ formatDate(note.updatedAt) }}</div>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import MarkdownEditor from './components/MarkdownEditor.vue';

const API_BASE_URL = 'http://localhost:8080';

type Note = {
  id: string;
  url: string;
  content: string;
  name: string;
  updatedAt?: number;
};

const activeTab = ref<'current' | 'all'>('current');
const currentNote = ref<string>('');
const currentNoteName = ref<string>('');
const currentUrl = ref<string>('');
const allNotes = ref<Note[]>([]);
const isAuthenticated = ref<boolean>(false);
const isLoading = ref<boolean>(false);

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

const generateDefaultNoteName = (url: string): string => {
  try {
    const urlObj = new URL(url);
    urlObj.search = '';
    urlObj.hash = '';

    const domain = urlObj.hostname.replace('www.', '');
    const path = urlObj.pathname;

    let name = domain;
    if (path && path !== '/') {
      const cleanPath = path.replace(/^\/+/, '').replace(/\/+$/, '');
      if (cleanPath) {
        name += `#${cleanPath}`;
      }
    }

    return name;
  } catch {
    return 'unknown';
  }
};

const authenticateWithGoogle = async (): Promise<void> => {
  try {
    isLoading.value = true;
    const response = await fetch(`${API_BASE_URL}/auth/google`);

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }

    const data = await response.json();

    chrome.tabs.create({ url: data.auth_url });

    pollForAuthentication();
  } catch (error) {
    console.error('Authentication failed:', error);
    const errorMessage = error instanceof Error ? error.message : String(error);
    alert(`Authentication failed: ${errorMessage}\n\nMake sure the backend server is running on ${API_BASE_URL}`);
  } finally {
    isLoading.value = false;
  }
};

const pollForAuthentication = (): void => {
  const checkAuth = async (): Promise<void> => {
    try {
      const response = await fetch(`${API_BASE_URL}/auth/status`);
      const data = await response.json();

      if (data.authenticated) {
        isAuthenticated.value = true;
        loadAllNotes();
        return;
      }
    } catch (error) {
      // Still not authenticated, continue polling
    }

    // Continue polling every 2 seconds for up to 60 seconds
    setTimeout(checkAuth, 2000);
  };

  checkAuth();
};

const saveCurrentNote = async (): Promise<void> => {
  if (!currentNote.value.trim() || !isAuthenticated.value) return;

  try {
    isLoading.value = true;
    const response = await fetch(`${API_BASE_URL}/notes`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        url: currentUrl.value,
        content: currentNote.value,
        name: currentNoteName.value || generateDefaultNoteName(currentUrl.value)
      })
    });

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }

    const data = await response.json();

    if (data.success) {
      loadAllNotes();
    } else {
      const errorMsg = data.error?.message || data.error?.code || 'Unknown error';
      alert(`Failed to save note: ${errorMsg}\n\nMake sure you are authenticated with Google Drive.`);
    }
  } catch (error) {
    console.error('Failed to save note:', error);
    const errorMessage = error instanceof Error ? error.message : String(error);
    alert(`Failed to save note: ${errorMessage}`);
  } finally {
    isLoading.value = false;
  }
};

const loadAllNotes = async (): Promise<void> => {
  if (!isAuthenticated.value) return;

  try {
    const response = await fetch(`${API_BASE_URL}/notes`);

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }

    const data = await response.json();

    if (data.success && data.data && data.data.notes) {
      allNotes.value = data.data.notes;
      await loadCurrentNote();
    } else {
      console.error('Unexpected response format:', data);
      allNotes.value = [];
    }
  } catch (error) {
    console.error('Failed to load notes:', error);
    const errorMessage = error instanceof Error ? error.message : String(error);
    alert(`Failed to load notes: ${errorMessage}`);
  }
};

const selectNote = (note: Note): void => {
  currentNote.value = note.content;
  currentNoteName.value = note.name;
  currentUrl.value = note.url;
  activeTab.value = 'current';
};

const formatDate = (timestamp?: number): string => {
  if (!timestamp) return 'Unknown date';
  return new Date(timestamp).toLocaleDateString();
};

const getCurrentUrl = (): void => {
  chrome.tabs.query({ active: true, currentWindow: true }, async (tabs) => {
    if (tabs[0]?.url) {
      currentUrl.value = tabs[0].url;
      currentNoteName.value = generateDefaultNoteName(tabs[0].url);
      await loadCurrentNote();
    }
  });
};

const loadCurrentNote = async (): Promise<void> => {
  if (!isAuthenticated.value || !currentUrl.value) return;

  try {
    const urlWithoutQuery = new URL(currentUrl.value);
    urlWithoutQuery.search = '';
    urlWithoutQuery.hash = '';
    const cleanUrl = urlWithoutQuery.toString();

    const currentPageNote = allNotes.value.find((n: Note) => {
      const noteUrlWithoutQuery = new URL(n.url);
      noteUrlWithoutQuery.search = '';
      noteUrlWithoutQuery.hash = '';
      return noteUrlWithoutQuery.toString() === cleanUrl;
    });

    if (currentPageNote) {
      currentNote.value = currentPageNote.content;
      currentNoteName.value = currentPageNote.name;
    } else {
      currentNote.value = '';
      currentNoteName.value = generateDefaultNoteName(currentUrl.value);
    }
  } catch (error) {
    console.error('Failed to load current note:', error);
    currentNote.value = '';
    currentNoteName.value = generateDefaultNoteName(currentUrl.value);
  }
};

const checkAuthenticationStatus = async (): Promise<void> => {
  try {
    const response = await fetch(`${API_BASE_URL}/auth/status`);

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`);
    }

    const data = await response.json();
    isAuthenticated.value = data.authenticated;

    if (data.authenticated) {
      loadAllNotes();
    }
  } catch (error) {
    console.error('Failed to check authentication status:', error);
  }
};

onMounted(() => {
  getCurrentUrl();
  checkAuthenticationStatus();
});
</script>

<style scoped>
:global(body) {
  margin: 0;
  padding: 0;
  background: #1a1a1a;
  color: #e5e5e5;
}

:global(html) {
  margin: 0;
  padding: 0;
  background: #1a1a1a;
}

.nota-sidepanel {
  height: 100vh;
  width: 100%;
  display: flex;
  flex-direction: column;
  font-family: system-ui, -apple-system, sans-serif;
  background: #1a1a1a;
  color: #e5e5e5;
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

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

.content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.tab-content {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
  overflow-x: hidden;
  width: 100%;
  box-sizing: border-box;
}

.tab-content h2 {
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
