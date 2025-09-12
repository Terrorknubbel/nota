<template>
  <div class="markdown-preview" v-html="renderedMarkdown" @click="handleLinkClick"></div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import MarkdownIt from 'markdown-it';

interface Props {
  content: string;
}

const props = defineProps<Props>();

const md = new MarkdownIt({
  html: true,
  linkify: true,
  typographer: true
});

md.renderer.rules.link_open = function (tokens, idx, options, _env, renderer): string {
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
  return md.render(props.content || '');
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
</script>

<style scoped>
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
