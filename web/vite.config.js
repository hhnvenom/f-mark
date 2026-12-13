import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// Two builds of the same UI:
//   npm run build      → dist/      embedded in the Go desktop app (/api served by Go)
//   npm run build:web  → dist-web/  static site; /api answered in the browser (src/local)
//
// The web build forbids every network connection from the page.
export const WEB_CSP = [
  "default-src 'self'",
  "connect-src 'none'",
  "img-src 'self' data: blob:",
  "style-src 'self' 'unsafe-inline'",
  "script-src 'self'",
  "worker-src 'none'",
  "object-src 'none'",
  "base-uri 'none'",
  "form-action 'none'",
].join('; ');

export default defineConfig(({ mode, command }) => {
  const web = mode === 'web';
  return {
    plugins: [
      svelte(),
      {
        name: 'fmark-csp',
        transformIndexHtml(html) {
          // Only in builds: the dev server needs a WebSocket for reloading.
          if (!web || command !== 'build') return html;
          return html.replace('<meta charset="UTF-8" />', `<meta charset="UTF-8" />\n    <meta http-equiv="Content-Security-Policy" content="${WEB_CSP}" />`);
        },
      },
    ],
    base: web ? './' : '/',
    publicDir: web ? 'public-web' : false,
    define: {
      'import.meta.env.VITE_TARGET': JSON.stringify(web ? 'web' : 'desktop'),
      // GitHub "owner/repo" whose Releases hold the desktop downloads (FMARK_REPO=… npm run build:web).
      'import.meta.env.VITE_FMARK_REPO': JSON.stringify(process.env.FMARK_REPO ?? ''),
      // Release version shown in the app (build.sh sets it from the tag / date).
      'import.meta.env.VITE_VERSION': JSON.stringify(process.env.VITE_VERSION || 'dev'),
    },
    build: { outDir: web ? 'dist-web' : 'dist', emptyOutDir: true },
    server: web ? {} : { proxy: { '/api': 'http://127.0.0.1:3210' } },
  };
});
