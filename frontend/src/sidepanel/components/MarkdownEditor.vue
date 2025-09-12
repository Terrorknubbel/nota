<template>
  <div class="markdown-editor-wrapper">
    <div class="editor-tabs">
      <button
        :class="{ active: editorMode === 'preview' }"
        @click="editorMode = 'preview'"
        class="tab-button"
      >
        Preview
      </button>
      <button
        :class="{ active: editorMode === 'edit' }"
        @click="editorMode = 'edit'"
        class="tab-button"
      >
        Edit
      </button>
    </div>

    <div v-if="editorMode === 'edit'" ref="editorContainer" class="markdown-editor-container">
      <div v-if="!editorView" style="padding: 20px; color: #888; text-align: center;">
        Loading editor...
      </div>
    </div>
    <div v-else class="markdown-preview" v-html="renderedMarkdown" @click="handleLinkClick"></div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed, nextTick } from 'vue';
import { EditorView, basicSetup } from 'codemirror';
import { EditorState } from '@codemirror/state';
import { markdown } from '@codemirror/lang-markdown';
import { oneDark } from '@codemirror/theme-one-dark';
import { vim } from '@replit/codemirror-vim';
import MarkdownIt from 'markdown-it';

interface Props {
  modelValue: string;
  placeholder?: string;
}

interface Emits {
  (e: 'update:modelValue', value: string): void;
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: 'Start writing your note...'
});

const emit = defineEmits<Emits>();

const editorContainer = ref<HTMLDivElement>();
const editorMode = ref<'edit' | 'preview'>('preview');
let editorView: EditorView | null = null;

const md = new MarkdownIt({
  html: true,
  linkify: true,
  typographer: true
});

md.renderer.rules.link_open = function (tokens, idx, options, _env, renderer) {
  const token = tokens[idx];
  const hrefIndex = token.attrIndex('href');
  if (hrefIndex >= 0 && token.attrs) {
    const href = token.attrs[hrefIndex][1];

    if (href && !href.startsWith('http://') && !href.startsWith('https://') && !href.startsWith('chrome-extension://') && !href.startsWith('#')) {
      token.attrs[hrefIndex][1] = 'https://' + href;
    }

    token.attrPush(['target', '_blank']);
    token.attrPush(['rel', 'noopener noreferrer']);
  }
  return renderer.renderToken(tokens, idx, options);
};

const renderedMarkdown = computed(() => {
  return md.render(props.modelValue || '');
});

const handleLinkClick = (event: Event): void => {
  const target = event.target as HTMLElement;
  if (target.tagName === 'A') {
    event.preventDefault();
    const href = (target as HTMLAnchorElement).href;
    if (href && href !== '#') {
      chrome.tabs.create({ url: href });
    }
  }
};

const createEditor = (): void => {
  if (!editorContainer.value || editorView) {
    return;
  }

  const startState = EditorState.create({
    doc: props.modelValue,
    extensions: [
      basicSetup,
      vim(),
      markdown(),
      oneDark,
      EditorView.updateListener.of((update: { docChanged: boolean; state: { doc: { toString: () => string } } }) => {
        if (update.docChanged) {
          const content = update.state.doc.toString();
          emit('update:modelValue', content);
        }
      }),
      EditorView.theme({
        '&': {
          height: '100%',
          fontSize: '14px'
        },
        '.cm-content': {
          padding: '12px',
          minHeight: '300px'
        },
        '.cm-focused': {
          outline: 'none'
        },
        '.cm-editor': {
          height: '100%'
        },
        '.cm-scroller': {
          fontFamily: 'Monaco, Menlo, "Ubuntu Mono", monospace'
        }
      })
    ]
  });

  editorView = new EditorView({
    state: startState,
    parent: editorContainer.value
  });
};

const updateEditorContent = (newContent: string): void => {
  if (editorView && editorView.state.doc.toString() !== newContent) {
    editorView.dispatch({
      changes: {
        from: 0,
        to: editorView.state.doc.length,
        insert: newContent
      }
    });
  }
};

onMounted(() => {
  if (editorMode.value === 'edit') {
    createEditor();
  }
});

onUnmounted(() => {
  if (editorView) {
    editorView.destroy();
  }
});

watch(() => props.modelValue, (newValue) => {
  updateEditorContent(newValue);
});

watch(editorMode, async (newMode) => {
  if (newMode === 'edit') {
    if (!editorView) {
      await nextTick();
      createEditor();
    } else {
      editorView.focus();
    }
  } else if (newMode === 'preview' && editorView) {
    editorView.destroy();
    editorView = null;
  }
});
</script>

<style scoped>
.markdown-editor-wrapper {
  height: 100%;
  display: flex;
  flex-direction: column;
}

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

.markdown-editor-container {
  flex: 1;
  border: 1px solid #444;
  border-radius: 0 8px 8px 8px;
  overflow: hidden;
  background: #1a1a1a;
}

.markdown-editor-container:focus-within {
  border-color: #0066cc;
  box-shadow: 0 0 0 3px rgba(0, 102, 204, 0.2);
}

.markdown-preview {
  flex: 1;
  padding: 16px;
  border: 1px solid #444;
  border-radius: 0 8px 8px 8px;
  background: #1a1a1a;
  color: #e5e5e5;
  overflow-y: auto;
  line-height: 1.6;
}

.markdown-preview :deep(h1),
.markdown-preview :deep(h2),
.markdown-preview :deep(h3),
.markdown-preview :deep(h4),
.markdown-preview :deep(h5),
.markdown-preview :deep(h6) {
  color: #e5e5e5;
  margin-top: 24px;
  margin-bottom: 16px;
  font-weight: 600;
}

.markdown-preview :deep(h1) {
  font-size: 24px;
  border-bottom: 1px solid #444;
  padding-bottom: 8px;
}

.markdown-preview :deep(h2) {
  font-size: 20px;
}

.markdown-preview :deep(h3) {
  font-size: 18px;
}

.markdown-preview :deep(p) {
  margin-bottom: 16px;
  color: #e5e5e5;
}

.markdown-preview :deep(code) {
  background: #333;
  color: #f8f8f2;
  padding: 2px 6px;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 13px;
}

.markdown-preview :deep(pre) {
  background: #2a2a2a;
  color: #f8f8f2;
  padding: 16px;
  border-radius: 8px;
  overflow-x: auto;
  margin: 16px 0;
  border: 1px solid #444;
}

.markdown-preview :deep(pre code) {
  background: none;
  padding: 0;
  color: inherit;
}

.markdown-preview :deep(blockquote) {
  border-left: 4px solid #0066cc;
  margin: 16px 0;
  padding-left: 16px;
  color: #ccc;
  font-style: italic;
}

.markdown-preview :deep(ul),
.markdown-preview :deep(ol) {
  margin: 16px 0;
  padding-left: 24px;
}

.markdown-preview :deep(li) {
  margin-bottom: 8px;
  color: #e5e5e5;
}

.markdown-preview :deep(a) {
  color: #0066cc;
  text-decoration: none;
}

.markdown-preview :deep(a:hover) {
  text-decoration: underline;
}

.markdown-preview :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 16px 0;
}

.markdown-preview :deep(th),
.markdown-preview :deep(td) {
  border: 1px solid #444;
  padding: 8px 12px;
  text-align: left;
}

.markdown-preview :deep(th) {
  background: #333;
  color: #e5e5e5;
  font-weight: 600;
}

.markdown-preview :deep(td) {
  background: #2a2a2a;
  color: #e5e5e5;
}

.markdown-preview :deep(hr) {
  border: none;
  border-top: 1px solid #444;
  margin: 24px 0;
}
</style>
