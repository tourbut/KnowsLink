// A loopback SSE server stands in for the relay; mountWorker runs the worker as Orca does.
import { afterEach, assert, mockHost, mountWorker, test } from 'orca/testing'
import { createServer, type ServerResponse } from 'node:http'
import { mkdtemp, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import * as main from './worker'

const CRED = 'c'.repeat(43)
const ARRIVAL = 'event: arrival\ndata: {}\n\n'
const until = async (ok: () => boolean) => {
  for (let i = 0; i < 200 && !ok(); i++) await new Promise((r) => setTimeout(r, 10))
  assert.ok(ok())
}
const settle = () => new Promise((r) => setTimeout(r, 100))
const status = (state: 'working' | 'done') => ({ workspaceId: null, paneKey: 'p', terminalId: 't1', state, receivedAt: 1 })

let cleanup: (() => Promise<void>) | undefined
afterEach(async () => cleanup?.())

// code: what the relay answers each new connection with (200 streams, anything else refuses).
async function relay(code = 200) {
  const streams: ServerResponse[] = []
  const auth: (string | undefined)[] = []
  let connects = 0
  const server = createServer((req, res) => {
    connects++
    auth.push(req.headers.authorization)
    if (code !== 200) return res.writeHead(code).end()
    res.writeHead(200, { 'content-type': 'text/event-stream' })
    res.write('event: ready\ndata: {}\n\n')
    streams.push(res)
  })
  await new Promise<void>((r) => server.listen(0, '127.0.0.1', r))
  const url = `http://127.0.0.1:${(server.address() as { port: number }).port}`
  return {
    url,
    streams,
    auth,
    connects: () => connects,
    close: () =>
      new Promise<void>((r) => {
        server.closeAllConnections()
        server.close(() => r())
      })
  }
}

// The target's state as agents.list answers it now.
async function start(r: { url: string; close: () => Promise<void> }, extra: { state?: () => string; storage?: Record<string, unknown> } = {}) {
  const state = extra.state ?? (() => 'working')
  const host = mockHost({
    secrets: { credential: CRED },
    storage: { relay: r.url, ...(extra.storage as object) },
    settings: { targetTerminal: 't1', agentFolder: '' },
    results: {
      'agents.list': () => ({ agents: [{ terminalId: 't1', title: 'Claude', agent: 'claude', state: state(), stateStartedAt: 0 }] })
    }
  })
  const w = await mountWorker(main, { host })
  cleanup = async () => {
    await w.deactivate()
    await r.close()
  }
  return { host, w }
}

test('arrival notifies, counts, and nudges the target only once it is done', async () => {
  const r = await relay()
  let state = 'working'
  const { host, w } = await start(r, { state: () => state })
  await until(() => r.streams.length === 1)
  assert.equal(r.auth[0], `Bearer ${CRED}`)

  r.streams[0]!.write(ARRIVAL)
  await until(() => host.callsOf('notifications.show').length === 1)
  await until(() => host.data().storage.unread === 1)
  assert.deepEqual(host.callsOf('terminal.sendText'), []) // working: deferred

  await w.emit('agent.status.changed', status('working'))
  assert.deepEqual(host.callsOf('terminal.sendText'), [])
  state = 'done'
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

test('a queue repeated after each reconnect counts once; a new arrival after an empty queue counts again', async () => {
  const r = await relay()
  const { host } = await start(r)
  await until(() => r.streams.length === 1)
  r.streams[0]!.write(ARRIVAL)
  await until(() => host.data().storage.unread === 1)

  // Relay lifetime ends while the message is still queued: the next streams repeat it right after ready.
  for (let i = 1; i <= 3; i++) {
    r.streams[i - 1]!.end()
    await until(() => r.streams.length === i + 1)
    r.streams[i]!.write(ARRIVAL)
    await settle()
  }
  assert.equal(host.data().storage.unread, 1)
  assert.equal(host.callsOf('notifications.show').length, 1)

  // The message was taken: the next stream opens on an empty queue (heartbeat, no arrival), then a new one comes.
  r.streams[3]!.end()
  await until(() => r.streams.length === 5)
  r.streams[4]!.write(': heartbeat\n\n')
  await settle()
  assert.equal(host.data().storage.announced, false)
  r.streams[4]!.end()
  await until(() => r.streams.length === 6)
  r.streams[5]!.write(ARRIVAL)
  await until(() => host.data().storage.unread === 2)
  assert.equal(host.callsOf('notifications.show').length, 2)
})

test('two arrivals in one chunk count twice and type one line', async () => {
  const r = await relay()
  const { host } = await start(r, { state: () => 'done' })
  await until(() => r.streams.length === 1)
  r.streams[0]!.write(': heartbeat\n\n' + ARRIVAL + ARRIVAL)
  await until(() => host.data().storage.unread === 2)
  await settle()
  assert.equal(host.callsOf('terminal.sendText').length, 1)
})

test('an arrival racing a done event types one line', async () => {
  const r = await relay()
  const { host, w } = await start(r, { state: () => 'done' })
  await until(() => r.streams.length === 1)
  r.streams[0]!.write(': heartbeat\n\n' + ARRIVAL)
  await Promise.all([w.emit('agent.status.changed', status('done')), w.emit('agent.status.changed', status('done'))])
  await until(() => host.data().storage.unread === 1)
  await settle()
  assert.equal(host.callsOf('terminal.sendText').length, 1)
})

test('a line pending before a restart goes out when the worker starts', async () => {
  const r = await relay()
  const { host } = await start(r, { state: () => 'done', storage: { pending: true, unread: 1 } })
  await until(() => host.callsOf('terminal.sendText').length === 1)
  assert.equal(host.data().storage.pending, false)
})

test('a refused credential stops retrying and shows it', async () => {
  const r = await relay(401)
  const { host } = await start(r)
  await until(() => host.callsOf('statusBar.update').some((u) => (u as { tone?: string }).tone === 'danger'))
  await new Promise((res) => setTimeout(res, 1500))
  assert.equal(r.connects(), 1)
  assert.equal(host.callsOf('notifications.show').length, 1)
})

test('reconnects after the relay ends a stream', async () => {
  const r = await relay()
  const host = mockHost({ secrets: { credential: CRED }, storage: { relay: r.url } })
  const w = await mountWorker(main, { host })
  cleanup = async () => {
    await w.deactivate()
    await r.close()
  }
  await until(() => r.streams.length === 1)
  r.streams[0]!.end()
  await until(() => r.streams.length === 2)
  r.streams[1]!.write(ARRIVAL)
  await until(() => host.callsOf('notifications.show').length === 1)
  assert.deepEqual(host.callsOf('terminal.sendText'), []) // no target: notify only
})

test('importCredential copies the credential into secrets only, with one stream', async () => {
  const r = await relay()
  const folder = await mkdtemp(join(tmpdir(), 'kl-orca-plugin-'))
  await writeFile(join(folder, 'agent.json'), JSON.stringify({ relay: r.url, agent: 'agent_x', credential: CRED }))
  const host = mockHost({ settings: { agentFolder: folder } })
  const w = await mountWorker(main, { host })
  cleanup = async () => {
    await w.deactivate()
    await r.close()
  }
  // Two imports back to back must not leave two live streams.
  await Promise.all([w.command('importCredential'), w.command('importCredential')])
  assert.equal(host.data().secrets.credential, CRED)
  assert.equal(host.data().storage.relay, r.url)
  assert.ok(!JSON.stringify(host.data().storage).includes(CRED))
  await until(() => r.streams.length >= 1)
  await settle()
  assert.equal(r.streams.filter((s) => !s.writableEnded && !s.destroyed && !s.closed).length, 1)
})

test('refuses a plain-http relay off loopback', () => {
  assert.throws(() => main.relayBase('http://link.knowslog.com'))
  assert.equal(main.relayBase('https://link.knowslog.com/x'), 'https://link.knowslog.com')
})
