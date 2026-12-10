// A loopback SSE server stands in for the relay; mountWorker runs the worker as Orca does.
import { afterEach, assert, mockHost, mountWorker, test } from 'orca/testing'
import { createServer, type ServerResponse } from 'node:http'
import { mkdtemp, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import * as main from './worker'

const CRED = 'c'.repeat(43)
const ARRIVAL = 'event: arrival\ndata: {}\n\n'
const queued = (q: string) => `event: arrival\ndata: {"queue":"${q}"}\n\n`
const until = async (ok: () => boolean) => {
  for (let i = 0; i < 200 && !ok(); i++) await new Promise((r) => setTimeout(r, 10))
  assert.ok(ok())
}
const settle = () => new Promise((r) => setTimeout(r, 100))

let cleanup: (() => Promise<void>) | undefined
afterEach(async () => cleanup?.())

// code: what the relay answers each new connection with (200 streams, anything else refuses).
async function relay(code = 200) {
  const streams: ServerResponse[] = []
  const auth: (string | undefined)[] = []
  const arrival: (string | string[] | undefined)[] = []
  const marks: (string | string[] | undefined)[] = []
  let connects = 0
  const server = createServer((req, res) => {
    connects++
    auth.push(req.headers.authorization)
    arrival.push(req.headers['x-knowslink-arrival'])
    marks.push(req.headers['x-knowslink-arrival-marks'])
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
    arrival,
    marks,
    connects: () => connects,
    close: () =>
      new Promise<void>((r) => {
        server.closeAllConnections()
        server.close(() => r())
      })
  }
}

async function start(r: { url: string; close: () => Promise<void> }) {
  const host = mockHost({ secrets: { credential: CRED }, storage: { relay: r.url }, settings: { agentFolder: '' } })
  const w = await mountWorker(main, { host })
  cleanup = async () => {
    await w.deactivate()
    await r.close()
  }
  return { host, w }
}

test('arrival notifies and counts; pressing the item clears the count', async () => {
  const r = await relay()
  const { host, w } = await start(r)
  await until(() => r.streams.length === 1)
  assert.equal(r.auth[0], `Bearer ${CRED}`)

  r.streams[0]!.write(ARRIVAL)
  await until(() => host.callsOf('notifications.show').length === 1)
  await until(() => host.data().storage.unread === 1)
  const bar = host.callsOf('statusBar.update').at(-1) as { text: string }
  assert.equal(bar.text, 'KnowsLink 1')
  assert.equal(await w.command('clearUnread'), 'KnowsLink: 미확인 0')
  assert.equal(host.data().storage.unread, 0)
  assert.ok(!JSON.stringify(w.logs).includes(CRED))
  assert.deepEqual(w.refusals, [])
})

test('a queue repeated on each new stream counts once; a new message right after ready always counts', async () => {
  const r = await relay()
  const { host } = await start(r)
  await until(() => r.streams.length === 1)
  assert.equal(r.arrival[0], 'queue')
  r.streams[0]!.write(queued('1111111111111111'))
  await until(() => host.data().storage.unread === 1)

  // Relay lifetime ends while M1 is still queued: the next streams repeat the same set right after ready.
  for (let i = 1; i <= 3; i++) {
    r.streams[i - 1]!.end()
    await until(() => r.streams.length === i + 1)
    r.streams[i]!.write(queued('1111111111111111'))
    await settle()
  }
  assert.equal(host.data().storage.unread, 1)
  assert.equal(host.callsOf('notifications.show').length, 1)

  // Review repro: M1 was taken, a new stream opens on an empty queue and M2 arrives before the first heartbeat,
  // then the following stream repeats M2. M2 is announced exactly once.
  r.streams[3]!.end()
  await until(() => r.streams.length === 5)
  r.streams[4]!.write(queued('2222222222222222'))
  await until(() => host.data().storage.unread === 2)
  r.streams[4]!.end()
  await until(() => r.streams.length === 6)
  r.streams[5]!.write(queued('2222222222222222'))
  await settle()
  assert.equal(host.data().storage.unread, 2)
  assert.equal(host.callsOf('notifications.show').length, 2)
})

test('two arrivals in one chunk count twice', async () => {
  const r = await relay()
  const { host } = await start(r)
  await until(() => r.streams.length === 1)
  r.streams[0]!.write(': heartbeat\n\n' + ARRIVAL + ARRIVAL)
  await until(() => host.data().storage.unread === 2)
  await settle()
  assert.equal(host.data().storage.unread, 2)
  assert.equal(host.callsOf('notifications.show').length, 2)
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

test('a refused connection logs the origin and the socket error code, never the credential', async () => {
  const r = await relay()
  await r.close() // Nothing listens on that port any more.
  const host = mockHost({ secrets: { credential: CRED }, storage: { relay: r.url } })
  const w = await mountWorker(main, { host })
  cleanup = () => w.deactivate()
  await until(() => w.logs.some((l) => l.includes('ECONNREFUSED')))
  const line = w.logs.find((l) => l.includes('ECONNREFUSED'))!
  assert.ok(line.startsWith(`stream ${r.url}: `), line)
  assert.ok(!JSON.stringify(w.logs).includes(CRED))
})

test('failure names a fetch-style TypeError cause', () => {
  const e = new TypeError('fetch failed', { cause: Object.assign(new Error('unable to get local issuer certificate'), { code: 'UNABLE_TO_GET_ISSUER_CERT_LOCALLY' }) })
  assert.equal(main.failure(e), 'TypeError fetch failed cause: UNABLE_TO_GET_ISSUER_CERT_LOCALLY unable to get local issuer certificate')
  assert.equal(main.failure(Object.assign(new Error('relay HTTP 503'), { status: 503 })), 'HTTP 503')
})

test('with marks only an unseen message counts: a shrinking or repeated set does not', async () => {
  const marked = (q: string, marks: string) => `event: arrival\ndata: {"queue":"${q}"}\nqueued: ${marks}\n\n`
  const r = await relay()
  const { host } = await start(r)
  await until(() => r.streams.length === 1)
  assert.equal(r.marks[0], '1')
  const s = r.streams[0]!
  s.write(marked('1111111111111111', 'aaaaaaaa,bbbbbbbb'))
  await until(() => host.data().storage.unread === 1)
  s.write(marked('2222222222222222', 'bbbbbbbb')) // {a,b} then {b}: a was leased.
  s.write(marked('2222222222222222', 'bbbbbbbb')) // The same set again.
  await settle()
  assert.equal(host.data().storage.unread, 1)
  s.write(marked('3333333333333333', 'bbbbbbbb,cccccccc')) // {b} then {b,c}: c is new.
  await until(() => host.data().storage.unread === 2)
  // A relay without marks keeps the digest rule: the same digest is a repeat, a new one counts.
  s.write(queued('3333333333333333'))
  await settle()
  assert.equal(host.data().storage.unread, 2)
  s.write(queued('4444444444444444'))
  await until(() => host.data().storage.unread === 3)
  await settle()
  assert.equal(host.callsOf('notifications.show').length, 3)
})
