// A control with its own accessible name must keep the text people see in it (WCAG 2.5.3), in both languages, or voice
// control cannot press it. Also checks that every re-check form names a screen the server leads back to.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync, readdirSync} from 'node:fs';
import {loadLang, tr} from '../src/i18n.js';

await loadLang('en');

const pages = new URL('../src/pages/', import.meta.url);
const code = readdirSync(pages).filter(f => f.endsWith('.jsx')).map(f => readFileSync(new URL(f, pages), 'utf8')).join('\n').replace(/\s+/g, ' ');
const T = `t\\('((?:[^'\\\\]|\\\\.)*)'[^)]*\\)`;

test('an accessible name contains the visible text', () => {
  const pairs = [
    // <Submit label=visible aria=name>, <Details summary=visible label=name>
    ...[...code.matchAll(new RegExp(`(?:label|summary)=\\{${T}\\} (?:aria|label)=\\{${T}\\}`, 'g'))].map(m => [m[1], m[2]]),
    // <Button label=name>visible</Button>, <a aria-label=name>visible</a>
    ...[...code.matchAll(new RegExp(`label=\\{${T}\\}> ?\\{${T}\\} ?</(?:Button|a)>`, 'g'))].map(m => [m[2], m[1]]),
    ...[...code.matchAll(/<ReauthForm aria=(?:\{t\('|")([^'"]*)/g)].map(m => ['로그인 다시 확인', m[1]]),
    // Names put together in the code.
    ['다시 등록', '도착 알림 다시 등록'],
    ['다시 등록', '예약 작업 부르기 다시 등록'],
    ['지우기', '이 메모리 지우기: 마지막 수정 {{.When}} · {{.Size}}'],
    ['이 메모리 지우기', '이 메모리 지우기: 마지막 수정 {{.When}} · {{.Size}}'],
  ];
  assert.ok(pairs.length > 30, `only ${pairs.length} pairs found; check the patterns`);
  const wrong = [];
  for (const [visible, name] of pairs) {
    for (const lang of ['ko', 'en']) {
      if (!tr(lang, name).toLowerCase().includes(tr(lang, visible).toLowerCase())) wrong.push(`${lang}: "${tr(lang, visible)}" not in "${tr(lang, name)}"`);
    }
  }
  assert.deepEqual(wrong, []);
});

test('every re-check form leads back to a screen the server lists', () => {
  const go = readFileSync(new URL('../../internal/relay/human_http.go', import.meta.url), 'utf8');
  const listed = new RegExp(/reauthScreens = regexp\.MustCompile\(`(.*)`\)/.exec(go)[1]);
  const next = [...code.matchAll(/<ReauthForm[^>]* next=(?:"([^"]*)"|\{`([^`]*)`\})/g)].map(m => (m[1] ?? m[2]).replace('${back}', 'revoke-agent_1'));
  assert.ok(next.length >= 6, String(next.length));
  for (const n of next) assert.match(n, listed);
});
