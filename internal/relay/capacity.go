// Shared message and HTTP capacity keep new work bounded while reserving independent cleanup admission.
package relay

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"time"
)

type admission struct {
	Clean bool
	Exp   time.Time
	Owner string `json:",omitempty"`
}

// Classify the authenticated request once, before schema, CSRF or route rejection, without trusting the request's claimed agent ID.
// Only a verified principal ending its own record spends cleanup budget; anonymous, foreign or malformed cleanup is new work.
// cleanOwner names the unit of cleanup fairness, the owner or its agents (agentsUnit), and is "" for new work.
func (s *Service) requestBuckets(st *State, r *http.Request, now time.Time, cleanable bool) (buckets []bucket, cleanOwner string) {
	principal, owner := "", ""
	switch {
	case strings.HasPrefix(r.URL.Path, "/home") || strings.HasPrefix(r.URL.Path, "/connect/") || strings.HasPrefix(r.URL.Path, "/remote/consent/") || r.URL.Path == "/auth/reauth" || r.URL.Path == "/auth/logout" || r.URL.Path == "/auth/logout-all":
		principal, _, _ = st.session(readCookie(r, sessionCookie), now)
		if principal != "" {
			owner = st.Members[principal].Owner
		}
	case strings.HasPrefix(r.URL.Path, "/v1/connect/"):
		var c struct{ Token, Client, Kid, Public, Proof string }
		if Strict(httpBody(r), &c) == nil {
			if conn, err := st.connection(c.Token, now); err == nil {
				for id, m := range st.Members {
					if m.Owner == conn.Owner {
						principal, owner = id, conn.Owner
						break
					}
				}
			}
		}
	case strings.HasPrefix(r.URL.Path, "/v1/"):
		var err error
		principal, err = st.principal(bearer(r), "agent")
		if err == nil {
			// Admission commits the state row on every request anyway, so last use costs no extra write.
			st.Agents[principal].Used = now.Truncate(time.Minute)
			owner = agentsUnit(st.Agents[principal].Owner)
		} else {
			principal, _ = st.principal(ownerToken(r), "owner")
			owner = principal
		}
	case strings.HasPrefix(r.URL.Path, "/owner"):
		principal, _ = st.principal(ownerToken(r), "owner")
		owner = principal
	case r.URL.Path == "/mcp" || internalMCPPath(r):
		// Remote tokens are recognized only by /mcp admission (and the internal API the /mcp shell forwards them to), never by the local credential API.
		if _, i, err := st.remotePrincipal(bearer(r), s.remoteOrigin()+"/mcp", now); err == nil {
			principal = i.Agent
			st.Agents[principal].Used = now.Truncate(time.Minute)
		}
	}
	if principal == "" {
		return anonymousRate(s.clientIP(r)), ""
	}
	if cleanable && st.cleanupTarget(r, principal, now) {
		return cleanupRate(principal), owner
	}
	return memberRate(principal), ""
}

type requestBodyKey struct{}

func httpBody(r *http.Request) []byte {
	raw, _ := r.Context().Value(requestBodyKey{}).([]byte)
	return raw
}

// commandBody reads an empty body as {} like the /v1 operation handlers.
func commandBody(r *http.Request) []byte {
	if raw := httpBody(r); len(raw) > 0 {
		return raw
	}
	return []byte("{}")
}

// queueLimit bounds undelivered messages and ownerQueueLimit one owner's share of them: a text to an offline agent holds
// its place for 1 hour (D076), so by count twenty owners fit before anyone else is refused. The byte limits
// (message_bytes.go) refuse sooner for long texts: six owners can fill the shared one.
const (
	queueLimit      = 400
	ownerQueueLimit = 20
)

