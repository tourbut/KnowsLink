// When the app chunk will not load the page reloads once, then says so with a button; it never reloads by itself again.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {openFailed} from '../src/open-failed.js';

function page() {
  const root = {children: [], replaceChildren(...c) { this.children = c; }};
  const create = tag => ({tag, children: [], append(...c) { this.children.push(...c); }});
  globalThis.document = {documentElement: {}, createElement: create, getElementById: id => (id === 'root' ? root : null)};
  return root;
}
const memory = () => {
  const kept = new Map();
  return {getItem: k => kept.get(k) ?? null, setItem: (k, v) => kept.set(k, v)};
};

test('a failed app chunk reloads once, then shows the words and a button that reloads', () => {
  const storage = memory();
  let reloads = 0;
  const reload = () => reloads++;
  let root = page();
  openFailed('ko', storage, reload);
  assert.equal(reloads, 1);
  assert.deepEqual(root.children, []);
  for (const [lang, words] of [['ko', ['화면을 열지 못했습니다.', '서버에 연결하지 못했습니다. 잠시 뒤 다시 시도하세요.', '다시 시도']], ['en', ['This page could not be opened.', 'Could not reach the server. Try again shortly.', 'Try again']]]) {
    root = page();
    openFailed(lang, storage, reload);
    assert.equal(reloads, 1, 'no second reload by itself');
    const shown = root.children[0].children;
    assert.deepEqual(shown.map(e => e.textContent), words);
    assert.equal(document.documentElement.lang, lang);
    assert.equal(shown[1].role, 'alert');
  }
  root.children[0].children[2].onclick();
  assert.equal(reloads, 2);
});

test('without storage it never reloads by itself', () => {
  const root = page();
  openFailed('ko', undefined, () => assert.fail('reloaded'));
  assert.equal(root.children[0].children.length, 3);
});
