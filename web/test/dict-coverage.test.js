// Every Korean text literal the app draws must have English: in the Go dictionary (dict.json, exact or pattern key)
// or in app-text.js. TestWebDictionary only checks dict.json against Go, so a key the app adds alone would show
// Korean on an English page.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync, readdirSync} from 'node:fs';
import {loadLang, tr} from '../src/i18n.js';
import {appText} from '../src/app-text.js';

await loadLang('en');

const src = new URL('../src/', import.meta.url);
const files = [
  ...readdirSync(src).filter(f => /\.jsx?$/.test(f) && f !== 'app-text.js' && f !== 'i18n.js'),
  ...readdirSync(new URL('pages/', src)).filter(f => /\.jsx?$/.test(f)).map(f => `pages/${f}`),
];

// Korean literals that are not drawn as such: server values the code compares against, a badge state, a template
// action name and the language's own name.
const notText = new Set(['이름 없는 에이전트', '확인할 수 없는 에이전트', '연결 대기', 'badge "등록됨"', '한국어']);

test('every Korean text literal in the app has English', () => {
  const missing = [];
  for (const f of files) {
    const code = readFileSync(new URL(f, src), 'utf8').replace(/^\s*\/\/.*$/gm, '');
    for (const m of code.matchAll(/'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)"/g)) {
      const s = (m[1] ?? m[2]).replace(/\\(.)/g, '$1');
      if (!/[가-힣]/.test(s) || notText.has(s)) continue;
      if (tr('en', s) === s && appText('en', s) === s) missing.push(`${f}: ${s}`);
    }
  }
  assert.deepEqual(missing, []);
});