// messageCapacity admits a new record of add bytes (messageBytes) from agent from.
func (st *State) messageCapacity(gate bool, from string, add int) bool {
	queue, pending, mine := 0, 0, 0
	owner := ""
	if a := st.Agents[from]; a != nil {
		owner = a.Owner
	}
	for _, m := range st.Messages {
		if m.Receipt.State == "queued" || m.Receipt.State == "leased" {
			queue++
			if a := st.Agents[m.Receipt.From]; owner != "" && a != nil && a.Owner == owner {
				mine++
			}
		}
	}
	if mine >= ownerQueueLimit {
		return false
	}
	total, ownerBytes := st.retainedBytes(owner)
	if total+add > messageBytesLimit || (owner != "" && ownerBytes+add > ownerMessageBytesLimit) {
		return false
	}
	for _, g := range st.Gates {
		if g.State == "pending" {
			pending++
		}
	}
	return len(st.Messages) < 20000 && queue < queueLimit && (!gate || pending < 100)
}
func (st *State) claimCapacity() bool {
	n := 0
	for _, m := range st.Messages {
		if m.ClaimToken != "" {
			n++
		}
	}
	return n < 4
}
func cleanupRequest(r *http.Request) bool {
	if r.Method != "POST" {
		return false
	}
	if r.URL.Path == "/v1/invite-decision" {
		var c command
		return Strict(commandBody(r), &c) == nil && c.Decision == "deny"
	}
	if r.URL.Path == "/home/friends/decision" {
		switch r.PostForm.Get("decision") {
		case "deny", "cancel", "remove", "block", "unblock":
			return true
		}
	}
	switch r.URL.Path {
	case "/v1/ack", "/v1/test/ack", "/v1/text/ack", "/v1/key-revoke", "/v1/unpair", "/v1/owner-revoke", "/home/key-revoke", "/home/agent-revoke", "/home/grant-revoke", "/home/unpair", "/home/cancel", "/home/attempt-remove", "/auth/logout", "/auth/logout-all", "/home/invite-deny":
		return true
	}
	if r.URL.Path == "/home/invite-decision" || strings.HasPrefix(r.URL.Path, "/home/gates/") || strings.HasPrefix(r.URL.Path, "/owner/gates/") {
		return strings.HasSuffix(r.URL.Path, "/deny") || r.PostForm.Get("decision") == "deny"
	}
	return false
}

// enterHTTP records one shared admission; cleanOwner != "" takes the cleanup budget, at most one per fairness unit
// across processes.
func (st *State) enterHTTP(token, cleanOwner string, now time.Time) bool {
	clean := cleanOwner != ""
	n, limit := 0, 16
	if clean {
		limit = 4
	}
	for _, a := range st.HTTP {
		if a.Clean == clean && now.Before(a.Exp) {
			if clean && a.Owner == cleanOwner {
				return false
			}
			n++
		}
	}
	if n >= limit {
		return false
	}
	st.HTTP[token] = admission{clean, now.Add(30 * time.Second), cleanOwner}
	return true
}

