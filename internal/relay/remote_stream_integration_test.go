//go:build integration

// MCP Events push (events/stream) on the internal API over real HTTP and Postgres LISTEN: admission refusals, the
// active/event/heartbeat/terminated frames, the per-agent cap and cleanup.
package relay

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInternalEventStream(t *testing.T) {
	b := newBlackbox(t)
	secret := strings.Repeat("k", 40)
	srv := httptest.NewUnstartedServer(b.s.InternalHandler(secret))
	// Streams outlive the server's normal 10s write timeout.
	srv.Config.WriteTimeout = 10 * time.Second
	srv.Start()
	defer srv.Close()
	const path = "/internal/mcp/events/stream"
	token := b.mint()
	beta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/events":{}}}}`
	body := func(params, meta string) string {
		return `{"id":"s1","params":{` + params + meta + `}}`
	}
	refusal := func(r mcpReply, reason string) {
		t.Helper()
		e, _ := r.body["error"].(map[string]any)
		if r.status != 200 || e == nil || e["data"].(map[string]any)["reason"] != reason {
			r.fail(t, "stream refusal "+reason)
		}
	}
	if r := b.do("POST", srv.URL+path, "wrong", body(`"name":"knowslink.text.arrived",`, beta), InternalSecretHeader, secret); r.status != 401 || r.header.Get("WWW-Authenticate") != remoteChallenge() {
		r.fail(t, "stream without a valid token")
	}
	undeclared := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`
	refusal(b.do("POST", srv.URL+path, token, body(`"name":"knowslink.text.arrived",`, undeclared), InternalSecretHeader, secret), "unsupported_method")
	refusal(b.do("POST", srv.URL+path, token, body(`"name":"knowslink.text.arrived",`, `"_meta":{}`), InternalSecretHeader, secret), "unsupported_method")
	refusal(b.do("POST", srv.URL+path, token, body(`"name":"other",`, beta), InternalSecretHeader, secret), "invalid_schema")
	refusal(b.do("POST", srv.URL+path, token, body(`"name":"knowslink.text.arrived","arguments":{"x":1},`, beta), InternalSecretHeader, secret), "invalid_schema")

	type frame struct {
		raw string
		m   map[string]any
	}
	open := func() (chan frame, context.CancelFunc) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		req, _ := http.NewRequestWithContext(ctx, "POST", srv.URL+path, strings.NewReader(body(`"name":"knowslink.text.arrived","cursor":null,"heartbeatMs":1000,`, beta)))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set(InternalSecretHeader, secret)
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "text/event-stream" {
			cancel()
			t.Fatal("stream admission", err)
		}
		frames := make(chan frame, 16)
		go func() {
			defer close(frames)
			defer res.Body.Close()
			scan := bufio.NewScanner(res.Body)
			for scan.Scan() {
				if data, ok := strings.CutPrefix(scan.Text(), "data: "); ok {
					f := frame{raw: data}
					_ = json.Unmarshal([]byte(data), &f.m)
					frames <- f
				}
			}
		}()
		t.Cleanup(cancel)
		return frames, cancel
	}
	next := func(frames chan frame, method string) map[string]any {
		t.Helper()
		select {
		case f, ok := <-frames:
			if !ok || f.m["method"] != method || f.m["jsonrpc"] != "2.0" {
				t.Fatalf("want %s, got %q", method, f.raw)
			}
			p := f.m["params"].(map[string]any)
			if p["_meta"].(map[string]any)[remoteStreamKey] != "s1" {
				t.Fatal("frame without the subscription id", f.raw)
			}
			return p
		case <-time.After(15 * time.Second):
			t.Fatal("missing frame", method)
		}
		return nil
	}
	frames, _ := open()
	active := next(frames, "notifications/events/active")
	if active["heartbeatMs"] != float64(5000) || active["truncated"] != false || !strings.HasPrefix(active["cursor"].(string), "cur_") {
		t.Fatal("active", active)
	}
	// Two streams per agent: a third is refused, and a closed one frees its slot.
	second, closeSecond := open()
	next(second, "notifications/events/active")
	refusal(b.do("POST", srv.URL+path, token, body(`"name":"knowslink.text.arrived",`, beta), InternalSecretHeader, secret), "capacity")
	closeSecond()

	// One arrival: metadata only, a new cursor, then the heartbeat carries that cursor.
	var agent string
	b.s.mutateState(t, func(st *State) {
		now := time.Now().UTC()
		_, i, _ := st.remotePrincipal(token, blackboxOrigin+"/mcp", now)
		agent = i.Agent
		pub, key, _ := ed25519.GenerateKey(rand.Reader)
		st.Owners["sender"] = &Owner{Active: true}
		st.Members["sender"] = &Member{Owner: "sender", Active: true}
		st.Agents["agent_sender"] = &Agent{Owner: "sender", Keys: map[string]*Key{"key1": {Public: pub, Credential: hashToken("agent_sender")}}}
		st.Pairs[pairID("agent_sender", agent)] = &Pair{A: "agent_sender", B: agent, State: "active", Generation: 1}
		text := signedText(firstID, "agent_sender", agent, "stream-key-0001", "", "secret body never streamed", now.Add(180*time.Second), key)
		if _, err := st.ingestPublicText("agent_sender", text, now); err != nil {
			t.Fatal(err)
		}
	})
	event := next(frames, "notifications/events/event")
	raw, _ := json.Marshal(event)
	if event["name"] != remoteEvent || event["cursor"] == active["cursor"] || !strings.Contains(string(raw), `"data":{"arrival":true}`) || strings.Contains(string(raw), "secret body") || strings.Contains(string(raw), "agent_sender") || strings.Contains(string(raw), firstID) {
		t.Fatal("event", string(raw))
	}
	if beat := next(frames, "notifications/events/heartbeat"); beat["cursor"] != event["cursor"] {
		t.Fatal("heartbeat cursor", beat)
	}
	// Revoking the installation ends the subscription: terminated, then the final result.
	b.s.mutateState(t, func(st *State) { st.dropInstalls(agent) })
	if e := next(frames, "notifications/events/terminated")["error"].(map[string]any); e["code"] != float64(-32024) {
		t.Fatal("terminated", e)
	}
	select {
	case f := <-frames:
		if f.m["id"] != "s1" || f.m["result"].(map[string]any)["resultType"] != "complete" {
			t.Fatal("final result", f.raw)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("missing final result")
	}
	if _, ok := <-frames; ok {
		t.Fatal("stream stayed open after the final result")
	}
	// Both admissions are released.
	deadline := time.Now().Add(5 * time.Second)
	for {
		n := 0
		b.s.mutateState(t, func(st *State) { n = len(st.Streams) })
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stream admissions not released", n)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// An admission whose save fails after its closure answers the error and stops: no SSE follows the JSON error.
func TestInternalEventStreamCommitFailure(t *testing.T) {
	b := newBlackbox(t)
	secret := strings.Repeat("k", 40)
	srv := httptest.NewServer(b.s.InternalHandler(secret))
	defer srv.Close()
	token := b.mint()
	// Only the stream admission saves Streams, so this trigger fails that save after its closure succeeded.
	exec := func(sql string) {
		t.Helper()
		if _, err := b.s.Pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE FUNCTION refuse_stream_save() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.state::text LIKE '%"Streams"%' THEN RAISE EXCEPTION 'refused'; END IF; RETURN NEW; END $$`)
	exec(`CREATE TRIGGER refuse_stream_save BEFORE UPDATE ON relay_state FOR EACH ROW EXECUTE FUNCTION refuse_stream_save()`)
	defer exec(`DROP TRIGGER refuse_stream_save ON relay_state; DROP FUNCTION refuse_stream_save()`)
	body := `{"id":"s1","params":{"name":"knowslink.text.arrived","cursor":null,"heartbeatMs":1000,"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/events":{}}}}}}`
	req, _ := http.NewRequest("POST", srv.URL+"/internal/mcp/events/stream", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(InternalSecretHeader, secret)
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil || strings.Contains(string(raw), "data:") || !strings.Contains(string(raw), "unavailable") {
		t.Fatalf("commit failure kept streaming: %v %q", err, raw)
	}
}
