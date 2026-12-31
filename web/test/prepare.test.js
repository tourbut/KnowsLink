// loadPage must not resolve before the screen's lazy TextInput is loaded (prepare in start.jsx), or the email form
// and the code entry would draw without their field. Node cannot import .jsx, so the hooks below compile src/*.jsx
// with vite's oxc transform and swap design-system modules and CSS for stubs; TextInput's stub draws an <input>.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readdirSync, readFileSync} from 'node:fs';
import {registerHooks} from 'node:module';
import {fileURLToPath} from 'node:url';
import {transformWithOxc} from 'vite';

const src = new URL('../src/', import.meta.url);
const jsx = readdirSync(src, {recursive: true}).filter(f => f.endsWith('.jsx')).map(f => new URL(f.replaceAll('\\', '/'), src).href);
// The hooks are synchronous and the transform is not, so every .jsx is compiled up front.
const compiled = new Map();
for (const url of jsx) {
  const file = fileURLToPath(url);
  compiled.set(url, (await transformWithOxc(readFileSync(file, 'utf8'), file, {jsx: {runtime: 'automatic'}})).code);
}
// Every stub exports each name src imports from @astryxdesign/core, so one generated module serves any path.
const names = [...new Set([...compiled.values()].flatMap(code => [...code.matchAll(/import \{([^}]*)\} from "@astryxdesign\/core\/\w+"/g)]
  .flatMap(m => m[1].split(',').map(n => n.trim().split(/\s+as\s+/)[0]).filter(Boolean))))];

// A test imports src with ?v=<test>, and the hooks pass that query on to every src module and stub it imports, so each
// test gets its own module graph: start.jsx keeps TextInput in a module variable once any screen has loaded it.
const version = url => new URL(url).search;
registerHooks({
  resolve(specifier, context, next) {
    const v = context.parentURL ? version(context.parentURL) : '';
    if (specifier.endsWith('.css')) return {url: 'stub:css', shortCircuit: true};
    const core = /^@astryxdesign\/core\/(\w+)$/.exec(specifier);
    if (core) return {url: `stub:astryx/${core[1]}${v}`, shortCircuit: true};
    const out = next(specifier, context.parentURL?.startsWith('stub:') ? {...context, parentURL: import.meta.url} : context);
    if (v && out.url.startsWith(src.href) && !version(out.url)) return {...out, url: out.url + v};
    return out;
  },
  load(url, context, next) {
    if (url === 'stub:css') return {format: 'module', source: '', shortCircuit: true};
    const stub = /^stub:astryx\/(\w+)(.*)$/.exec(url);
    if (stub) {
      const body = stub[1] === 'TextInput' ? `(globalThis.textInputLoaded ??= []).push(${JSON.stringify(stub[2])});\nconst C = p => createElement('input', {id: p.id});`
        : 'const C = p => createElement(Fragment, null, p.children);';
      return {format: 'module', source: `import {createElement, Fragment} from 'react';\n${body}\nexport const ${names.map(n => `${n} = C`).join(', ')};`, shortCircuit: true};
    }
    const plain = url.split('?')[0];
    if (compiled.has(plain)) return {format: 'module', source: compiled.get(plain), shortCircuit: true};
    return next(url, context);
  },
});

const {createElement} = await import('react');
const {renderToString} = await import('react-dom/server');

// screen loads name for data in a fresh module graph, then draws it the way app.jsx does.
async function screen(v, name, data) {
  const {AppContext} = await import(`../src/ui.jsx?v=${v}`);
  const {loadPage, pages} = await import(`../src/pages/index.js?v=${v}`);
  await loadPage(name, data);
  const loaded = (globalThis.textInputLoaded ?? []).includes(`?v=${v}`);
  const app = {lang: 'ko', page: name, data, status: 200, busy: false, navigate() {}, submit() {}, mode: 'light', setMode() {}};
  return {loaded, html: renderToString(createElement(AppContext.Provider, {value: app}, createElement(pages[name], {data})))};
}

test('a landing page without email sign-in does not load TextInput', async () => {
  const {loaded, html} = await screen('off', 'start', {Google: true});
  assert.equal(loaded, false);
  assert.doesNotMatch(html, /<input/);
});

test('the landing page with email sign-in draws its email field once loadPage resolves', async () => {
  const {loaded, html} = await screen('on', 'start', {EmailLogin: true});
  assert.equal(loaded, true);
  assert.match(html, /<input id="email"/);
});

test('the code entry draws its code field once loadPage resolves', async () => {
  const {loaded, html} = await screen('verify', 'verify', {Masked: 'a***@x.com'});
  assert.equal(loaded, true);
  assert.match(html, /<input id="code"/);
});
