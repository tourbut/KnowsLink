// Unit tests for template text lookup: Go table keys, patterns, actions, badges and agent fallbacks.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {tr, split, badge, agentName, loadLang} from '../src/i18n.js';

await loadLang('en');

test('tr follows the Go table: exact key, pattern key, Korean fallback', () => {
  assert.equal(tr('en', '로그아웃'), 'Sign out');
  assert.equal(tr('ko', '로그아웃'), '로그아웃');
  assert.equal(tr('en', '요청이 많습니다. 2026-12-01 10:00:00 KST 이후 다시 시도하세요.'), 'Too many requests. Try again after 2026-12-01 10:00:00 KST.');
  assert.equal(tr('en', '사전에 없는 문장'), '사전에 없는 문장');
  assert.equal(tr('en', 'Already English'), 'Already English');
  assert.equal(tr('en', undefined), '');
});

test('split separates template actions', () => {
  assert.deepEqual(split('A code was sent to {{.Masked}}. Done'), ['A code was sent to ', {action: '.Masked'}, '. Done']);
  assert.deepEqual(split('{{code "orca install"}}'), [{action: 'code "orca install"'}]);
});

test('badge and agent fallbacks', () => {
  assert.deepEqual(badge('en', 'active'), {tone: 'ok', mark: '✓', label: 'Connected'});
  assert.equal(badge('ko', 'unknown-state').label, 'unknown-state');
  assert.notEqual(agentName('en', '이름 없는 에이전트'), '이름 없는 에이전트');
  assert.equal(agentName('en', '내 봇'), '내 봇');
});
