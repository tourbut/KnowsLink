// Test-only: bind a loopback port that fetch will actually dial.
import { once } from "node:events";
import type { AddressInfo, Server } from "node:net";

// WHATWG Fetch "bad ports" at or above 1024: fetch rejects them ("fetch failed", cause "bad port") without connecting.
// A host whose dynamic range starts low (Windows dev host here: 1024-15000) hands one to listen(0) about once in 700 binds,
// which failed a different test file on most full runs (SAR-MCP-TEST-FLAKE-001).
const BAD_PORTS = new Set([
  1719, 1720, 1723, 2049, 3659, 4045, 4190, 5060, 5061, 6000, 6566, 6665, 6666,
  6667, 6668, 6669, 6679, 6697, 10080,
]);

export async function listenLocal(server: Server): Promise<void> {
  for (;;) {
    server.listen(0, "127.0.0.1");
    await once(server, "listening");
    if (!BAD_PORTS.has((server.address() as AddressInfo).port)) return;
    server.close();
    await once(server, "close");
  }
}
