// Unit tests for screen state: every answer gets its own page key, and a malformed hash never throws.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {answerView, errorView, hashID} from '../src/view.js';
import {ApiError} from '../src/api.js';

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

test('hashID decodes a fragment and gives no target for a malformed escape', () => {
  assert.equal(hashID('#use-guide'), 'use-guide');
  assert.equal(hashID('#%EC%95%88'), '안');
  assert.equal(hashID('#%E0'), '');
});
