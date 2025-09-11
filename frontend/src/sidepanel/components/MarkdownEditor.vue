<template>
  <div ref="editorContainer" class="markdown-editor-container"></div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue';
import { EditorView, basicSetup } from 'codemirror';
import { EditorState } from '@codemirror/state';
import { markdown } from '@codemirror/lang-markdown';
import { oneDark } from '@codemirror/theme-one-dark';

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
let editorView: EditorView | null = null;

const createEditor = (): void => {
  if (!editorContainer.value) return;

  const startState = EditorState.create({
    doc: props.modelValue,
    extensions: [
      basicSetup,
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
  createEditor();
});

onUnmounted(() => {
  if (editorView) {
    editorView.destroy();
  }
});

watch(() => props.modelValue, (newValue) => {
  updateEditorContent(newValue);
});
</script>

<style scoped>
.markdown-editor-container {
  height: 100%;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  overflow: hidden;
}

.markdown-editor-container:focus-within {
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}
</style>
