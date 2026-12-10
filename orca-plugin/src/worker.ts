// Hears the relay's arrival doorbell (GET /v1/text/events) and turns knowslink.text.arrived into an Orca notification,
// and a status bar unread count. Bodies never pass here.
import type { OrcaWorkerApi } from 'orca/worker'
import { readFile } from 'node:fs/promises'
import { request as httpRequest } from 'node:http'
import { request as httpsRequest } from 'node:https'
import { homedir } from 'node:os'
import { join } from 'node:path'

// Must match adapters/src/text.ts memberTransport.
const CREDENTIAL = /^[A-Za-z0-9_-]{43}$/
// The relay sends a heartbeat every 15 s; silence past this means a dead connection.
const IDLE_MS = 65000

// https only; plain http only on loopback, for tests.
export function relayBase(value: string): string {
  const u = new URL(value)
  if (u.protocol === 'https:' || (u.protocol === 'http:' && ['127.0.0.1', 'localhost', '[::1]'].includes(u.hostname)))
    return u.origin
  throw new Error('invalid relay')
}

// One SSE connection; calls onEvent with each frame's event name ('' for a comment such as the heartbeat), its
// queue digest and its queued: line (sorted short hashes, one per queued message). The headers ask the relay to name
// the queued set, so a repeat on a new stream is recognisable.
// node:http(s), not fetch: Orca's worker runtime differs by platform (undici, web streams), and a fetch TypeError
// hides its cause. http.request never follows a redirect, so a 3xx fails like any other non-200.
export function listen(
  base: string,
  credential: string,
  onEvent: (name: string, queue?: string, marks?: string) => void,
  signal: AbortSignal
): Promise<void> {
  return new Promise((resolve, reject) => {
    const u = new URL('/v1/text/events', base)
    const req = (u.protocol === 'https:' ? httpsRequest : httpRequest)(
      u,
      { signal, headers: { Authorization: `Bearer ${credential}`, Accept: 'text/event-stream', 'X-Knowslink-Arrival': 'queue', 'X-Knowslink-Arrival-Marks': '1' } },
      (res) => {
        if (res.statusCode !== 200 || !String(res.headers['content-type'] ?? '').startsWith('text/event-stream')) {
          res.resume()
          reject(Object.assign(new Error(`relay HTTP ${res.statusCode}`), { status: res.statusCode }))
          return
        }
        res.setEncoding('utf8')
        let buffer = ''
        res.on('data', (chunk: string) => {
          buffer = (buffer + chunk).replace(/\r\n/g, '\n')
          for (let i = buffer.indexOf('\n\n'); i >= 0; i = buffer.indexOf('\n\n')) {
            const frame = buffer.slice(0, i)
            buffer = buffer.slice(i + 2)
            onEvent(
              /^event: ?(.*)$/m.exec(frame)?.[1]?.trim() ?? '',
              /^data: ?\{"queue":"([0-9a-f]{16})"\}$/m.exec(frame)?.[1],
              /^queued: ?([0-9a-f]{8}(?:,[0-9a-f]{8})*)$/m.exec(frame)?.[1]
            )
          }
          if (buffer.length > 4096) req.destroy(new Error('arrival stream too large'))
        })
        res.on('end', () => resolve())
        res.on('error', reject)
        res.on('close', () => resolve()) // After end or error the promise is already settled.
      }
    )
    req.on('error', reject)
    req.end()
  })
}

// What failed, for the log: status, error code and message of the error and its cause. Never the credential:
// these come from the socket, TLS or DNS layer, which never sees the Authorization header.
export function failure(e: unknown): string {
  const x = e as { status?: number; name?: string; code?: string; message?: string; cause?: { code?: string; message?: string } }
  if (x.status) return `HTTP ${x.status}`
  const part = (v?: { code?: string; message?: string }) => [v?.code, v?.message?.slice(0, 160)].filter(Boolean).join(' ')
  return [x.name, part(x), x.cause && `cause: ${part(x.cause)}`].filter(Boolean).join(' ')
}

// The folder the installed Orca watch uses (defaults.json), unless the setting names one.
async function agentFolder(setting: unknown): Promise<string> {
  if (typeof setting === 'string' && setting.trim()) return setting.trim()
  const root =
    process.platform === 'win32'
      ? join(process.env.LOCALAPPDATA ?? '', 'KnowsLink')
      : join(process.env.XDG_DATA_HOME || join(homedir(), '.local', 'share'), 'knowslink')
  const d = JSON.parse(await readFile(join(root, 'orca', 'defaults.json'), 'utf8')) as { KNOWSLINK_AGENT_FOLDER?: string }
  if (!d.KNOWSLINK_AGENT_FOLDER) throw new Error('no agent folder: set agentFolder')
  return d.KNOWSLINK_AGENT_FOLDER
}

let shutdown: (() => void) | undefined

