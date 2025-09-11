import { defineManifest } from '@crxjs/vite-plugin';

export default defineManifest({
  manifest_version: 3,
  name: 'Nota',
  version: '0.0.1',
  action: { default_popup: 'src/popup/index.html' },
  side_panel: {
    default_path: 'src/sidepanel/index.html'
  },
  background: { service_worker: 'src/background/main.ts' },
  content_scripts: [
    {
      matches: ['<all_urls>'],
      js: ['src/content/main.ts'],
      run_at: 'document_idle'
    }
  ],
  permissions: ['storage', 'sidePanel', 'tabs'],
  host_permissions: ['<all_urls>', 'http://localhost:8080/*', 'https://localhost:8080/*']
});
