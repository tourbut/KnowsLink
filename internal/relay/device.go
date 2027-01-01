// Client-started connections bind Google consent to a public key; only the originating private key can collect credentials.
package relay

import (
	"crypto/ed25519"
	"encoding/base64"
	"maps"
	"net/http"
	"time"
)

func deviceBytes(token string, c *Connection) []byte {
	return []byte("KNOWSLINK-DEVICE\x00" + token + "\x00" + c.Client + "\x00" + c.Kid + "\x00" + c.Public)
}

func deviceProof(token, proof string, c *Connection) bool {
	key, e := base64.RawURLEncoding.DecodeString(c.Public)
	sig, e2 := base64.RawURLEncoding.DecodeString(proof)
	return e == nil && e2 == nil && len(key) == ed25519.PublicKeySize && ed25519.Verify(key, deviceBytes(token, c), sig)
}

// startDevice keeps a known host only as the default-name hint (A-04); any other value is simply not used.
func (st *State) startDevice(token, client, kid, public, proof, host string, now time.Time) (*Connection, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 || client != supportedClient || !kidPattern.MatchString(kid) || len(kid) > 128 {
		return nil, fault("invalid_schema")
	}
	c := &Connection{Device: true, Client: client, Mode: "register", Kid: kid, Public: public, State: "requested", Exp: now.Add(connectionTTL)}
	if hostNames[host] != "" {
		c.Host = host
	}
	if !deviceProof(token, proof, c) {
		return nil, fault("invalid_signature")
	}
	if st.Connections[hashToken(token)] != nil {
		return nil, fault("invalid_auth")
	}
	// Keep one-use tombstones for the existing 24h window while bounding anonymous storage.
	devices := 0
	for _, existing := range st.Connections {
		if existing.Device {
			devices++
		}
	}
	if devices >= 2000 {
		return nil, fault("capacity")
	}
	st.Connections[hashToken(token)] = c
	return c, nil
}

// approveDevice records the owner's consent and reserves the agent ID; the agent itself is made only when the client
// saves its key (A-01). A rate or capacity refusal ends the attempt so the polling client can report it.
func (st *State) approveDevice(id, owner, name string, now time.Time) error {
	c := st.Connections[id]
	if c == nil || !c.Device || c.Owner != owner || c.State != "prepared" || !now.Before(c.Exp) || st.Owners[owner] == nil || !st.Owners[owner].Active {
		return fault("invalid_auth")
	}
	if err := st.agentLimit(owner, now); err != nil {
		r := err.(agentRefused)
		c.State, c.Refused, c.Retry = "refused", r.Code, r.Retry
		return err
	}
	c.Agent, c.Name, c.State = newMemberAgentID(), name, "approved"
	return nil
}

// reattachDevice records the owner's consent to hand an existing live agent of theirs to this client's key; the old
// keys and remote installations end only when the client saves the new key (completeConnection, rekey).
func (st *State) reattachDevice(id, owner, agent string, verified, now time.Time) error {
	c := st.Connections[id]
	if c == nil || !c.Device || c.Owner != owner || c.State != "prepared" || !now.Before(c.Exp) || st.Owners[owner] == nil || !st.Owners[owner].Active {
		return fault("invalid_auth")
	}
	if now.Sub(verified) >= reauthWindow {
		return fault("reauth_required") // also checked by memberAction; a takeover never runs without it
	}
	a := st.Agents[agent]
	if a == nil || a.Owner != owner || a.Revoked {
		return fault("sender_not_allowed")
	}
	if len(a.Keys) >= agentKeyRecords {
		return fault("capacity")
	}
	c.Agent, c.Name, c.State, c.Reattach = agent, a.Name, "approved", true
	return nil
}

func (s *Service) deviceAPI(start bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Token, Client, Kid, Public, Proof, Host string }
		parseErr := decodeCommand(w, r, &input)
		value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			var c *Connection
			e := parseErr
			if e == nil && start {
				c, e = st.startDevice(input.Token, input.Client, input.Kid, input.Public, input.Proof, input.Host, now)
			} else if e == nil {
				c = st.Connections[hashToken(input.Token)]
				switch {
				case c == nil || !c.Device || c.Client != input.Client || !deviceProof(input.Token, input.Proof, c):
					e = fault("invalid_auth")
				case c.State == "refused":
					e = agentRefused{c.Refused, c.Retry}
				case !c.open(now):
					e = fault("invalid_auth")
				}
			}
			if e != nil {
				return errorBody(e), nil
			}
			v := map[string]string{"state": c.State, "exp": c.Exp.Format(time.RFC3339)}
			if c.State == "approved" {
				if _, e = st.connection(input.Token, now); e != nil {
					return errorBody(e), nil
				}
				// The owner chose the name in the browser; the installer shows it beside the fingerprint (AS-05, F-07).
				v["owner"], v["agent"], v["name"] = c.Owner, c.Agent, c.Name
			}
			return v, nil
		})
		connectionResponse(w, value, err)
	}
}

