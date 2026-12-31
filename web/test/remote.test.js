// The remote consent screen: a signed-out person goes on to Google by itself once per request, and the return page
// draws heldReason. node cannot import the .jsx, so the wiring checks read connect.jsx as pages.test.js does.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {autoGoogle, reloadDone, reloadOnce} from '../src/view.js';

const memory = () => {
  const m = new Map();
  return {getItem: k => m.get(k) ?? null, setItem: (k, v) => m.set(k, String(v))};
};
const signedOut = {Login: true, SignedOut: true, ID: 'att-1'};

test('no session: the first look at a request goes on to Google, and every later one keeps the button', () => {
  const s = memory();
  assert.equal(autoGoogle(signedOut, s), 'go');
  // back from a Google cancel or failure, the back button, a reload, a language switch: never a second time
  assert.equal(autoGoogle(signedOut, s), 'again');
  assert.equal(autoGoogle(signedOut, s), 'again');
  // another request is its own once
  assert.equal(autoGoogle({...signedOut, ID: 'att-2'}, s), 'go');
  assert.equal(autoGoogle(signedOut, s), 'again');
});

test('a signed-in person never goes on by itself: a stale check, another account or a first look while signed in', () => {
  const s = memory();
  // Login is true for all of these (remote_auth.go login); only SignedOut tells the missing session apart.
  assert.equal(autoGoogle({Login: true, SignedOut: false, ID: 'att-1'}, s), '');
  assert.equal(autoGoogle({Login: false, SignedOut: false, ID: 'att-1', CSRF: 'c'}, s), '');
  assert.equal(autoGoogle({Login: true, ID: 'att-1'}, s), '');
  assert.equal(s.getItem('kl-google-auto'), null);
});

test('a browser that cannot keep the mark does not go on by itself', () => {
  const blocked = {getItem: () => null, setItem: () => { throw new Error('blocked'); }};
  assert.equal(autoGoogle(signedOut, blocked), '');
  const forgets = {getItem: () => null, setItem: () => {}}; // accepts the write but keeps nothing
  assert.equal(autoGoogle(signedOut, forgets), '');
  const throws = {getItem: () => { throw new Error('denied'); }, setItem: () => {}};
  assert.equal(autoGoogle(signedOut, throws), '');
  const garbled = memory();
  garbled.setItem('kl-google-auto', '{not json');
  assert.equal(autoGoogle(signedOut, garbled), '');
});

test('the mark keeps recent requests only', () => {
  const s = memory();
  for (let i = 0; i < 30; i++) autoGoogle({...signedOut, ID: `att-${i}`}, s);
  const kept = JSON.parse(s.getItem('kl-google-auto'));
  assert.equal(kept.length, 20);
  assert.equal(kept[0], 'att-29');
});

const src = readFileSync(new URL('../src/pages/connect.jsx', import.meta.url), 'utf8');
const body = name => {
  const start = src.indexOf(`function ${name}(`);
  assert.ok(start >= 0, name);
  return src.slice(start, src.indexOf('\n}\n', start));
};

test('the consent screen sends the button\'s own request, only when autoGoogle says go, and keeps the button', () => {
  const hook = body('useGoogleOnce');
  assert.match(hook, /const now = autoGoogle\(data\);/);
  assert.match(hook, /if \(now === 'go'\) submit\('\/auth\/google', \{remote: data\.ID\}\);/);
  assert.match(hook, /e\.persisted && setState\('again'\)/);
  assert.match(hook, /\}, \[\]\);/); // runs once per drawn answer, not on every render
  const remote = body('Remote');
  assert.match(remote, /const google = useGoogleOnce\(data\);/);
  assert.match(remote, /<ActionForm action="\/auth\/google" hidden=\{\{remote: data\.ID\}\}>/);
  assert.match(remote, /label=\{t\('Google 계정 확인'\)\}/);
});

test('the return page stays and shows heldReason when the friend request was held, and goes on only otherwise', () => {
  const ret = body('RemoteReturn');
  assert.match(ret, /const held = heldReason\(data\.Friend\);/);
  assert.match(ret, /if \(data\.Target && !held\) location\.assign\(data\.Target\);/);
  assert.match(ret, /if \(held\) \{[\s\S]*title=\{t\(held\)\}/);
});

test('a browser that blocks storage, where reading localStorage or sessionStorage itself throws, still draws', t => {
  const blocked = () => {
    throw new DOMException('blocked', 'SecurityError');
  };
  for (const name of ['localStorage', 'sessionStorage']) {
    const before = Object.getOwnPropertyDescriptor(globalThis, name);
    Object.defineProperty(globalThis, name, {get: blocked, configurable: true});
    t.after(() => (before ? Object.defineProperty(globalThis, name, before) : delete globalThis[name]));
  }
  assert.equal(autoGoogle(signedOut), '');
  assert.equal(reloadOnce(undefined, () => assert.fail('reloaded without a mark')), false);
  assert.doesNotThrow(() => reloadDone());
});
