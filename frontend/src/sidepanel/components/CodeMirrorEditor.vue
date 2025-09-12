<template>
  <div ref="editorContainer" class="markdown-editor-container">
    <div v-if="!editorView" style="padding: 20px; color: #888; text-align: center;">
      Loading editor...
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue';
import { EditorView, basicSetup } from 'codemirror';
import { EditorState } from '@codemirror/state';
import { markdown } from '@codemirror/lang-markdown';
import { oneDark } from '@codemirror/theme-one-dark';
import { vim } from '@replit/codemirror-vim';

interface Props {
  modelValue: string;
}

interface Emits {
  (e: 'update:modelValue', value: string): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const editorContainer = ref<HTMLDivElement>();
let editorView: EditorView | null = null;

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

const focusEditor = (): void => {
  if (editorView) {
    editorView.focus();
  }
};

const destroyEditor = (): void => {
  if (editorView) {
    editorView.destroy();
    editorView = null;
  }
};

onMounted(() => {
  createEditor();
});

onUnmounted(() => {
  destroyEditor();
});

watch(() => props.modelValue, (newValue) => {
  updateEditorContent(newValue);
});

defineExpose({
  createEditor,
  focusEditor,
  destroyEditor
});
</script>

<style scoped>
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
</style>