// connectNext is the error_description of a JSON refusal an app shows while a person connects it: the cause and what to
// do next. A /v1 answer carries no page language, so it says both, English then Korean, in at most the 400 characters
// the adapters show (core.ts); error itself is unchanged.
var connectNext = map[string]string{
	"invalid_signature": "The signature from this app did not match its key, so nothing was saved. Update the app or plugin, then start the KnowsLink connection again from it. 이 앱의 서명이 키와 맞지 않아 아무것도 저장하지 않았습니다. 앱이나 플러그인을 업데이트한 뒤 그 앱에서 KnowsLink 연결을 다시 시작하세요.",
	"key_exists":        "This key is already registered, so it was not added again. Start the KnowsLink connection again from the app; it makes a new key. 이 키는 이미 등록돼 있어 다시 추가하지 않았습니다. 앱에서 KnowsLink 연결을 다시 시작하세요. 앱이 새 키를 만듭니다.",
	// One text per code names every cause it can have, so it never tells which one or whether an attempt exists.
	// invalid_auth never says whether a key was saved: a completed attempt whose answer was lost gets it too.
	"invalid_auth":       "This request was not done: the attempt may have expired, been used or cancelled, or its agent or account was turned off. Check My agents on the KnowsLink site, then start the KnowsLink connection again from the app with a new link. 이 연결 시도는 만료·사용·취소됐거나 에이전트나 계정이 꺼졌을 수 있어 이 요청을 처리하지 못했습니다. KnowsLink 사이트의 내 에이전트를 확인한 뒤 이 시도가 아닌 새 링크로 앱에서 KnowsLink 연결을 다시 시작하세요.",
	"sender_not_allowed": "This request does not fit the connection attempt, so nothing was saved: it may come from a different app, be out of order or be malformed. If this repeats, update the app. Start the KnowsLink connection again from the app that will use it. 이 요청이 연결 시도와 맞지 않아 아무것도 저장하지 않았습니다. 다른 앱에서 왔거나 순서가 맞지 않거나 요청의 형식이 틀렸을 수 있습니다. 계속되면 앱을 업데이트하세요. 이 연결을 쓸 앱에서 KnowsLink 연결을 다시 시작하세요.",
	// capacity is also the 429 of admission (capacityResponse): the server is busy, and the handler never ran.
	"capacity":         "A limit was reached, so nothing was saved: the server is busy or has too many connections waiting, or this agent holds as many keys as it can. Try again in a few minutes; if it repeats, start the KnowsLink connection again as a new agent. 한도에 도달해 아무것도 저장하지 않았습니다. 서버가 바쁘거나 기다리는 연결이 너무 많거나, 이 에이전트가 가질 수 있는 키가 다 찼습니다. 몇 분 뒤 다시 시도하고, 계속되면 새 에이전트로 KnowsLink 연결을 다시 시작하세요.",
	"agent_rate":       "This account has made as many new agents as it can in 24 hours, so no new agent was made. Existing agents keep working. After the time shown, start the KnowsLink connection again from the app. 24시간 안에 새 에이전트를 만들 수 있는 만큼 만들어 새 에이전트를 만들지 않았습니다. 기존 에이전트는 그대로 쓸 수 있습니다. 안내된 시각이 지난 뒤 앱에서 KnowsLink 연결을 다시 시작하세요.",
	"service_capacity": "The service cannot make new agents right now, so no new agent was made. Existing agents keep working. Later, start the KnowsLink connection again from the app. 지금은 서비스 용량 때문에 새 에이전트를 만들지 않았습니다. 기존 에이전트는 그대로 쓸 수 있습니다. 나중에 앱에서 KnowsLink 연결을 다시 시작하세요.",
	"invalid_schema":   connectUnreadable,
	"invalid_json":     connectUnreadable, // also a body admission could not read
	"rate_limited":     "Too many requests came in, so this one was not handled. Wait until the time shown, then try again from the app; if the link has expired by then, start the KnowsLink connection again. 요청이 너무 많아 이 요청을 처리하지 않았습니다. 안내된 시각이 지난 뒤 앱에서 다시 시도하고, 그때 링크가 만료됐으면 앱에서 KnowsLink 연결을 다시 시작하세요.",
	// The store may have stopped after a save, so it never says nothing changed; a repeated complete then reads invalid_auth.
	"unavailable": "The KnowsLink server cannot answer right now, so this step was not confirmed. Wait a moment and try again from the app; if it still fails, start the KnowsLink connection again from the app. 지금 KnowsLink 서버가 응답하지 못해 이 단계가 처리됐는지 확인하지 못했습니다. 잠시 뒤 앱에서 다시 시도하고, 그래도 안 되면 앱에서 KnowsLink 연결을 다시 시작하세요.",
}

