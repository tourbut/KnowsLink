// Vite build and dev server for the KnowsLink web app.
import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';
import {readFile} from 'node:fs/promises';

// The dev server proxies the relay paths the app reaches, so `npm run dev` runs against a local relay
// (KL_RELAY, default http://127.0.0.1:8080). The build is plain files for Go embed: no inline script (CSP script-src 'self').
const relay = process.env.KL_RELAY || 'http://127.0.0.1:8080';
const proxied = ['/web/api', '/auth/google/callback', '/privacy', '/terms'];
if (process.env.KL_FIXTURE === '1') proxied.push('/fixture'); // synthetic sign-in of TestLanguageBrowserFixture

// astryx.css holds the styles of every Astryx component. A build keeps only the rules whose generated class names occur
// in the modules the app imports, found by walking the imports from main.jsx (more than what ends up in the bundle,
// never less).
const usedAstryxCSS = {
  name: 'used-astryx-css',
  apply: 'build',
  async transform(css, id) {
    if (!id.replaceAll('\\', '/').endsWith('@astryxdesign/core/dist/astryx.css')) return null;
    const names = new Set();
    const seen = new Set();
    const walk = async (spec, from) => {
      const file = (await this.resolve(spec, from))?.id.split('?')[0];
      if (!file || seen.has(file) || !/\.m?jsx?$/.test(file)) return;
      seen.add(file);
      const code = (await readFile(file, 'utf8')).replace(/^\s*(\*|\/\/).*$/gm, '');
      for (const [name] of code.matchAll(/\bx[0-9a-z]{4,}\b/g)) names.add(name);
      await Promise.all([...code.matchAll(/\b(?:from|import)\s*\(?\s*['"]([^'"]+)['"]/g)].map(m => walk(m[1], file)));
    };
    await walk('/src/main.jsx');
    if (names.size < 100) throw new Error('used-astryx-css: found no class names; check the import walk');
    const used = line => [...line.matchAll(/\.(x[0-9a-z]{4,})(?![\w-])/g)].every(m => names.has(m[1]));
    return {code: css.split('\n').filter(used).join('\n'), map: null};
  },
};

// The app chunk is a dynamic import of the entry, so Vite does not preload it. Naming it in the page saves a round trip.
const preloadApp = {
  name: 'preload-app',
  apply: 'build',
  transformIndexHtml: {
    order: 'post',
    handler(html, {bundle}) {
      const chunks = Object.values(bundle).filter(c => c.type === 'chunk');
      const app = chunks.find(c => c.facadeModuleId?.endsWith('/src/mount.jsx'));
      const files = new Set();
      const add = c => c && !files.has(c.fileName) && files.add(c.fileName) && c.imports.forEach(f => add(bundle[f]));
      add(app);
      return [...files].filter(f => !html.includes(f)).map(f => ({tag: 'link', attrs: {rel: 'modulepreload', crossorigin: true, href: `/${f}`}, injectTo: 'head'}));
    },
  },
};

// The public ingress serves only /assets/<[A-Za-z0-9_-]+>-<8-char hash>.(js|css) (deploy/knowslink/tunnel/public-ingress.yml),
// so a module name such as container.stylex keeps its hash but loses the extra dot. scripts/check_public_ingress.py --dist checks the build.
const safe = name => name.replace(/[^A-Za-z0-9_-]/g, '_');
const chunkName = chunk => `assets/${safe(chunk.name)}-[hash].js`;
const assetName = asset => `assets/${safe((asset.names[0] || 'asset').replace(/\.[^.]*$/, ''))}-[hash][extname]`;

export default defineConfig({
  plugins: [react(), usedAstryxCSS, preloadApp],
  build: {
    outDir: 'dist', emptyOutDir: true, assetsInlineLimit: 0, modulePreload: {polyfill: false},
    rolldownOptions: {output: {entryFileNames: chunkName, chunkFileNames: chunkName, assetFileNames: assetName}},
  },
  server: {proxy: Object.fromEntries(proxied.map(p => [p, {target: relay}]))},
});
