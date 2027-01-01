// Unit tests for screen state: every answer gets its own page key, and a malformed hash never throws.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {answerView, asSelector, heldReason, browserLang, errorView, hashID, keepLang, noticeSpot, reloadDone, reloadOnce} from '../src/view.js';
import {ApiError} from '../src/api.js';
import {loadLang, tr} from '../src/i18n.js';

await loadLang('en');

test('two answers naming the same page get different keys, so the page redraws and drops its inputs', () => {
  const sent = {page: 'human-conversation', data: {Text: ''}, status: 200, lang: 'ko'};
  const a = answerView(sent, 1);
  const b = answerView(sent, 2);
  assert.equal(a.page, b.page);
  assert.notEqual(a.n, b.n);
  assert.deepEqual(b, {...sent, n: 2});
});

test('a refused page and a bare failure carry the answer number too', () => {
  const refused = errorView(new ApiError(422, 'invalid', 'bad', {page: 'human-agents', view: {Error: 'x'}}, 'en'), 3);
  assert.deepEqual(refused, {page: 'human-agents', data: {Error: 'x'}, status: 422, lang: 'en', n: 3});
  const bare = errorView(new ApiError(0, 'network', ''), 4);
  assert.equal(bare.page, 'error');
  assert.equal(bare.n, 4);
  assert.equal(bare.lang, 'ko');
});

test('a bare 503 (server or storage down) shows a reason and what to do, in both languages', () => {
  const ko = errorView(new ApiError(503, 'unavailable', '', null, 'ko'), 5).data.message;
  assert.equal(ko, '지금 서버가 데이터를 읽거나 저장하지 못합니다. 잠시 뒤 다시 시도하세요.');
  const en = errorView(new ApiError(503, 'unavailable', '', null, 'en'), 6);
  assert.equal(tr(en.lang, en.data.message), 'The server cannot read or save data right now. Try again in a moment.');
});

test('hashID decodes a fragment and gives no target for a malformed escape', () => {
  assert.equal(hashID('#use-guide'), 'use-guide');
  assert.equal(hashID('#%EC%95%88'), '안');
  assert.equal(hashID('#%E0'), '');
});

test('a 429 refusal keeps the language the app already showed', () => {
  const v = {page: 'refusal', data: {Title: '요청 제한', Problem: '요청이 많습니다. 2026-12-01 10:00:00 KST 이후 다시 시도하세요.'}, status: 429, lang: 'ko', n: 5};
  const en = keepLang(v, 'en');
  assert.equal(en.lang, 'en');
  assert.equal(en.data.Title, 'Request limit');
  assert.equal(en.data.Problem, 'Too many requests. Try again after 2026-12-01 10:00:00 KST.');
  assert.equal(keepLang(v, null), v);
  assert.equal(keepLang({...v, status: 403}, 'en').lang, 'ko');
});

test('a missing chunk reloads once, then shows the error page', () => {
  const store = new Map();
  const storage = {getItem: k => store.get(k) ?? null, setItem: (k, v) => store.set(k, v), removeItem: k => store.delete(k)};
  let reloads = 0;
  assert.equal(reloadOnce(storage, () => reloads++), true);
  assert.equal(reloadOnce(storage, () => reloads++), false);
  assert.equal(reloads, 1);
  reloadDone(storage);
  assert.equal(reloadOnce(storage, () => reloads++), true);
  const broken = {getItem: () => { throw new Error('blocked'); }};
  assert.equal(reloadOnce(broken, () => reloads++), false);
  assert.equal(reloads, 2);
});

test('the first-load language follows the browser: ko-prefixed is ko, anything else en', () => {
  assert.equal(browserLang('ko-KR'), 'ko');
  assert.equal(browserLang('KO'), 'ko');
  assert.equal(browserLang('en-US'), 'en');
  assert.equal(browserLang('ja'), 'en');
  assert.equal(browserLang(undefined), 'en');
});

test('three or fewer agents stay a radio list, four or more become a selector box', () => {
  assert.deepEqual([0, 3, 4, 9].map(asSelector), [false, false, true, true]);
});

test('a notice is drawn at the section its address names, and at the top otherwise', () => {
  assert.equal(noticeSpot('#routines'), 'routines');
  assert.equal(noticeSpot('#agent-agent_1'), '');
  assert.equal(noticeSpot(''), '');
});

test('a held friend request keeps the return page up with its own reason; any other answer goes to the app', () => {
  const own = heldReason('held');
  const service = heldReason('held-service');
  assert.match(own, /내 요청이 상한/);
  assert.match(service, /서비스 전체/);
  assert.notEqual(own, service);
  for (const friend of ['sent', '', undefined, 'other']) assert.equal(heldReason(friend), '', String(friend));
  // Both reasons have English, or an English page would show Korean.
  for (const k of [own, service]) assert.doesNotMatch(tr('en', k), /[가-힣]/, k);
});
