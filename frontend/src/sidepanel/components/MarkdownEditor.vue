<template>
  <div class="markdown-editor-wrapper">
    <EditorTabs :active-mode="editorMode" @mode-change="handleModeChange" />

    <CodeMirrorEditor
      v-if="editorMode === 'edit'"
      ref="codeMirrorEditor"
      v-model="localContent"
    />
    <MarkdownPreview
      v-else
      :content="localContent"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue';
import EditorTabs from './EditorTabs.vue';
import CodeMirrorEditor from './CodeMirrorEditor.vue';
import MarkdownPreview from './MarkdownPreview.vue';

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

const editorMode = ref<'edit' | 'preview'>('preview');
const codeMirrorEditor = ref<InstanceType<typeof CodeMirrorEditor>>();

const localContent = computed({
  get: () => props.modelValue,
  set: (value: string) => emit('update:modelValue', value)
});

const handleModeChange = async (mode: 'edit' | 'preview'): Promise<void> => {
  editorMode.value = mode;

  if (mode === 'edit') {
    await nextTick();
    codeMirrorEditor.value?.focusEditor();
  }
};
</script>

<style scoped>
.markdown-editor-wrapper {
  height: 100%;
  display: flex;
  flex-direction: column;
}
</style>
