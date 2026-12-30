// Remote MCP tools use OAuth installation authority and the existing signed text, lease, persist and ACK rules.
package relay

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

type remoteRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// remoteRefusal is a refusal whose JSON-RPC code is not the default -32602 "Request refused".
type remoteRefusal struct {
	code    int
	message string
	reason  error
}

func (e remoteRefusal) Error() string { return e.reason.Error() }

// remoteErrorObject is the JSON-RPC error object of a refusal; /mcp and the internal API send the same one.
func remoteErrorObject(err error) map[string]any {
	code, message := -32602, "Request refused"
	if r, ok := err.(remoteRefusal); ok {
		code, message = r.code, r.message
	} else if err.Error() == "unavailable" || err.Error() == "abnormal_clock" { // a failed commit is ambiguous, so a repeat must be recognisable
		message += ": a temporary server problem. Try again shortly; repeat a send with the same idempotency_key and content."
	}
	return map[string]any{"code": code, "message": message, "data": map[string]string{"reason": err.Error()}}
}

func remoteResult(w http.ResponseWriter, id json.RawMessage, v any, err error) {
	out := map[string]any{"jsonrpc": "2.0", "id": id}
	if err != nil {
		out["error"] = remoteErrorObject(err)
	} else {
		out["result"] = v
	}
	writeJSON(w, 200, out)
}

func (s *Service) remoteMCP(w http.ResponseWriter, r *http.Request) {
	o := s.remoteOrigin()
	var in remoteRequest
	// A 4096-byte text can need the whole raw envelope budget once a host JSON-escapes it.
	// Only a file's bytes may pass it (fileBody); boundedHTTP has read and bounded the body.
	raw, err := io.ReadAll(r.Body)
	if err == nil {
		err = Strict(raw, &in)
	}
	if len(raw) > rawEnvelopeLimit {
		if tool, _, _ := remoteCallParams(in.Params, ""); in.Method != "tools/call" || tool != fileToolPrefix+"send" {
			respond(w, nil, fault("invalid_json"))
			return
		}
	}
	if err != nil || in.JSONRPC != "2.0" || len(in.Method) > 128 {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	modern, ok := remoteEra(w, r, in)
	if !ok {
		return
	}
	var install string
	_, err = s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		var e error
		install, _, e = st.remotePrincipal(bearer(r), o+"/mcp", now)
		return nil, e
	})
	if o == "" || err != nil {
		remoteDenied(w, o, err)
		return
	}
	if len(in.ID) == 0 {
		if in.Method == "notifications/initialized" {
			w.WriteHeader(202)
			return
		}
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	// A modern client tells an absent method from a refusal by 404 -32601; a legacy client keeps the refusal reason.
	if modern && !slices.Contains(remoteModernMethods, in.Method) {
		remoteError(w, 404, in.ID, -32601, "Method not found", nil)
		return
	}
	if in.Method == "events/subscribe" || in.Method == "events/unsubscribe" {
		v, err := s.remoteSubscription(r, install, in, modern)
		remoteReply(w, in, modern, v, err)
		return
	}
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, i, e := st.remotePrincipal(bearer(r), o+"/mcp", now)
		if e != nil || id != install {
			return nil, fault("invalid_auth")
		}
		switch in.Method {
		case "initialize":
			var p struct {
				Protocol     string          `json:"protocolVersion"`
				Capabilities json.RawMessage `json:"capabilities"`
				Client       json.RawMessage `json:"clientInfo"`
			}
			if Strict(in.Params, &p) != nil {
				return nil, fault("invalid_schema")
			}
			// The spec has the server answer the requested revision when it serves it, so an older client is not forced up.
			version := "2025-11-25"
			if slices.Contains(remoteVersions, p.Protocol) {
				version = p.Protocol
			}
			return map[string]any{"protocolVersion": version, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": remoteServerInfo}, nil
		case "server/discover":
			return map[string]any{"resultType": "complete", "supportedVersions": []string{remoteModern}, "capabilities": map[string]any{"tools": map[string]any{}, "events": map[string]any{}, "extensions": map[string]any{remoteEventsExtension: map[string]any{}}}, "serverInfo": remoteServerInfo, "instructions": remoteInstructions}, nil
		case "ping":
			return map[string]any{}, nil
		case "tools/list":
			return map[string]any{"tools": remoteTools()}, nil
		case "events/list":
			return s.remoteEventList(in.Params, modern, false), nil
		case "events/poll":
			return st.remotePoll(id, i, in.Params, now)
		case "tools/call":
			return s.remoteToolCall(st, i, in.Params, "", now)
		default:
			return nil, fault("unsupported_method")
		}
	})
	v, err = runAfterCommit(r.Context(), v, err)
	remoteReply(w, in, modern, v, err)
}