const connectUnreadable = "This server cannot read the connection request this app sent, so nothing was saved. Update the app or plugin, then start the KnowsLink connection again from it. 이 앱이 보낸 연결 요청을 서버가 읽지 못해 아무것도 저장하지 않았습니다. 앱이나 플러그인을 업데이트한 뒤 그 앱에서 KnowsLink 연결을 다시 시작하세요."

// errorBody is a JSON refusal; an agent_rate refusal also names when a new agent fits again.
func errorBody(e error) map[string]string {
	v := map[string]string{"error": e.Error()}
	if r, ok := e.(agentRefused); ok && !r.Retry.IsZero() {
		v["retry_at"] = r.Retry.UTC().Add(time.Second - 1).Truncate(time.Second).Format(time.RFC3339)
	}
	return v
}

func connectionResponse(w http.ResponseWriter, value any, err error) {
	if v, ok := value.(map[string]string); ok && v["error"] != "" {
		writeJSON(w, statusFor(fault(v["error"])), connectBody(v))
		return
	}
	if err != nil {
		writeJSON(w, statusFor(err), connectBody(errorBody(err))) // the store stopped mid-request
		return
	}
	respond(w, value, nil)
}

// connectBody adds the cause and next step to a /v1/connect/ refusal. Only the connect flow says "connect again"; the
// same codes elsewhere (/v1/send, /v1/agents) mean something else.
func connectBody(v map[string]string) map[string]string {
	if next := connectNext[v["error"]]; next != "" {
		v["error_description"] = next
	}
	return v
}

// deviceOutcome is what the member who started an attempt sees on a revisit once it is approved or ended (W-01).
func (st *State) deviceOutcome(c *Connection) map[string]any {
	titles := map[string]string{"consumed": "이 연결은 완료됐습니다", "approved": "연결을 승인했습니다", "cancelled": "이 연결은 취소됐습니다", "expired": "이 연결은 만료됐습니다"}
	if titles[c.State] == "" {
		return nil
	}
	name := c.Name
	if a := st.Agents[c.Agent]; a != nil {
		name = agentName(a) // the owner may have renamed it since
	}
	return map[string]any{"Title": titles[c.State], "Outcome": c.State, "Name": name}
}

// Shown to a person mid-connection: another account (remote_account here and in consentRefused) and a server that
// could not answer (unavailable). Each keeps the older sentence and adds the cause or the way back.
const (
	otherAccount       = "지금 로그인한 계정이 이 연결을 시작한 Google 계정과 다르거나 로그인이 끝났습니다. 이 연결을 시작한 Google 계정으로 다시 시작하세요."
	otherAccountNext   = "다른 계정으로 계속하려면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."
	deviceOtherAccount = otherAccount + " " + otherAccountNext
	connectUnavailable = "지금 서버가 응답하지 못해 연결을 이어 가지 못했습니다. 잠시 뒤 다시 시도하세요. 앱이 보여 준 연결 링크를 다시 여세요. 10분이 지나 링크가 만료됐으면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."
)

func (s *Service) devicePage(w http.ResponseWriter, r *http.Request) {
	back := "/home"
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, session, e := s.memberHit(w, st, r, now)
		c := st.Connections[r.PathValue("id")]
		// Only the member who started the attempt learns its state or agent name; anyone else keeps the generic refusal.
		if c != nil && c.Device && c.Owner != "" && e == nil && st.Members[id].Owner == c.Owner {
			if c.State == "refused" {
				back = "/home/agents" // a refused key connection returns to the agents it was for (V-CS-04)
				refusedErr := agentRefused{c.Refused, c.Retry}
				return refusal{statusFor(refusedErr), safeProblem(refusedErr), false, false}, nil
			}
			if v := st.deviceOutcome(c); v != nil {
				return v, nil
			}
		}
		if c == nil || !c.Device || !c.open(now) || !now.Before(c.Exp) {
			return refusal{401, safeProblem(fault("invalid_auth")), false, false}, nil
		}
		if c.Owner != "" && (e != nil || st.Members[id].Owner != c.Owner) {
			return refusal{403, deviceOtherAccount, false, false}, nil
		}
		public, _ := base64.RawURLEncoding.DecodeString(c.Public)
		v := map[string]any{"Title": "내 클라이언트 연결", "ConnectionID": r.PathValue("id"), "Fingerprint": fingerprint(public), "Exp": clock(c.Exp), "Client": clientName(c.Host), "Google": s.Google != nil, "Here": "/connect/" + r.PathValue("id")}
		v["Login"] = c.Owner == "" || e != nil || now.Sub(session.Verified) >= reauthWindow
		if c.Owner != "" {
			v["Name"] = st.defaultName(c.Owner, c.Host, responseLang(w))
			maps.Copy(v, st.deviceChoice(c.Owner))
		}
		return v, nil
	})
	if err != nil {
		refused(w, "클라이언트 연결", refusal{503, connectUnavailable, false, false})
		return
	}
	if v, ok := value.(refusal); ok {
		refusedTo(w, "클라이언트 연결", v, back)
		return
	}
	render(w, 200, "device", value.(map[string]any))
}
