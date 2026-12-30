// The lazy page table must name exactly the templates each group module exports, or a screen would never load.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {groupAt, groupOf, groups, loadPage, pages} from '../src/pages/index.js';

// exported reads the keys of a group's `export const pages = {...}` literal (node cannot import the .jsx itself).
function exported(group) {
  const src = readFileSync(new URL(`../src/pages/${group}.jsx`, import.meta.url), 'utf8');
  const body = /export const pages = \{([\s\S]*?)\};/.exec(src)[1];
  return [...body.matchAll(/(?:'([^']+)'|([\w-]+))\s*:/g)].map(m => m[1] ?? m[2]).sort();
}

test('each group lists the template names its module exports', () => {
  for (const [group, names] of Object.entries(groups)) assert.deepEqual([...names].sort(), exported(group), group);
});

test('a template name belongs to one group, and an unknown name to none', () => {
  const all = Object.values(groups).flat();
  assert.equal(new Set(all).size, all.length);
  assert.equal(groupOf('human-conversation'), 'talk');
  assert.equal(groupOf('error'), undefined);
});

test('loading a name no group holds resolves without loading anything', async () => {
  await loadPage('error');
  assert.deepEqual(pages, {});
});

test('an address names the group its first screen is in', () => {
  const at = {
    '/': 'start', '/auth/google/callback': 'start', '/remote/consent/a': 'connect', '/connect/a': 'connect', '/home/connections/a': 'connect',
    '/home': 'talk', '/home/friends': 'talk', '/home/conversations/1': 'talk', '/home/legacy': 'talk', '/home/agents': 'agents',
    '/home/account': 'agents', '/home/memory': 'memory',
  };
  for (const [path, group] of Object.entries(at)) assert.equal(groupAt(path), group, path);
});
