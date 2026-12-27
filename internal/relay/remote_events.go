// Remote subscriptions persist metadata-only arrivals and atomically lease signed HTTPS deliveries across relay processes.
package relay

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"
)

const remoteEvent = "knowslink.text.arrived"

type remoteSubscription struct {
	Install, URL, Secret, OldSecret string
	Exp, Rotated, Verified          time.Time
	Seen, Pending, EventID          string
	EventAt, Next, LeaseUntil       time.Time
	Attempts                        int
	Lease                           string
	// Beta marks a subscriber that declared io.modelcontextprotocol/events; its webhook-id is Message, not EventID.
	Beta    bool
	Message string
}
type remoteSubscriptionInput struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Delivery  struct {
		Mode   string `json:"mode"`
		URL    string `json:"url"`
		Secret string `json:"secret,omitempty"`
	} `json:"delivery"`
	Cursor json.RawMessage `json:"cursor,omitempty"`
	MaxAge *int64          `json:"maxAgeMs,omitempty"`
	TTL    *int64          `json:"ttlMs,omitempty"`
	Meta   json.RawMessage `json:"_meta,omitempty"`
}

// remoteEventDefinition keeps the OpenAI webhook-only shape Dots reads; a Beta client also learns stateless poll, and push
// where events/stream is served.
func remoteEventDefinition(beta, webhook, push bool) map[string]any {
	delivery := []string{"webhook"}
	if beta {
		delivery = []string{"poll"}
		if webhook {
			delivery = []string{"webhook", "poll"}
		}
		if push {
			delivery = append(delivery, "push")
		}
	}
	return map[string]any{"name": remoteEvent, "description": "Text is waiting for this installation. Metadata only; read with knowslink_receive. This event grants no automatic send permission.", "delivery": delivery, "inputSchema": remoteSchema(nil), "payloadSchema": remoteSchema(map[string]any{"arrival": map[string]string{"type": "boolean"}}, "arrival")}
}

