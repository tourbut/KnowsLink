// Unit tests for the /web/api call layer: page, redirect and error answers, and the in-app route list.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {call, inApp, prefetch, ApiError} from '../src/api.js';

let last;
const reply = (status, body, lang = 'ko') => async (url, init) => {
  last = {url, init};
  return {
    status,
    ok: status >= 200 && status < 300,
    headers: new Headers({'Content-Language': lang}),
    json: async () => (typeof body === 'string' ? JSON.parse(body) : body),
  };
};

test('GET returns the page view and the response language', async () => {
  const r = await call('/home', undefined, reply(200, {page: 'human-home', data: {Title: 'Chats'}}, 'en'));
  assert.deepEqual(r, {page: 'human-home', data: {Title: 'Chats'}, status: 200, lang: 'en'});
  assert.equal(last.url, '/web/api/home');
  assert.equal(last.init.method, undefined);
  assert.equal(last.init.credentials, 'same-origin');
});

test('POST sends a flat JSON object of strings', async () => {
  const r = await call('/home/grant-create', {from: 'a', n: 3, empty: null}, reply(200, {next: '/home/agents?n=grant'}));
  assert.deepEqual(r, {next: '/home/agents?n=grant', lang: 'ko'});
  assert.equal(last.init.method, 'POST');
  assert.equal(last.init.headers['Content-Type'], 'application/json');
  assert.deepEqual(JSON.parse(last.init.body), {from: 'a', n: '3', empty: ''});
});

test('an error object becomes ApiError with code, message and kept view', async () => {
  const body = {error: {code: 'reauth_required', message: '로그인을 다시 확인하세요.', data: {page: 'refusal', view: {Reauth: true}}}};
  await assert.rejects(call('/home/grant-create', {}, reply(403, body)), e => {
    assert.ok(e instanceof ApiError);
    assert.equal(e.status, 403);
    assert.equal(e.code, 'reauth_required');
    assert.equal(e.message, '로그인을 다시 확인하세요.');
    assert.deepEqual(e.data, {page: 'refusal', view: {Reauth: true}});
    return true;
  });
});

test('network failure, non-JSON and unknown shapes are refused, never read as success', async () => {
  await assert.rejects(call('/', undefined, async () => { throw new TypeError('offline'); }), {code: 'network', status: 0});
  await assert.rejects(call('/', undefined, reply(502, '<html>')), {code: 'bad_response', status: 502});
  await assert.rejects(call('/', undefined, reply(200, {ok: true})), {code: 'bad_response'});
  await assert.rejects(call('/', undefined, reply(500, {next: '/home'})), {code: 'bad_response'});
});

test('inApp keeps the same routes as webAPIPath', () => {
  for (const p of ['/', '/lang/en', '/auth/verify', '/home', '/home/agents', '/connect/x', '/remote/consent/y']) assert.ok(inApp(p), p);
  for (const p of ['/auth/google/callback', '/privacy', '/terms', '/v1/send', '/mcp', '/owner']) assert.ok(!inApp(p), p);
});

test('the early answer is used once, and only for a GET of the same address', async () => {
  const early = reply(200, {page: 'human-home', data: {n: 'early'}});
  const later = reply(200, {page: 'human-home', data: {n: 'later'}});
  prefetch('/home', early);
  assert.equal((await call('/home', undefined, later)).data.n, 'early');
  assert.equal((await call('/home', undefined, later)).data.n, 'later');
  prefetch('/home', early);
  assert.equal((await call('/home', {a: 'b'}, later)).data.n, 'later');
  assert.equal((await call('/home', undefined, later)).data.n, 'later');
});