export default function activate(orca: OrcaWorkerApi): void {
  let controller: AbortController | undefined
  let retry: ReturnType<typeof setTimeout> | undefined
  let failures = 0
  let generation = 0
  let stopped = false
  // Arrivals and clears run one at a time, so two arrivals never read the same count.
  let chain: Promise<unknown> = Promise.resolve()
  const serial = (f: () => Promise<unknown>) => {
    chain = chain.then(f).catch((e: Error) => orca.log(`failed: ${e.message}`))
    return chain
  }

  const count = async () => Number(await orca.storage.get('unread')) || 0
  const showCount = (n: number) =>
    orca.host
      .call('statusBar.update', {
        id: 'unread',
        text: n ? `KnowsLink ${n}` : 'KnowsLink',
        tone: n ? 'accent' : 'neutral',
        tooltip: `KnowsLink: 미확인 ${n}`
      })
      .catch(() => undefined)

  async function arrived(): Promise<void> {
    const n = (await count()) + 1
    await orca.storage.set('unread', n)
    void showCount(n)
    void orca.host.call('notifications.show', { title: 'KnowsLink', body: '새 메시지가 도착했습니다.' }).catch(() => undefined)
  }

  async function connect(): Promise<void> {
    const g = ++generation
    clearTimeout(retry)
    controller?.abort()
    if (stopped) return
    const credential = await orca.secrets.get('credential')
    const relay = await orca.storage.get('relay')
    // A later connect() started while this one awaited: it owns the stream.
    if (g !== generation || stopped) return
    if (!credential || typeof relay !== 'string') return // Waits for importCredential.
    const c = new AbortController()
    controller = c
    let idled = false
    const arm = () =>
      setTimeout(() => {
        idled = true
        c.abort()
      }, IDLE_MS)
    let idle = arm()
    try {
      await listen(
        relayBase(relay),
        credential,
        (name, queue, marks) => {
          clearTimeout(idle)
          idle = arm()
          failures = 0
          if (name !== 'arrival') return
          // Each new stream (relay lifetime 55 s) repeats the queued set, and a lease shrinks it: only a mark not seen
          // in the last set is a new message. A relay without marks falls back to the digest, which also counts a shrink.
          // shortcut: a relay without the digest gets every arrival counted, repeats included, until it is deployed.
          void serial(async () => {
            const known = await orca.storage.get(marks ? 'marks' : 'queue')
            if (queue) await orca.storage.set('queue', queue)
            if (marks) {
              await orca.storage.set('marks', marks)
              const seen = String(known ?? '').split(',')
              if (marks.split(',').every((m) => seen.includes(m))) return
            } else if (queue && queue === known) return
            await arrived()
          })
        },
        c.signal
      )
    } catch (e) {
      const status = (e as { status?: number }).status
      if (status === 401 || status === 403) {
        // A revoked credential never heals by retrying: stop until importCredential.
        orca.log(`stream: ${status}, stopped`)
        void orca.host
          .call('statusBar.update', { id: 'unread', text: 'KnowsLink 연결 끊김', tone: 'danger', tooltip: 'KnowsLink: 연결 자격을 다시 가져오세요' })
          .catch(() => undefined)
        void orca.host
          .call('notifications.show', { title: 'KnowsLink', body: '연결 자격이 거절되었습니다. 연결 자격을 다시 가져오세요.' })
          .catch(() => undefined)
        return
      }
      if (!idled) failures++
      // relay is the stored origin, never a secret; failure() carries no request header.
      if (!c.signal.aborted) orca.log(`stream ${relay}: ${failure(e)}`)
    } finally {
      clearTimeout(idle)
    }
    if (stopped || g !== generation) return
    // The relay ends each stream after its lifetime; reconnect at once after a clean end, back off after failures.
    retry = setTimeout(() => void connect(), failures ? Math.min(60000, 1000 * 2 ** Math.min(failures, 6)) : 0)
  }

  orca.commands.register('importCredential', async () => {
    const folder = await agentFolder(await orca.settings.get('agentFolder'))
    const a = JSON.parse(await readFile(join(folder, 'agent.json'), 'utf8')) as { relay?: string; credential?: string; agent?: string }
    if (!a.credential || !CREDENTIAL.test(a.credential) || !a.relay) throw new Error('invalid agent.json')
    await orca.secrets.set('credential', a.credential)
    await orca.storage.set('relay', relayBase(a.relay))
    void count().then(showCount)
    void connect()
    return `KnowsLink: ${a.agent ?? 'agent'} 연결 자격을 가져왔습니다.`
  })

  orca.commands.register('clearUnread', async () => {
    await serial(() => orca.storage.set('unread', 0))
    void showCount(0)
    return 'KnowsLink: 미확인 0'
  })

  shutdown = () => {
    stopped = true
    clearTimeout(retry)
    controller?.abort()
  }
  void count().then(showCount)
  void connect()
}

export function deactivate(): void {
  shutdown?.()
}