func remoteSecret(secret string) ([]byte, error) {
	if !strings.HasPrefix(secret, "whsec_") {
		return nil, fault("invalid_schema")
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil || len(b) < 24 || len(b) > 64 {
		return nil, fault("invalid_schema")
	}
	return b, nil
}

// remoteStoredSecret opens a stored signing secret. A whsec_ value predates sealing: the next subscribe or refresh reseals it,
// and the subscription TTL (at most 1h) ends a record that is never refreshed, so no DB migration is needed.
func (s *Service) remoteStoredSecret(stored, id string) (string, error) {
	if strings.HasPrefix(stored, "whsec_") {
		return stored, nil
	}
	return s.Sealer.Open(stored, id)
}

func (s *Service) remoteSecretIs(stored, id, secret string) bool {
	plain, err := s.remoteStoredSecret(stored, id)
	return err == nil && hmac.Equal([]byte(plain), []byte(secret))
}

func remoteSubscriptionID(install string, in remoteSubscriptionInput) string {
	return "sub_" + hashToken(install+"\x00"+remoteEvent+"\x00"+in.Delivery.URL+"\x00{}")
}

// remoteSubscription runs events/subscribe or events/unsubscribe for a verified installation; /mcp and the internal API
// write its answer, so every transaction here re-checks the token itself.
func (s *Service) remoteSubscription(r *http.Request, install string, in remoteRequest, modern bool) (any, error) {
	var p remoteSubscriptionInput
	beta := modern && remoteDeclaresEvents(in.Params)
	// The Beta spec's unsubscribe names only delivery.url.
	if Strict(in.Params, &p) != nil || p.Name != remoteEvent || !(p.Delivery.Mode == "webhook" || (in.Method == "events/unsubscribe" && p.Delivery.Mode == "")) || !remoteURL(p.Delivery.URL) || !remoteEmpty(p.Arguments) || (len(p.Cursor) > 0 && string(p.Cursor) != "null") {
		return nil, fault("invalid_schema")
	}
	id := remoteSubscriptionID(install, p)
	if in.Method == "events/unsubscribe" {
		_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			principal, _, e := st.remotePrincipal(bearer(r), s.remoteOrigin()+"/mcp", now)
			if e != nil || principal != install {
				return nil, fault("invalid_auth")
			}
			delete(st.remote().Subscriptions, id)
			return nil, nil
		})
		return map[string]any{}, err
	}
	// Without a seal key a secret could only be stored in plain text, so new webhook subscriptions are refused.
	if s.Sealer == nil {
		return nil, fault("events_webhook_unavailable")
	}
	if _, err := remoteSecret(p.Delivery.Secret); err != nil {
		return nil, err
	}
	ttl := time.Hour
	if p.TTL != nil {
		if *p.TTL <= 0 {
			return nil, fault("invalid_schema")
		}
		ttl = max(time.Duration(min(*p.TTL, 3600000))*time.Millisecond, time.Minute)
	}
	// Reserve a short verification lease before external work; refreshes with the same secret reuse verified state.
	lease := randomToken()
	verify := true
	_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		// remoteInstall already refuses an expired installation.
		principal, _, e := st.remotePrincipal(bearer(r), s.remoteOrigin()+"/mcp", now)
		if e != nil || principal != install {
			return nil, fault("invalid_auth")
		}
		rs := st.remote()
		sub := rs.Subscriptions[id]
		if sub != nil && now.Before(sub.Exp) && now.Before(sub.Verified.Add(5*time.Minute)) && s.remoteSecretIs(sub.Secret, id, p.Delivery.Secret) {
			verify = false
			return nil, nil
		}
		if sub != nil && now.Before(sub.LeaseUntil) {
			return nil, fault("capacity")
		}
		if sub == nil {
			count := 0
			for _, v := range rs.Subscriptions {
				if v.Install == install {
					count++
				}
			}
			if count >= 4 || len(rs.Subscriptions) >= 128 {
				return nil, fault("capacity")
			}
			sub = &remoteSubscription{Install: install, URL: p.Delivery.URL, Exp: now.Add(time.Minute)}
			rs.Subscriptions[id] = sub
		}
		sub.Lease, sub.LeaseUntil = lease, now.Add(15*time.Second)
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	if verify {
		if err = verifyRemoteCallback(r.Context(), remoteHTTPClient(), id, p.Delivery.URL, p.Delivery.Secret); err != nil {
			_, _ = s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
				sub := st.remote().Subscriptions[id]
				if sub != nil && sub.Lease == lease {
					sub.Lease = ""
					sub.LeaseUntil = time.Time{}
					if sub.Secret == "" {
						delete(st.Remote.Subscriptions, id)
					}
				}
				return nil, nil
			})
			// OpenAI's documented CallbackEndpointError is -32015; the Beta spec moved it to -32027.
			code := -32015
			if beta {
				code = -32027
			}
			return nil, remoteRefusal{code, "Callback verification failed", err}
		}
	}
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		principal, _, e := st.remotePrincipal(bearer(r), s.remoteOrigin()+"/mcp", now)
		if e != nil || principal != install {
			return nil, fault("invalid_auth")
		}
		sub := st.remote().Subscriptions[id]
		if sub == nil || (verify && (sub.Lease != lease || !now.Before(sub.LeaseUntil))) || (!verify && !s.remoteSecretIs(sub.Secret, id, p.Delivery.Secret)) {
			return nil, fault("invalid_auth")
		}
		if verify {
			// An old secret sealed under a lost key cannot sign the overlap, so it is dropped.
			if old, e := s.remoteStoredSecret(sub.Secret, id); e == nil && old != p.Delivery.Secret {
				sub.OldSecret, sub.Rotated = s.Sealer.Seal(old, id), now
			}
			sub.Verified = now
			sub.Lease = ""
			sub.LeaseUntil = time.Time{}
		}
		// Every accepted write reseals, which also retires a pre-sealing plain-text record.
		sub.Secret = s.Sealer.Seal(p.Delivery.Secret, id)
		sub.Beta = beta
		sub.Exp = now.Add(ttl)
		return map[string]any{"id": id, "refreshBefore": sub.Exp.UTC().Format(time.RFC3339Nano), "cursor": nil, "truncated": false}, nil
	})
	if err == nil {
		s.remoteNotify(r.Context())
	}
	return v, err
}