// Local channels also bound requests waiting for DB admission; shared records enforce the limit across relay processes.
// Only a cleanup the committed state proves to be the caller's own record waits on the cleanup channel, and each owner
// holds at most one cleanup slot for its own control and one for its agents' ACKs, locally and in shared records, so
// neither a foreign, lease-less or rate-limited cleanup nor one member repeating its own valid cleanup can starve other
// owners' cleanup. A snapshot that cannot prove a cleanup credential is reread once while new work is full, so a commit
// by another process or a restart does not refuse valid cleanup as new work. The capped body is received before any slot, under the same 10s
// deadline as the request context, so a slow or anonymous sender holds only its own connection, like header reception.
// 30s admission expiry recovers crashed processes.
func (s *Service) boundedHTTP(next http.Handler) http.Handler {
	s.httpOnce.Do(func() {
		s.httpNew, s.httpClean, s.reading = make(chan struct{}, 16), make(chan struct{}, 4), make(chan struct{}, 1)
	})
	return http.HandlerFunc(func(inner http.ResponseWriter, r *http.Request) {
		w := langMarks{inner}
		arrived := time.Now()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		browserLang(w, r) // admission refusals render before any member lookup, so they follow the browser choice (U3)
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(10 * time.Second))
		limit := int64(rawEnvelopeLimit)
		form := strings.Contains(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded")
		if form || strings.HasPrefix(r.URL.Path, "/v1/connect/") {
			limit = 8192
		}
		if form && r.URL.Path == "/home/conversation/send" {
			limit = 16384 // 4096 UTF-8 text bytes percent-encode to ~12 KB; matches humanAction's reader (HP-10)
		}
		if s.fileBody(r) {
			limit += int64(base64.StdEncoding.EncodedLen(int(s.Files.InlineBytes)))
		}
		var raw []byte
		var readErr error
		if apiOf(inner) != nil {
			// The web app's JSON becomes the form body here, so cleanup classification and handlers see a form post.
			raw, readErr = webBody(inner, r)
			form = readErr == nil && r.Method == "POST"
		} else if raw, readErr = io.ReadAll(http.MaxBytesReader(inner, r.Body, limit)); readErr != nil {
			readErr = fault("invalid_json")
		}
		r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(raw)), int64(len(raw))
		r = r.WithContext(context.WithValue(r.Context(), requestBodyKey{}, raw))
		var formErr error
		if form {
			formErr = r.ParseForm()
			r.Body = io.NopCloser(bytes.NewReader(raw))
			if formErr != nil {
				r.Form, r.PostForm = nil, nil // the handler re-parses and refuses with its own error
			}
		}
		credential := ""
		if readErr == nil && formErr == nil {
			credential = cleanupCredential(r)
		}
		queue := s.httpNew
		owner := s.cleanupOwner(r, credential)
		// Only when new work is full would an unproven cleanup be refused; then reread before refusing it. Otherwise it
		// waits as new work, its transaction judges the shared budget exactly and its commit refreshes the snapshot.
		if owner == "" && credential != "" && len(s.httpNew) == cap(s.httpNew) {
			s.refresh(ctx, arrived)
			owner = s.cleanupOwner(r, credential)
		}
		if owner != "" {
			if _, busy := s.cleaning.LoadOrStore(owner, nil); busy {
				capacityResponse(w, r)
				return
			}
			defer s.cleaning.Delete(owner)
			queue = s.httpClean
		}
		select {
		case queue <- struct{}{}:
			defer func() { <-queue }()
		default:
			capacityResponse(w, r)
			return
		}
		// Even malformed bodies spend the authenticated/anonymous request budget once they reach admission.
		token, clean := randomToken(), false
		var receiptView map[string]any
		var receiptInput receiptDraft
		var receiptAt time.Time
		v, err := s.transaction(ctx, func(st *State, now time.Time) (any, error) {
			buckets, owner := s.requestBuckets(st, r, now, credential != "")
			if r.Method == "GET" && r.URL.Path == "/home/receipts" {
				if member, _, err := st.session(readCookie(r, sessionCookie), now); err == nil {
					receiptView, receiptInput = st.receiptView(member, r, now)
					receiptAt = now
				}
			}
			if ok, retry := st.hit(now, buckets...); !ok {
				return retry, nil
			}
			clean = owner != ""
			return st.enterHTTP(token, owner, now), nil
		})
		if err != nil {
			if receiptFailure(w, r, 503, "상태를 확인할 수 없습니다. 잠시 뒤 같은 화면에서 다시 조회하세요.", receiptView, receiptInput, receiptAt) {
				return
			}
			s.admissionFailed(w, r, apiOf(inner) != nil, err)
			return
		}
		if retry, ok := v.(time.Time); ok {
			if receiptFailure(w, r, 429, limited(retry), receiptView, receiptInput, receiptAt) {
				return
			}
			rateRefused(w, r, retry)
			return
		}
		if !v.(bool) {
			w.Header().Set("Retry-After", "1")
			if receiptFailure(w, r, 429, "동시 처리 한도에 도달했습니다. 1초 뒤 수동으로 다시 조회하세요.", receiptView, receiptInput, receiptAt) {
				return
			}
			capacityResponse(w, r)
			return
		}
		defer func() {
			finishCtx, done := context.WithTimeout(context.WithoutCancel(ctx), finishWait)
			defer done()
			if _, err := s.transaction(finishCtx, func(st *State, _ time.Time) (any, error) { delete(st.HTTP, token); return nil, nil }); err != nil {
				s.orphans.Store(token, nil) // the next commit reclaims it, so one owner's slot does not wait for the 30s expiry
			}
		}()
		// A live credential that no longer proves its own cleanup target hands the reserved local slot back.
		if queue == s.httpClean && !clean {
			select {
			case s.httpNew <- struct{}{}:
				<-s.httpClean
				queue = s.httpNew
			default:
				capacityResponse(w, r)
				return
			}
		}
		if readErr != nil {
			bodyUnread(w, r, readErr)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// bodyUnread answers a body admission could not read (over its limit or malformed web JSON). /v1/connect/ gains the
// cause and next step; every other address keeps the bytes respond gives it.
func bodyUnread(w http.ResponseWriter, r *http.Request, err error) {
	writeJSON(w, statusFor(err), admissionBody(r, errorBody(err)))
}

// rateLimited gives every JSON API the same actual retry instant, rounded up to the whole second both formats carry
// so a client retrying at it is not refused (and counted) again.
func rateLimited(w http.ResponseWriter, r *http.Request, retry time.Time) {
	retry = retry.Add(time.Second - 1).Truncate(time.Second)
	w.Header().Set("Retry-After", retry.Format(http.TimeFormat))
	writeJSON(w, 429, admissionBody(r, map[string]string{"error": "rate_limited", "retry_at": retry.Format(time.RFC3339)}))
}

// rateRefused answers a spent request budget: a JSON API or an app signing in gets the retry instant (rateLimited), a
// person's browser a page.
func rateRefused(w http.ResponseWriter, r *http.Request, retry time.Time) {
	if strings.HasPrefix(r.URL.Path, "/v1/") || oauthApp(r) {
		rateLimited(w, r, retry)
		return
	}
	refused(w, "요청 제한", refusal{status: 429, problem: limited(retry)})
}

// oauthApp is a request an app signing in reads as JSON: registration, token and metadata, and authorize unless Accept
// names text/html, as authorizeRefused decides. Revoke is not part of signing in and keeps its own answers.
func oauthApp(r *http.Request) bool {
	p := r.URL.Path
	return p == "/remote/oauth/register" || p == "/remote/oauth/token" || strings.HasPrefix(p, "/.well-known/oauth-") ||
		(p == "/remote/oauth/authorize" && !strings.Contains(r.Header.Get("Accept"), "text/html"))
}

// admissionBody adds the cause and next step to a refusal admission gives a connecting app before any handler runs:
// /v1/connect/ in both languages, and an app signing in (oauthApp) in ASCII (oauthNext). Every other address keeps its own.
func admissionBody(r *http.Request, v map[string]string) map[string]string {
	p := r.URL.Path
	if strings.HasPrefix(p, "/v1/connect/") {
		return connectBody(v)
	}
	// shortcut: authorize's stopped-store JSON keeps its bare answer until the owner answers D217; drop this clause then.
	if next := oauthNext[v["error"]]; next != "" && oauthApp(r) && !(p == "/remote/oauth/authorize" && v["error"] == "unavailable") {
		v["error_description"] = next
	}
	return v
}

// storeStopped is why a person's screen did not open when admission could not reach the state store, and what to do next.
// serverUnavailable is a person's 503 where the store failed mid-request: a save may or may not have happened, so it
// names only the cause and the next step.
const serverUnavailable = "지금 서버가 데이터를 읽거나 저장하지 못합니다. 잠시 뒤 다시 시도하세요."

const storeStopped = "지금 서버가 응답하지 못해 요청을 처리하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시도하세요."

// admissionFailed answers a request whose admission transaction failed. A person's screen says why and what to do next
// with the same status; every address a machine or the web app reads (JSON API, /v1/, /files/, /mcp, OAuth, owner,
// install) gets JSON, with the cause and next step only where admissionBody adds them. OAuth authorize is opened in a
// person's browser by the app, so like its own refusals (authorizeRefused) it is a page only when Accept names text/html.
func (s *Service) admissionFailed(w http.ResponseWriter, r *http.Request, api bool, err error) {
	p := r.URL.Path
	browser := p == "/remote/oauth/authorize" && strings.Contains(r.Header.Get("Accept"), "text/html")
	switch {
	case api:
		respond(w, nil, err)
	case !(webAPIPath(p) || browser || p == "/auth/google/callback" || p == "/privacy" || p == "/terms"):
		writeJSON(w, statusFor(err), admissionBody(r, errorBody(err)))
	case r.Method == "POST" && p == "/auth/google":
		s.googleStartFailed(w, r, false, err) // a device or remote connection keeps the next step its login page names
	default:
		refused(w, "요청 대기", refusal{status: statusFor(err), problem: storeStopped})
	}
}

func capacityResponse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Retry-After", "1")
	if receiptFailure(w, r, 429, "동시 처리 한도에 도달했습니다. 1초 뒤 수동으로 다시 조회하세요.", nil, receiptDraft{}, time.Time{}) {
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasPrefix(r.URL.Path, "/files/") || oauthApp(r) {
		writeJSON(w, 429, admissionBody(r, map[string]string{"error": "capacity", "retry_at": time.Now().Add(time.Second).UTC().Format(time.RFC3339)}))
		return
	}
	refused(w, "요청 대기", refusal{status: 429, problem: "동시 처리 한도에 도달했습니다. 1초 뒤 수동으로 다시 시도하세요. 성공 처리되지 않았습니다."})
}
