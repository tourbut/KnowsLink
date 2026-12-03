// MCP Events push (events/stream) for the Rust /mcp shell: one long internal request per subscription, admitted like
// GET /v1/text/events and then streamed outside the 10s request deadline as arrival-only SSE notifications.
package relay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

const (
	// remoteStreamLife bounds one stream (and its Streams admission); the client reconnects with its cursor.
	remoteStreamLife = 10 * time.Minute
	remoteStreamBeat = 30 * time.Second
	remoteStreamKey  = "io.modelcontextprotocol/subscriptionId"
)

// remoteStreamBeatFor grants the client's suggested heartbeat within [5s, 30s]; 30s is the spec's default.
func remoteStreamBeatFor(ms *int64) time.Duration {
	if ms == nil {
		return remoteStreamBeat
	}
	return min(max(time.Duration(*ms)*time.Millisecond, 5*time.Second), remoteStreamBeat)
}

// internalEventStream answers a refusal as the other internal calls do (401 challenge, 503 or 200 {error}); an admitted
// stream is text/event-stream whose data frames are whole JSON-RPC messages the shell forwards unchanged.
func (s *Service) internalEventStream(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID     json.RawMessage `json:"id"`
		Params json.RawMessage `json:"params"`
	}
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments,omitempty"`
		Cursor    *string         `json:"cursor,omitempty"`
		MaxAge    *int64          `json:"maxAgeMs,omitempty"`
		Heartbeat *int64          `json:"heartbeatMs,omitempty"`
		Meta      json.RawMessage `json:"_meta,omitempty"`
	}
	o, stream := s.remoteOrigin(), randomToken()
	install, agent, life := "", "", time.Duration(0)
	s.boundedHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authed := false
		value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			id, i, e := st.remotePrincipal(bearer(r), o+"/mcp", now)
			if authed = e == nil; !authed {
				return nil, e
			}
			if Strict(httpBody(r), &in) != nil || len(in.ID) == 0 || string(in.ID) == "null" || Strict(in.Params, &p) != nil || p.Name != remoteEvent || (len(p.Arguments) > 0 && !remoteEmpty(p.Arguments)) || (p.Heartbeat != nil && *p.Heartbeat < 1) {
				return nil, fault("invalid_schema")
			}
			if !internalModern(in.Params) || !remoteDeclaresEvents(in.Params) {
				return nil, fault("unsupported_method")
			}
			// Ending with the access token lets the client reconnect with its refreshed one instead of being cut off.
			life = min(remoteStreamLife, st.Remote.Tokens[hashToken(bearer(r))].Exp.Sub(now))
			if e = st.enterStream(stream, i.Agent, now, life, true); e != nil {
				return nil, e
			}
			install = id
			return i.Agent, nil
		})
		if o == "" || !authed {
			remoteDenied(w, o, err)
			return
		}
		if err != nil {
			internalReply(w, nil, err)
			return
		}
		// Only a committed admission streams, as in textEvents.
		agent = value.(string)
	})).ServeHTTP(w, r)
	if agent == "" {
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
		defer cancel()
		_, _ = s.transaction(ctx, func(st *State, _ time.Time) (any, error) { delete(st.Streams, stream); return nil, nil })
	}()
	ctx, cancel := context.WithTimeout(r.Context(), life)
	defer cancel()
	if s.Stopping != nil {
		defer context.AfterFunc(s.Stopping, cancel)()
	}
	conn, release, err := s.listen(ctx)
	defer release()
	if err != nil {
		internalReply(w, nil, fault("unavailable"))
		return
	}
	write := sseWriter(w)
	if write == nil {
		return
	}
	meta := map[string]json.RawMessage{remoteStreamKey: in.ID}
	send := func(message map[string]any) error {
		message["jsonrpc"] = "2.0"
		raw, _ := json.Marshal(message)
		return write("data: " + string(raw) + "\n\n")
	}
	notify := func(method string, params map[string]any) error {
		params["_meta"] = meta
		return send(map[string]any{"method": method, "params": params})
	}
	// The final StreamEventsResult, sent only when this side ends the stream.
	finish := func() {
		_ = send(map[string]any{"id": in.ID, "result": map[string]any{"resultType": "complete", "_meta": meta}})
	}
	beat, last, first := remoteStreamBeatFor(p.Heartbeat), p.Cursor, true
	for {
		readCtx, readDone := context.WithTimeout(ctx, 3*time.Second)
		st, now, err := s.readEvents(readCtx, conn)
		readDone()
		if err != nil || st.HumanModel > 1 || st.HumanModel < 0 {
			return
		}
		if _, e := st.remoteInstall(install, now); e != nil {
			_ = notify("notifications/events/terminated", map[string]any{"error": map[string]any{"code": -32024, "message": "Forbidden", "data": map[string]string{"reason": "access_revoked"}}})
			finish()
			return
		}
		if principal, _, e := st.remotePrincipal(bearer(r), o+"/mcp", now); e != nil || principal != install {
			// A rotated or expired token is not a revoked installation: end cleanly so the client reconnects.
			finish()
			return
		}
		pending := st.eventPending(agent, now)
		cursor := "cur_" + hashToken(install+"\x00"+pending)
		if first && notify("notifications/events/active", map[string]any{"cursor": cursor, "truncated": false, "heartbeatMs": beat.Milliseconds()}) != nil {
			return
		}
		first = false
		// Like events/poll: a null cursor starts from now; a changed non-empty waiting set is one arrival.
		if last != nil && *last != cursor && pending != "" {
			if notify("notifications/events/event", map[string]any{"eventId": "evt_" + hashToken(cursor), "name": remoteEvent, "timestamp": now.UTC().Format(time.RFC3339Nano), "data": map[string]bool{"arrival": true}, "cursor": cursor}) != nil {
				return
			}
		}
		last = &cursor
		for {
			waitCtx, waitDone := context.WithTimeout(ctx, beat)
			_, err = conn.WaitForNotification(waitCtx)
			waitDone()
			if ctx.Err() != nil {
				finish()
				return
			}
			if errors.Is(err, context.DeadlineExceeded) {
				if notify("notifications/events/heartbeat", map[string]any{"cursor": cursor}) != nil {
					return
				}
				continue
			}
			if err != nil {
				return
			}
			break
		}
	}
}
