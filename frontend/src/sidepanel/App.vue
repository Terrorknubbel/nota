<template>
  <div class="nota-sidepanel">
    <TabNavigation :active-tab="activeTab" @tab-change="activeTab = $event" />

    <main class="content">
      <AuthSection
        v-if="!isAuthenticated"
        :is-loading="isLoading"
        @authenticate="authenticateWithGoogle"
      />

      <div v-else>
        <NoteForm
          v-if="activeTab === 'current'"
          :current-url="currentUrl"
          :note-name="currentNoteName"
          :note-content="currentNote"
          :is-loading="isLoading"
          @update:note-name="currentNoteName = $event"
          @update:note-content="currentNote = $event"
          @save="saveCurrentNote"
        />

        <NotesList
          v-if="activeTab === 'all'"
          :notes="allNotes"
          @select-note="selectNote"
        />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import TabNavigation from './components/TabNavigation.vue';
import AuthSection from './components/AuthSection.vue';
import NoteForm from './components/NoteForm.vue';
import NotesList from './components/NotesList.vue';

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
    } catch {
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

.content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
</style>
