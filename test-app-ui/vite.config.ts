import react, { reactCompilerPreset } from '@vitejs/plugin-react'
import babel from '@rolldown/plugin-babel'
import { defineConfig } from 'vite'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  server: {
    proxy: { '/api': 'http://127.0.0.1:8080' },
  },
  plugins: [
    {
      name: 'operator-offline-shell',
      apply: 'build',
      generateBundle(_, bundle) {
        const assets = Object.keys(bundle).filter(name => name.startsWith('assets/')).sort()
        const cache = 'machine-tracker-shell:' + assets.join(',')
        this.emitFile({ type: 'asset', fileName: 'operator-worker.js', source: `
const cacheName = ${JSON.stringify(cache)};
const paths = ${JSON.stringify(['/index.html', ...assets.map(name => '/' + name)])};
self.addEventListener('install', event => event.waitUntil(
  caches.open(cacheName).then(cache => cache.addAll(paths)).then(() => self.skipWaiting())
));
self.addEventListener('activate', event => event.waitUntil(
  caches.keys().then(keys => Promise.all(keys.filter(k => k.startsWith('machine-tracker-shell:') && k !== cacheName).map(k => caches.delete(k)))).then(() => self.clients.claim())
));
self.addEventListener('fetch', event => {
  const url = new URL(event.request.url);
  if (event.request.method !== 'GET' || url.origin !== self.location.origin || url.pathname.startsWith('/api/')) return;
  if (event.request.mode === 'navigate') {
    event.respondWith(fetch(event.request).catch(() => caches.open(cacheName).then(c => c.match('/index.html'))));
  } else if (paths.includes(url.pathname)) {
    event.respondWith(caches.open(cacheName).then(c => c.match(url.pathname)).then(hit => hit || fetch(event.request)));
  }
});
` })
      },
    },
    react(),
    babel({ presets: [reactCompilerPreset()] }),
    tailwindcss()
  ],
})
