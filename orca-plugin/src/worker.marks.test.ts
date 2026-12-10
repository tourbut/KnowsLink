// With the relay's queued: marks, only a message the last set did not hold counts; without them the digest rule stays.
import { afterEach, assert, mockHost, mountWorker, test } from 'orca/testing'
import { createServer, type ServerResponse } from 'node:http'
import * as main from './worker'

const until = async (ok: () => boolean) => {
  for (let i = 0; i < 200 && !ok(); i++) await new Promise((r) => setTimeout(r, 10))
  assert.ok(ok())
}
const settle = () => new Promise((r) => setTimeout(r, 100))
const queued = (q: string) => `event: arrival\ndata: {"queue":"${q}"}\n\n`
const marked = (q: string, marks: string) => `event: arrival\ndata: {"queue":"${q}"}\nqueued: ${marks}\n\n`

let cleanup: (() => Promise<void>) | undefined
afterEach(async () => cleanup?.())

test('with marks only an unseen message counts: a shrinking or repeated set does not', async () => {
  const streams: ServerResponse[] = []
  const headers: { arrival?: string | string[]; marks?: string | string[] }[] = []
  const server = createServer((req, res) => {
    headers.push({ arrival: req.headers['x-knowslink-arrival'], marks: req.headers['x-knowslink-arrival-marks'] })
    res.writeHead(200, { 'content-type': 'text/event-stream' })
    res.write('event: ready\ndata: {}\n\n')
    streams.push(res)
  })
  await new Promise<void>((r) => server.listen(0, '127.0.0.1', r))
  const url = `http://127.0.0.1:${(server.address() as { port: number }).port}`
  const host = mockHost({ secrets: { credential: 'c'.repeat(43) }, storage: { relay: url }, settings: { agentFolder: '' } })
  const w = await mountWorker(main, { host })
  cleanup = async () => {
    await w.deactivate()
    server.closeAllConnections()
    await new Promise<void>((r) => server.close(() => r()))
  }
  await until(() => streams.length === 1)
  assert.deepEqual(headers[0], { arrival: 'queue', marks: '1' })
  const s = streams[0]!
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
