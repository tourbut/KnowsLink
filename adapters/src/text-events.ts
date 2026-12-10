// Relay arrival events (SSE) for TextTransport.listen: relay error mapping, then only `ready`/`arrival` signals within size caps.
import { relayHttpError } from "./core.js";

export async function readArrivalStream(
  response: Response,
  onSignal: (kind: "ready" | "arrival") => void,
  signal: AbortSignal,
): Promise<void> {
  if (!response.ok) {
    // shortcut: reads only the first body chunk (relay error JSON is tiny); read on if a code ever arrives split.
    const reader = response.body?.getReader();
    const first = await reader?.read().catch(() => null);
    await reader?.cancel().catch(() => undefined);
    let error: unknown = null;
    try {
      error = JSON.parse(
        Buffer.from(first?.value?.subarray(0, 4096) ?? []).toString("utf8"),
      );
    } catch {
      // Non-JSON edge pages keep the status alone, as in request().
    }
    throw relayHttpError(response.status, error);
  }
  if (!response.headers.get("content-type")?.startsWith("text/event-stream")) {
    await response.body?.cancel();
    throw new Error("invalid arrival stream");
  }
  const reader = response.body?.getReader();
  if (!reader) throw new Error("empty arrival stream");
  const decoder = new TextDecoder("utf-8", { fatal: true });
  let buffer = "";
  let bytes = 0;
  const aborted = new Promise<never>((_resolve, reject) => {
    if (signal.aborted) reject(signal.reason);
    signal.addEventListener("abort", () => reject(signal.reason), {
      once: true,
    });
  });
  aborted.catch(() => undefined);
  try {
    while (true) {
      const chunk = await Promise.race([reader.read(), aborted]);
      if (chunk.done) return;
      bytes += chunk.value.byteLength;
      buffer += decoder.decode(chunk.value, { stream: true });
      if (bytes > 65536 || buffer.length > 4096)
        throw new Error("arrival stream too large");
      buffer = buffer.replace(/\r\n/g, "\n");
      let end: number;
      while ((end = buffer.indexOf("\n\n")) >= 0) {
        const frame = buffer.slice(0, end);
        buffer = buffer.slice(end + 2);
        const kind = /^event: (ready|arrival)\ndata: \{\}$/.exec(frame)?.[1];
        if (kind) onSignal(kind as "ready" | "arrival");
        else if (!frame.startsWith(":"))
          throw new Error("invalid arrival signal");
      }
    }
  } finally {
    await reader.cancel();
  }
}
