// Vite build and dev server for the KnowsLink web app.
import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';

// The dev server proxies the relay paths the app reaches, so `npm run dev` runs against a local relay
// (KL_RELAY, default http://127.0.0.1:8080). The build is plain files for Go embed: no inline script (CSP script-src 'self').
const relay = process.env.KL_RELAY || 'http://127.0.0.1:8080';
const proxied = ['/web/api', '/auth/google/callback', '/privacy', '/terms'];
if (process.env.KL_FIXTURE === '1') proxied.push('/fixture'); // synthetic sign-in of TestLanguageBrowserFixture

export default defineConfig({
  plugins: [react()],
  build: {outDir: 'dist', emptyOutDir: true, assetsInlineLimit: 0, modulePreload: {polyfill: false}},
  server: {proxy: Object.fromEntries(proxied.map(p => [p, {target: relay}]))},
});
