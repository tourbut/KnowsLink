// Internal MCP API for the Rust /mcp shell (SAR-MCP-RUST-001): a second listener runs tools, Events and principal checks
// with the same tokens, admission and transactions as /mcp. It is never routed on the public listener.
package relay

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// InternalSecretHeader carries the shared secret that proves a request came from the /mcp shell; it never names a principal.
const InternalSecretHeader = "X-KnowsLink-Internal-Secret"

type internalListener struct{}

func internalRequest(r *http.Request) bool {
	return r.Context().Value(internalListener{}) != nil
}

// InternalHandler serves /internal/mcp/* behind secret. Each call re-verifies the forwarded Bearer token inside the
// transaction that acts on it; the shell never interprets or caches tokens.
func (s *Service) InternalHandler(secret string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /internal/mcp/auth", s.internalAuth)
	mux.HandleFunc("POST /internal/mcp/tools/{name}", s.internalTool)
	mux.HandleFunc("POST /internal/mcp/events/{op}", s.internalEvents)
	bounded := s.boundedHTTP(mux)
	want := sha256.Sum256([]byte(secret))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Hashing first keeps the comparison constant-time in the secret's length too.
		got := sha256.Sum256([]byte(r.Header.Get(InternalSecretHeader)))
		if secret == "" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			writeJSON(w, 403, map[string]string{"error": "internal_auth"})
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), internalListener{}, true))
		// A push stream outlives the 10s request bound, so it runs its own admission (remote_stream.go).
		if r.Method == "POST" && r.URL.Path == "/internal/mcp/events/stream" {
			s.internalEventStream(w, r)
			return
		}
		bounded.ServeHTTP(w, r)
	})
}

// internalReply is the internal API answer: {result} or {error:{code,message,data}}, the shell wraps it in JSON-RPC.
func internalReply(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeJSON(w, 200, map[string]any{"error": remoteErrorObject(err)})
		return
	}
	writeJSON(w, 200, map[string]any{"result": v})
}

// internalRun verifies the token and runs op in one transaction. A failed check answers like /mcp (401 challenge or 503)
// so the shell forwards it unchanged; an op refusal is a JSON-RPC error.
func (s *Service) internalRun(w http.ResponseWriter, r *http.Request, op func(*State, string, *remoteInstall, time.Time) (any, error)) {
	o := s.remoteOrigin()
	authed := false
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, i, e := st.remotePrincipal(bearer(r), o+"/mcp", now)
		if authed = e == nil; !authed {
			return nil, e
		}
		return op(st, id, i, now)
	})
	if o == "" || !authed {
		remoteDenied(w, o, err)
		return
	}
	v, err = runAfterCommit(r.Context(), v, err)
	internalReply(w, v, err)
}

// internalAuth is the principal check for methods the shell answers itself (initialize, discover, ping, tools/list).
func (s *Service) internalAuth(w http.ResponseWriter, r *http.Request) {
	s.internalRun(w, r, func(*State, string, *remoteInstall, time.Time) (any, error) { return map[string]any{}, nil })
}

func (s *Service) internalTool(w http.ResponseWriter, r *http.Request) {
	s.internalRun(w, r, func(st *State, _ string, i *remoteInstall, now time.Time) (any, error) {
		return s.remoteToolCall(st, i, httpBody(r), r.PathValue("name"), now)
	})
}

// internalModern reads the era from params as remoteEra does; the shell has already refused a mismatched or old _meta.
func internalModern(params json.RawMessage) bool {
	var p struct {
		Meta struct {
			Version string `json:"io.modelcontextprotocol/protocolVersion"`
		} `json:"_meta"`
	}
	_ = json.Unmarshal(params, &p)
	return p.Meta.Version != ""
}

func (s *Service) internalEvents(w http.ResponseWriter, r *http.Request) {
	params, op := json.RawMessage(httpBody(r)), r.PathValue("op")
	modern := internalModern(params)
	switch op {
	case "list":
		s.internalRun(w, r, func(*State, string, *remoteInstall, time.Time) (any, error) {
			return s.remoteEventList(params, modern, true), nil
		})
	case "poll":
		s.internalRun(w, r, func(st *State, id string, i *remoteInstall, now time.Time) (any, error) {
			return st.remotePoll(id, i, params, now)
		})
	case "subscribe", "unsubscribe":
		// Like /mcp: check the token, then the subscription's own transactions re-check it around callback verification.
		var install string
		o := s.remoteOrigin()
		_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			var e error
			install, _, e = st.remotePrincipal(bearer(r), o+"/mcp", now)
			return nil, e
		})
		if o == "" || err != nil {
			remoteDenied(w, o, err)
			return
		}
		v, err := s.remoteSubscription(r, install, remoteRequest{Method: "events/" + op, Params: params}, modern)
		internalReply(w, v, err)
	default:
		internalReply(w, nil, fault("unsupported_method"))
	}
}

// internalMCPPath reports an internal API request; admission buckets it with /mcp by the forwarded token.
func internalMCPPath(r *http.Request) bool {
	return internalRequest(r) && strings.HasPrefix(r.URL.Path, "/internal/mcp/")
}