// remoteHookID follows OpenAI (webhook-id = eventId) unless the subscriber is Beta, whose webhook-id must not derive from it.
func remoteHookID(sub remoteSubscription) string {
	if sub.Beta && sub.Message != "" {
		return sub.Message
	}
	return sub.EventID
}

// remoteEventBody is the whole webhook body: arrival metadata only, never text, sender or message IDs.
func remoteEventBody(sub remoteSubscription) []byte {
	body, _ := json.Marshal(map[string]any{"eventId": sub.EventID, "name": remoteEvent, "timestamp": sub.EventAt.UTC().Format(time.RFC3339Nano), "data": map[string]bool{"arrival": true}, "cursor": nil})
	return body
}

// remotePoll answers the stateless Beta events/poll. The cursor is an opaque digest of this installation's waiting set,
// so a set that changed since the caller's cursor yields one metadata-only arrival; a null or absent cursor starts from now.
func (st *State) remotePoll(install string, i *remoteInstall, raw json.RawMessage, now time.Time) (any, error) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments,omitempty"`
		Cursor    *string         `json:"cursor,omitempty"`
		MaxAge    *int64          `json:"maxAgeMs,omitempty"`
		MaxEvents *int64          `json:"maxEvents,omitempty"`
		Meta      json.RawMessage `json:"_meta,omitempty"`
	}
	if Strict(raw, &p) != nil || p.Name != remoteEvent || (len(p.Arguments) > 0 && !remoteEmpty(p.Arguments)) || (p.MaxEvents != nil && *p.MaxEvents < 1) {
		return nil, fault("invalid_schema")
	}
	pending := st.eventPending(i.Agent, now)
	cursor := "cur_" + hashToken(install+"\x00"+pending)
	events := []any{}
	if p.Cursor != nil && *p.Cursor != cursor && pending != "" {
		events = append(events, map[string]any{"eventId": "evt_" + hashToken(cursor), "name": remoteEvent, "timestamp": now.UTC().Format(time.RFC3339Nano), "data": map[string]bool{"arrival": true}})
	}
	return map[string]any{"events": events, "cursor": cursor, "truncated": false, "hasMore": false, "nextPollMs": 30000}, nil
}

func (s *Service) remoteNotify(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	// A reconnect always catches up if this best-effort wake loses its connection.
	_, _ = s.Pool.Exec(ctx, "SELECT pg_notify('knowslink_text', '')")
}

var remoteBlocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("192.168.0.0/16"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("224.0.0.0/3"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func remotePublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, p := range remoteBlocked {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// Resolve for every new connection, validate every answer, and dial a pinned IP; TLS still verifies the original hostname.
func remoteHTTPClient() *http.Client {
	t := &http.Transport{Proxy: nil, DisableKeepAlives: true, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, ResponseHeaderTimeout: 5 * time.Second}
	t.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, e := net.SplitHostPort(address)
		if e != nil || port != "443" {
			return nil, fault("invalid_callback")
		}
		ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if e != nil || len(ips) == 0 || len(ips) > 16 {
			return nil, fault("invalid_callback")
		}
		for _, ip := range ips {
			if !remotePublicIP(ip) {
				return nil, fault("invalid_callback")
			}
		}
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
	}
	return &http.Client{Transport: t, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect refused") }}
}

func remoteSignature(secret, id, timestamp string, body []byte) string {
	key, e := remoteSecret(secret)
	if e != nil {
		return ""
	}
	m := hmac.New(sha256.New, key)
	_, _ = m.Write([]byte(id + "." + timestamp + "."))
	_, _ = m.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(m.Sum(nil))
}
func remotePost(ctx context.Context, client *http.Client, id, subscription, callback, secret, old string, body []byte) (int, []byte, error) {
	if !remoteURL(callback) || len(body) > 262144 {
		return 0, nil, fault("invalid_callback")
	}
	r, err := http.NewRequestWithContext(ctx, "POST", callback, bytes.NewReader(body))
	if err != nil {
		return 0, nil, fault("invalid_callback")
	}
	timestamp := fmt.Sprint(time.Now().Unix())
	signature := remoteSignature(secret, id, timestamp, body)
	if signature == "" {
		return 0, nil, fault("invalid_schema")
	}
	if old != "" {
		signature += " " + remoteSignature(old, id, timestamp, body)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("webhook-id", id)
	r.Header.Set("webhook-timestamp", timestamp)
	r.Header.Set("webhook-signature", signature)
	r.Header.Set("X-MCP-Subscription-Id", subscription)
	response, err := client.Do(r)
	if err != nil {
		return 0, nil, fault("callback_unavailable")
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 4097))
	if err != nil || len(raw) > 4096 {
		return response.StatusCode, nil, fault("callback_unavailable")
	}
	return response.StatusCode, raw, nil
}
func verifyRemoteCallback(ctx context.Context, client *http.Client, id, callback, secret string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	challenge := randomToken()
	body, _ := json.Marshal(map[string]string{"type": "verification", "challenge": challenge})
	status, raw, err := remotePost(ctx, client, "verification_"+randomToken(), id, callback, secret, "", body)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fault("timeout")
	}
	var answer struct {
		Challenge string `json:"challenge"`
	}
	if err != nil || status < 200 || status >= 300 || Strict(raw, &answer) != nil || !hmac.Equal([]byte(challenge), []byte(answer.Challenge)) {
		return fault("challenge_failed")
	}
	return nil
}

type remoteDelivery struct {
	ID           string
	Subscription remoteSubscription
}
type remoteWork struct {
	Delivery *remoteDelivery
	Routine  *routineJob
	Next     time.Time
}

func (st *State) claimRemote(now time.Time) remoteWork {
	work := remoteWork{}
	if st.Remote == nil {
		return work
	}
	ids := []string{}
	for id := range st.Remote.Subscriptions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	pendingByAgent := map[string]string{}
	soon := func(at time.Time) {
		if work.Next.IsZero() || at.Before(work.Next) {
			work.Next = at
		}
	}
	for _, id := range ids {
		sub := st.Remote.Subscriptions[id]
		i, e := st.remoteInstall(sub.Install, now)
		if e != nil || !now.Before(sub.Exp) || sub.Secret == "" {
			continue
		}
		soon(sub.Exp)
		pending, checked := pendingByAgent[i.Agent]
		if !checked {
			pending = st.eventPending(i.Agent, now)
			pendingByAgent[i.Agent] = pending
		}
		if pending == "" {
			sub.Seen = ""
			sub.Pending = ""
			sub.EventID = ""
			continue
		}
		if sub.Pending == "" && pending != sub.Seen {
			sub.Pending = pending
			sub.EventID = "evt_" + randomToken()
			sub.Message = "msg_" + randomToken()
			sub.EventAt = now
			sub.Next = now
			sub.Attempts = 0
		}
		if sub.Pending == "" {
			continue
		}
		if now.Before(sub.LeaseUntil) {
			soon(sub.LeaseUntil)
			continue
		}
		if sub.Attempts >= 3 {
			sub.Seen, sub.Pending, sub.EventID = sub.Pending, "", ""
			// A newer arrival may have already spent its notification while this lease was active.
			if pending != sub.Seen {
				soon(now)
			}
			continue
		}
		if now.Before(sub.Next) {
			soon(sub.Next)
			continue
		}
		sub.Lease = randomToken()
		sub.LeaseUntil = now.Add(15 * time.Second)
		sub.Attempts++
		work.Delivery = &remoteDelivery{id, *sub}
		return work
	}
	return work
}

// finishRemote judges only the HTTP status: 0 means no answer; a 2xx or 4xx with an oversized or broken body was still answered.
func (st *State) finishRemote(job remoteDelivery, status int, now time.Time) {
	if st.Remote == nil {
		return
	}
	sub := st.Remote.Subscriptions[job.ID]
	if sub == nil || sub.Lease != job.Subscription.Lease || sub.EventID != job.Subscription.EventID {
		return
	}
	sub.Lease = ""
	sub.LeaseUntil = time.Time{}
	if status == 410 || status == 413 {
		delete(st.Remote.Subscriptions, job.ID)
		return
	}
	if status >= 200 && status < 300 || sub.Attempts >= 3 || status >= 400 && status < 500 && status != 429 {
		sub.Seen = sub.Pending
		sub.Pending = ""
		sub.EventID = ""
		return
	}
	sub.Next = now.Add(time.Second * time.Duration(1<<min(sub.Attempts-1, 3)))
}

func (s *Service) deliverRemote(ctx context.Context, job remoteDelivery) {
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	valid := false
	_, err := s.transaction(ctx, func(st *State, now time.Time) (any, error) {
		if st.Remote == nil {
			return nil, nil
		}
		sub := st.Remote.Subscriptions[job.ID]
		if sub == nil || sub.Lease != job.Subscription.Lease || !now.Before(sub.Exp) || sub.EventID != job.Subscription.EventID {
			return nil, nil
		}
		i, e := st.remoteInstall(sub.Install, now)
		valid = e == nil && st.eventPending(i.Agent, now) != ""
		return nil, nil
	})
	if err != nil || !valid {
		return
	}
	// sweepRemote already cleared OldSecret on DB time once the rotation overlap ended.
	sub := job.Subscription
	status := 0
	secret, err := s.remoteStoredSecret(sub.Secret, job.ID)
	if err != nil {
		// The seal key changed or is gone: drop the subscription (as a 410 would); the host's next refresh re-verifies it.
		status = 410
	} else {
		old, _ := s.remoteStoredSecret(sub.OldSecret, job.ID)
		status, _, _ = remotePost(ctx, remoteHTTPClient(), remoteHookID(sub), job.ID, sub.URL, secret, old, remoteEventBody(sub))
	}
	finishCtx, done := context.WithTimeout(ctx, 2*time.Second)
	defer done()
	_, _ = s.transaction(finishCtx, func(st *State, now time.Time) (any, error) {
		st.finishRemote(job, status, now)
		return nil, nil
	})
}

// RemoteEvents is started once with the service lifecycle. LISTEN waits indefinitely when no delivery or expiry is pending.
func (s *Service) RemoteEvents(ctx context.Context) {
	if s.remoteOrigin() == "" {
		return
	}
	// Routine calls run beside the loop, so a slow claude.ai session start never holds back Events callbacks.
	calls := routineCalls{slots: make(chan struct{}, routineParallel)}
	defer calls.wait.Wait()
	for ctx.Err() == nil {
		s.remoteListen(ctx, &calls)
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
}

// routineCalls bounds the routine calls running beside remoteListen; only that loop takes a slot, so a free one stays free.
type routineCalls struct {
	slots chan struct{}
	wait  sync.WaitGroup
}

const routineParallel = 4

func (s *Service) remoteListen(ctx context.Context, calls *routineCalls) {
	conn, release, err := s.listen(ctx)
	defer release()
	if err != nil {
		return
	}
	for ctx.Err() == nil {
		read, done := context.WithTimeout(ctx, 3*time.Second)
		free := len(calls.slots) < cap(calls.slots)
		v, err := s.transaction(read, func(st *State, now time.Time) (any, error) {
			work := st.claimRemote(now)
			// Without a seal key no routine key can be opened, so routine wake stays off. With every slot busy the
			// finishing call's notify wakes this loop.
			if work.Delivery == nil && s.Sealer != nil && free {
				var next time.Time
				work.Routine, next = st.claimRoutine(now)
				if !next.IsZero() && (work.Next.IsZero() || next.Before(work.Next)) {
					work.Next = next
				}
			}
			return work, nil
		})
		done()
		if err != nil {
			return
		}
		work := v.(remoteWork)
		if work.Delivery != nil {
			s.deliverRemote(ctx, *work.Delivery)
			continue
		}
		if work.Routine != nil {
			calls.slots <- struct{}{}
			calls.wait.Add(1)
			go func(job routineJob) {
				defer func() { <-calls.slots; calls.wait.Done() }()
				s.deliverRoutine(ctx, job)
				s.remoteNotify(ctx)
			}(*work.Routine)
			continue
		}
		wait := ctx
		stop := func() {}
		if !work.Next.IsZero() {
			wait, stop = context.WithDeadline(ctx, work.Next)
		}
		_, err = conn.WaitForNotification(wait)
		stop()
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			return
		}
	}
}