// remoteDenied answers a failed /mcp principal check: a store failure stays a retryable 503 (never a reason for the host
// to drop its tokens), anything else is the OAuth challenge.
func remoteDenied(w http.ResponseWriter, origin string, err error) {
	if err != nil && statusFor(err) == 503 {
		respond(w, nil, err)
		return
	}
	challenge := fmt.Sprintf(`Bearer resource_metadata="%s/.well-known/oauth-protected-resource", scope="%s", error="invalid_token", error_description="Connect your Google account"`, origin, remoteScope)
	w.Header().Set("WWW-Authenticate", challenge)
	writeJSON(w, 401, map[string]string{"error": "invalid_token"})
}

// remoteCallParams reads tools/call params; a non-empty name must match params.name (the internal API's path).
func remoteCallParams(params json.RawMessage, name string) (tool string, args json.RawMessage, err error) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		Meta      json.RawMessage `json:"_meta,omitempty"`
	}
	if Strict(params, &p) != nil || (name != "" && p.Name != name) {
		return "", nil, fault("invalid_schema")
	}
	return p.Name, p.Arguments, nil
}

// remoteCall runs tools/call params for installation i inside the caller's transaction.
func (st *State) remoteCall(i *remoteInstall, params json.RawMessage, name string, now time.Time) (any, error) {
	tool, args, e := remoteCallParams(params, name)
	if e != nil {
		return nil, e
	}
	value, e := st.remoteTool(i, tool, args, now)
	if e != nil {
		return nil, e
	}
	return remoteToolResult(value), nil
}

func remoteToolResult(value any) any {
	raw, _ := json.Marshal(value)
	_, refused := value.(remoteChoice)
	return map[string]any{"content": []any{map[string]string{"type": "text", "text": string(raw)}}, "structuredContent": value, "isError": refused}
}

// afterCommit is tool work that must not hold the relay row lock. The transaction returning it has verified the token; a
// revocation that commits later stops the next call, as it does for an answer already on the wire.
type afterCommit func(context.Context) (any, error)

func runAfterCommit(ctx context.Context, v any, err error) (any, error) {
	if work, ok := v.(afterCommit); ok && err == nil {
		return work(ctx)
	}
	return v, err
}

// remoteToolRun is remoteCall for every tool: memory tools use their own tables and file tools the disk, so that work
// runs after the commit.
func (s *Service) remoteToolRun(st *State, i *remoteInstall, params json.RawMessage, name string, now time.Time) (any, error) {
	tool, args, e := remoteCallParams(params, name)
	if op, ok := strings.CutPrefix(tool, fileToolPrefix); ok {
		v, err := s.fileCall(st, fileCaller{i.Agent, i.Kid, true}, op, args, now)
		if err != nil {
			return nil, err
		}
		work, later := v.(afterCommit)
		if !later {
			return fileToolResult(v), nil
		}
		return afterCommit(func(ctx context.Context) (any, error) {
			v, err := work(ctx)
			if err != nil {
				return nil, err
			}
			return fileToolResult(v), nil
		}), nil
	}
	if e != nil || !strings.HasPrefix(tool, memoryToolPrefix) {
		return st.remoteCall(i, params, name, now)
	}
	owner, agent := i.Owner, i.Agent
	return afterCommit(func(ctx context.Context) (any, error) {
		value, err := s.memoryTool(ctx, owner, agent, tool, args)
		if err != nil {
			return nil, err
		}
		return remoteToolResult(value), nil
	}), nil
}

// remoteEventList: push is listed only through the internal API, since only the Rust /mcp serves events/stream.
func (s *Service) remoteEventList(params json.RawMessage, modern, push bool) map[string]any {
	return map[string]any{"events": []any{remoteEventDefinition(modern && remoteDeclaresEvents(params), s.Sealer != nil, push)}}
}

func remoteUUID(now time.Time) string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	millis := now.UnixMilli()
	for index := 5; index >= 0; index-- {
		b[index] = byte(millis)
		millis >>= 8
	}
	b[6] = (b[6] & 15) | 112
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
