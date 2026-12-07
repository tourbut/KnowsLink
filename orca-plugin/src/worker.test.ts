// A loopback SSE server stands in for the relay; mountWorker runs the worker as Orca does.
import { afterEach, assert, mockHost, mountWorker, test } from 'orca/testing'
import { createServer, type ServerResponse } from 'node:http'
import { mkdtemp, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import * as main from './worker'

const CRED = 'c'.repeat(43)
const until = async (ok: () => boolean) => {
  for (let i = 0; i < 200 && !ok(); i++) await new Promise((r) => setTimeout(r, 10))
  assert.ok(ok())
}
const status = (state: 'working' | 'done') => ({ workspaceId: null, paneKey: 'p', terminalId: 't1', state, receivedAt: 1 })

let cleanup: (() => Promise<void>) | undefined
afterEach(async () => cleanup?.())

async function relay() {
  const streams: ServerResponse[] = []
  const auth: (string | undefined)[] = []
  const server = createServer((req, res) => {
    auth.push(req.headers.authorization)
    res.writeHead(200, { 'content-type': 'text/event-stream' })
    res.write('event: ready\ndata: {}\n\n')
    streams.push(res)
  })
  await new Promise<void>((r) => server.listen(0, '127.0.0.1', r))
  const url = `http://127.0.0.1:${(server.address() as { port: number }).port}`
  return { url, streams, auth, close: () => new Promise<void>((r) => { server.closeAllConnections(); server.close(() => r()) }) }
}

test('arrival notifies, counts, and nudges the target only once it is done', async () => {
  const r = await relay()
  const host = mockHost({
    secrets: { credential: CRED },
    storage: { relay: r.url },
    settings: { targetTerminal: 't1', agentFolder: '' },
    results: { 'agents.list': { agents: [{ terminalId: 't1', title: 'Claude', agent: 'claude', state: 'working', stateStartedAt: 0 }] } }
  })
  const w = await mountWorker(main, { host })
  cleanup = async () => { await w.deactivate(); await r.close() }
  await until(() => r.streams.length === 1)
  assert.equal(r.auth[0], `Bearer ${CRED}`)

  r.streams[0]!.write('event: arrival\ndata: {}\n\n')
  await until(() => host.callsOf('notifications.show').length === 1)
  await until(() => host.data().storage.unread === 1)
  assert.deepEqual(host.callsOf('terminal.sendText'), []) // working: deferred

  await w.emit('agent.status.changed', status('working'))
  assert.deepEqual(host.callsOf('terminal.sendText'), [])
  await w.emit('agent.status.changed', status('done'))
  assert.deepEqual(host.callsOf('terminal.sendText'), [{ terminalId: 't1', text: main.NUDGE, enter: true }])
  await w.emit('agent.status.changed', status('done'))
  assert.equal(host.callsOf('terminal.sendText').length, 1) // one line per pending arrival

  const bar = host.callsOf('statusBar.update').at(-1) as { text: string }
  assert.equal(bar.text, 'KnowsLink 1')
  assert.equal(await w.command('clearUnread'), 'KnowsLink: 미확인 0')
  assert.equal(host.data().storage.unread, 0)
  assert.ok(!JSON.stringify(w.logs).includes(CRED))
  assert.deepEqual(w.refusals, [])
})

test('reconnects after the relay ends a stream', async () => {
  const r = await relay()
  const host = mockHost({ secrets: { credential: CRED }, storage: { relay: r.url } })
  const w = await mountWorker(main, { host })
  cleanup = async () => { await w.deactivate(); await r.close() }
  await until(() => r.streams.length === 1)
  r.streams[0]!.end()
  await until(() => r.streams.length === 2)
  r.streams[1]!.write('event: arrival\ndata: {}\n\n')
  await until(() => host.callsOf('notifications.show').length === 1)
  assert.deepEqual(host.callsOf('terminal.sendText'), []) // no target: notify only
})

test('importCredential copies the credential into secrets only', async () => {
  const r = await relay()
  const folder = await mkdtemp(join(tmpdir(), 'kl-orca-plugin-'))
  await writeFile(join(folder, 'agent.json'), JSON.stringify({ relay: r.url, agent: 'agent_x', credential: CRED }))
  const host = mockHost({ settings: { agentFolder: folder } })
  const w = await mountWorker(main, { host })
  cleanup = async () => { await w.deactivate(); await r.close() }
  assert.match(String(await w.command('importCredential')), /agent_x/)
  assert.equal(host.data().secrets.credential, CRED)
  assert.equal(host.data().storage.relay, r.url)
  assert.ok(!JSON.stringify(host.data().storage).includes(CRED))
  await until(() => r.streams.length === 1)
})

test('refuses a plain-http relay off loopback', () => {
  assert.throws(() => main.relayBase('http://link.knowslog.com'))
  assert.equal(main.relayBase('https://link.knowslog.com/x'), 'https://link.knowslog.com')
})
