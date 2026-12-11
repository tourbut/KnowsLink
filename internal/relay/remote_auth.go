// Remote OAuth binds each explicitly approved host installation to its own Google member agent and key.
package relay

import (
	"bytes"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const remoteScope = "knowslink.text"
const remoteLifetime = 30 * 24 * time.Hour
const remoteAccessLifetime = time.Hour

// remoteKid starts the key ID of an installation key made since rotateInstalls; "remote_" starts an older one, which may
// lie unsealed in an old backup. The ID is the mark, so a rolled-back relay that rewrites the state cannot lose it.
const remoteKid = "remote2_"

type remoteClient struct {
	Name      string
	Redirects []string
	Exp       time.Time
}
type remoteAttempt struct {
	Client, Redirect, Challenge, State, Resource, Owner string
	Exp                                                 time.Time
}
type remoteCode struct {
	Install, Client, Redirect, Challenge, Resource string
	Exp                                            time.Time
}
type remoteToken struct {
	Install, Client, Resource, Kind string
	Exp                             time.Time
}
type remoteInstall struct {
	Owner, Agent, Kid string
	Private           installKey
	Exp               time.Time
	Replaced          string                     `json:",omitempty"` // hash of the refresh token made under the key rotateInstalls replaced
	Inbox             map[string]json.RawMessage `json:"-"`          // Redis only (ephemeral.go)
}

// installKey is an installation's Ed25519 private key, or the sealed text of one (additional data: the installation ID).
// Sealed, it is stored as that text: a relay from before sealing fails to decode the state and refuses every request,
// instead of taking the installation for a dead one and revoking its agent.
type installKey []byte

func (k installKey) sealed() bool {
	return len(k) != ed25519.PrivateKeySize && bytes.HasPrefix(k, []byte("sealed:"))
}

func (k installKey) MarshalText() ([]byte, error) {
	if k.sealed() {
		return k, nil
	}
	return base64.StdEncoding.AppendEncode(nil, k), nil
}

func (k *installKey) UnmarshalText(text []byte) (err error) {
	if *k = bytes.Clone(text); k.sealed() {
		return nil
	}
	*k, err = base64.StdEncoding.AppendDecode(nil, text)
	return err
}

type remoteState struct {
	Clients       map[string]*remoteClient
	Attempts      map[string]*remoteAttempt
	Codes         map[string]*remoteCode
	Tokens        map[string]*remoteToken
	Installs      map[string]*remoteInstall
	Subscriptions map[string]*remoteSubscription
	// Routines maps an agent ID to its Grok Bot routine wake (routine_wake.go); absent in state written before it.
	Routines map[string]*routineWake `json:",omitempty"`
}

func (st *State) remote() *remoteState {
	if st.Remote == nil {
		st.Remote = &remoteState{map[string]*remoteClient{}, map[string]*remoteAttempt{}, map[string]*remoteCode{}, map[string]*remoteToken{}, map[string]*remoteInstall{}, map[string]*remoteSubscription{}, map[string]*routineWake{}}
	}
	return st.Remote
}

func (st *State) remoteInstall(id string, now time.Time) (*remoteInstall, error) {
	if st.Remote == nil {
		return nil, fault("invalid_auth")
	}
	i := st.Remote.Installs[id]
	if i == nil || !now.Before(i.Exp) || !st.publicOwner(i.Owner) {
		return nil, fault("invalid_auth")
	}
	a := st.Agents[i.Agent]
	if a == nil || a.Revoked || a.Owner != i.Owner {
		return nil, fault("invalid_auth")
	}
	k := a.Keys[i.Kid]
	// A sealed key is checked where it is used: one that does not open must not end the installation (sweepRemote).
	if k == nil || k.Revoked || !i.Private.sealed() && !k.matches(i.Private) {
		return nil, fault("invalid_auth")
	}
	return i, nil
}

func (k *Key) matches(private []byte) bool {
	return len(private) == ed25519.PrivateKeySize && hmac.Equal(k.Public, ed25519.PrivateKey(private).Public().(ed25519.PublicKey))
}

// signingKey returns the private key of live installation i. One that does not open (a lost KNOWSLINK_SEAL_KEY) is
// unavailable, so a host keeps its tokens and tries again.
func (st *State) signingKey(i *remoteInstall) (ed25519.PrivateKey, error) {
	if !i.Private.sealed() {
		return ed25519.PrivateKey(i.Private), nil
	}
	for id, other := range st.Remote.Installs {
		if other != i {
			continue
		}
		if plain, err := st.Sealer.Open(string(i.Private), id); err == nil && st.Agents[i.Agent].Keys[i.Kid].matches([]byte(plain)) {
			return ed25519.PrivateKey(plain), nil
		}
	}
	return nil, fault("unavailable")
}

// sealInstalls moves every installation key, plain or under an older seal key, to the current one; a key that does not open
// stays as it is and counts as unreadable.
func (st *State) sealInstalls() (unreadable int) {
	if st.Sealer == nil || st.Remote == nil {
		return 0
	}
	for id, i := range st.Remote.Installs {
		if !i.Private.sealed() {
			if len(i.Private) == ed25519.PrivateKeySize {
				i.Private = installKey(st.Sealer.Seal(string(i.Private), id))
			}
			continue
		}
		out, changed, err := st.Sealer.Reseal(string(i.Private), id)
		if err != nil {
			unreadable++
		} else if changed {
			i.Private = installKey(out)
		}
	}
	return unreadable
}

func newInstallKey(now time.Time) (string, *Key, ed25519.PrivateKey, error) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", nil, nil, fault("unavailable")
	}
	return remoteKid + hex.EncodeToString(public), &Key{Public: public, Changed: now}, private, nil
}

// rotateInstalls gives each live installation with an older key (remoteKid) a new one and revokes the old, so a private
// key read from an old backup signs and proves nothing (SAR-REMOTE-KEY-ROTATE-001). Every commit runs it, so a failed one
// is simply repeated. The installation itself stays: issued tokens are looked up by hash, and its grants, files and
// messages under way follow the new key. A key that does not open waits, since a wrong KNOWSLINK_SEAL_KEY would seal the
// new one too.
func (st *State) rotateInstalls(now time.Time) {
	if st.Sealer == nil || st.Remote == nil {
		return
	}
	rotated := 0
	for id, i := range st.Remote.Installs {
		if _, err := st.remoteInstall(id, now); err != nil || strings.HasPrefix(i.Kid, remoteKid) {
			continue
		}
		if _, err := st.signingKey(i); err != nil {
			continue
		}
		kid, key, private, err := newInstallKey(now)
		if err != nil {
			continue
		}
		a, old := st.Agents[i.Agent], i.Kid
		a.Keys[old].Revoked, a.Keys[old].Changed = true, now
		a.Keys[kid] = key
		i.Kid, i.Private = kid, installKey(st.Sealer.Seal(string(private), id))
		for hash, t := range st.Remote.Tokens {
			if t.Install == id && t.Kind == "refresh" {
				i.Replaced = hash
			}
		}
		for _, g := range st.Grants {
			for agent, kids := range map[string][]string{g.From: g.FromKeys, g.To: g.ToKeys} {
				if at := slices.Index(kids, old); agent == i.Agent && at >= 0 {
					kids[at] = kid
				}
			}
		}
		for _, f := range st.Files {
			if f.From == i.Agent && f.Kid == old {
				f.Kid = kid
			}
		}
		for _, m := range st.Messages {
			if m.Receipt.From != i.Agent || m.Kid != old {
				continue
			}
			m.Kid = kid
			if e, err := parsePublicText(m.Envelope); err == nil { // else already received, its text erased
				e.sign(kid, private)
				m.Envelope, _ = json.Marshal(e)
			}
		}
		rotated++
	}
	if rotated > 0 {
		log.Printf("remote installation keys replaced: %d", rotated)
	}
}

// CheckSealKey refuses remote MCP without a seal key, since every installation's private key would be stored plain.
func (s *Service) CheckSealKey() error {
	if s.remoteOrigin() != "" && s.Sealer == nil {
		return errors.New("KNOWSLINK_SEAL_KEY is required with Google login: remote MCP seals installation keys with it")
	}
	return nil
}

// remoteKids holds the kid of each live remote installation of agent.
func (st *State) remoteKids(agent string, now time.Time) map[string]bool {
	kids := map[string]bool{}
	if st.Remote != nil {
		for id, i := range st.Remote.Installs {
			if _, err := st.remoteInstall(id, now); err == nil && i.Agent == agent {
				kids[i.Kid] = true
			}
		}
	}
	return kids
}

func (st *State) remotePrincipal(token, resource string, now time.Time) (string, *remoteInstall, error) {
	if st.Remote == nil || len(token) != 43 {
		return "", nil, fault("invalid_auth")
	}
	t := st.Remote.Tokens[hashToken(token)]
	if t == nil || t.Kind != "access" || t.Resource != resource || !now.Before(t.Exp) {
		return "", nil, fault("invalid_auth")
	}
	i, err := st.remoteInstall(t.Install, now)
	return t.Install, i, err
}

// dropInstalls ends every remote installation of agent with its codes, tokens and subscriptions, without revoking the
// agent (the sweep would, for a dead installation): a reattach takes the agent over.
func (st *State) dropInstalls(agent string) {
	if st.Remote == nil {
		return
	}
	r, gone := st.Remote, map[string]bool{}
	for id, i := range r.Installs {
		if i.Agent == agent {
			gone[id] = true
			delete(r.Installs, id)
		}
	}
	for id, c := range r.Codes {
		if gone[c.Install] {
			delete(r.Codes, id)
		}
	}
	for id, t := range r.Tokens {
		if gone[t.Install] {
			delete(r.Tokens, id)
		}
	}
	for id, s := range r.Subscriptions {
		if gone[s.Install] {
			delete(r.Subscriptions, id)
		}
	}
}

func (st *State) sweepRemote(now time.Time) {
	if st.Remote == nil {
		return
	}
	r := st.Remote
	for id, c := range r.Clients {
		if !now.Before(c.Exp) {
			delete(r.Clients, id)
		}
	}
	for id, a := range r.Attempts {
		if !now.Before(a.Exp) {
			delete(r.Attempts, id)
		}
	}
	for id, c := range r.Codes {
		if !now.Before(c.Exp) {
			delete(r.Codes, id)
		}
	}
	for id, t := range r.Tokens {
		_, err := st.remoteInstall(t.Install, now)
		if !now.Before(t.Exp) || err != nil {
			delete(r.Tokens, id)
		}
	}
	for id, sub := range r.Subscriptions {
		if !now.Before(sub.Rotated.Add(time.Minute)) {
			sub.OldSecret = ""
		}
		_, err := st.remoteInstall(sub.Install, now)
		if !now.Before(sub.Exp) || err != nil {
			delete(r.Subscriptions, id)
		}
	}
	for id, i := range r.Installs {
		for mid := range i.Inbox {
			m := st.Messages[mid]
			if m == nil || !st.current(m) || !now.Before(m.Receipt.Exp) {
				delete(i.Inbox, mid)
			}
		}
		if _, err := st.remoteInstall(id, now); err != nil {
			if a := st.Agents[i.Agent]; a != nil {
				a.Revoked = true
				a.Changed = now
				revokeKeys(a, now)
			}
			delete(r.Installs, id)
		}
	}
	for agent := range r.Routines {
		if !st.remoteAgent(agent, now) {
			delete(r.Routines, agent)
		}
	}
}

func (s *Service) remoteOrigin() string {
	if s.Google == nil {
		return ""
	}
	u, err := url.Parse(s.Google.config.RedirectURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return ""
	}
	return "https://" + u.Host
}

func (st *State) remoteCredentials(live map[string]honored) {
	if st.Remote == nil {
		return
	}
	for id, t := range st.Remote.Tokens {
		if t.Kind == "access" {
			if i, e := st.remoteInstall(t.Install, time.Time{}); e == nil {
				live[id] = honored{kind: "remote", id: i.Agent}
			}
		}
	}
}

func remoteURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= 2048 && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && (u.Port() == "" || u.Port() == "443") && !strings.ContainsAny(u.Host, "\\\r\n")
}

// redirectURL admits an HTTPS callback or, per the MCP authorization rules, a loopback one: Cursor-backed hosts such as
// Grok Bot register their desktop http://localhost callback beside the web one, and PKCE still binds the code.
func redirectURL(raw string) bool {
	u, err := url.Parse(raw)
	loopback := err == nil && len(raw) <= 2048 && u.Scheme == "http" && u.User == nil && u.Fragment == "" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")
	return remoteURL(raw) || loopback
}

func (s *Service) remoteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", s.remoteMetadata(false))
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp", s.remoteMetadata(false))
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", s.remoteMetadata(true))
	mux.HandleFunc("POST /remote/oauth/register", s.remoteRegister)
	mux.HandleFunc("GET /remote/oauth/authorize", s.remoteAuthorize)
	mux.HandleFunc("POST /remote/oauth/token", s.remoteToken)
	mux.HandleFunc("POST /remote/oauth/revoke", s.remoteRevoke)
	mux.HandleFunc("GET /remote/consent/{id}", s.remoteConsent)
	mux.HandleFunc("POST /remote/consent/{id}", s.remoteConsent)
	// Stateless Streamable HTTP has no SSE or DELETE session, so ServeMux answers other /mcp methods 405 (Allow: POST).
	mux.HandleFunc("POST /mcp", s.remoteMCP)
}

func (s *Service) remoteMetadata(auth bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o := s.remoteOrigin()
		if o == "" {
			writeJSON(w, 503, map[string]string{"error": "temporarily_unavailable"})
			return
		}
		v := map[string]any{"resource": o + "/mcp", "authorization_servers": []string{o}, "scopes_supported": []string{remoteScope}, "bearer_methods_supported": []string{"header"}}
		if auth {
			v = map[string]any{"issuer": o, "authorization_response_iss_parameter_supported": true, "authorization_endpoint": o + "/remote/oauth/authorize", "token_endpoint": o + "/remote/oauth/token", "registration_endpoint": o + "/remote/oauth/register", "revocation_endpoint": o + "/remote/oauth/revoke", "token_endpoint_auth_methods_supported": []string{"none"}, "revocation_endpoint_auth_methods_supported": []string{"none"}, "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code", "refresh_token"}, "code_challenge_methods_supported": []string{"S256"}, "scopes_supported": []string{remoteScope}}
		}
		writeJSON(w, 200, v)
	}
}

func (s *Service) remoteRegister(w http.ResponseWriter, r *http.Request) {
	if s.remoteOrigin() == "" {
		writeJSON(w, 503, map[string]string{"error": "temporarily_unavailable"})
		return
	}
	var in struct {
		Name            string   `json:"client_name"`
		Redirects       []string `json:"redirect_uris"`
		Method          string   `json:"token_endpoint_auth_method"`
		Grants          []string `json:"grant_types"`
		Responses       []string `json:"response_types"`
		Scope           string   `json:"scope"`
		ClientURI       string   `json:"client_uri,omitempty"`
		LogoURI         string   `json:"logo_uri,omitempty"`
		Contacts        []string `json:"contacts,omitempty"`
		SoftwareID      string   `json:"software_id,omitempty"`
		SoftwareVersion string   `json:"software_version,omitempty"`
		// MCP 2026-07-28 clients MUST send it during DCR; RFC 7591 has the server ignore metadata it does not act on.
		ApplicationType string `json:"application_type,omitempty"`
	}
	if decodeCommand(w, r, &in) != nil || len(in.Name) > 128 || len(in.Redirects) == 0 || len(in.Redirects) > 5 || (in.Method != "" && in.Method != "none") || (in.Scope != "" && in.Scope != remoteScope) {
		writeJSON(w, 400, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	if slices.ContainsFunc(in.Redirects, func(u string) bool { return !redirectURL(u) }) {
		writeJSON(w, 400, map[string]string{"error": "invalid_redirect_uri"})
		return
	}
	if slices.ContainsFunc(in.Grants, func(g string) bool { return g != "authorization_code" && g != "refresh_token" }) || slices.ContainsFunc(in.Responses, func(v string) bool { return v != "code" }) {
		writeJSON(w, 400, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	id := randomToken()
	_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		rs := st.remote()
		if len(rs.Clients) >= 1000 {
			return nil, fault("capacity")
		}
		rs.Clients[id] = &remoteClient{in.Name, in.Redirects, now.Add(remoteLifetime)}
		return nil, nil
	})
	if err != nil {
		writeJSON(w, statusFor(err), map[string]string{"error": "temporarily_unavailable"})
		return
	}
	writeJSON(w, 201, map[string]any{"client_id": id, "client_name": in.Name, "redirect_uris": in.Redirects, "token_endpoint_auth_method": "none", "grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"}, "scope": remoteScope})
}

func (s *Service) remoteAuthorize(w http.ResponseWriter, r *http.Request) {
	o := s.remoteOrigin()
	q := r.URL.Query()
	challenge, e := base64.RawURLEncoding.DecodeString(q.Get("code_challenge"))
	if o == "" || q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || e != nil || len(challenge) != 32 || q.Get("resource") != o+"/mcp" || (q.Get("scope") != "" && q.Get("scope") != remoteScope) || len(q.Get("state")) > 2048 {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	id := randomToken()
	_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		rs := st.remote()
		c := rs.Clients[q.Get("client_id")]
		if c == nil || !now.Before(c.Exp) || !slices.Contains(c.Redirects, q.Get("redirect_uri")) {
			return nil, fault("invalid_auth")
		}
		if len(rs.Attempts) >= 1000 {
			return nil, fault("capacity")
		}
		rs.Attempts[id] = &remoteAttempt{Client: q.Get("client_id"), Redirect: q.Get("redirect_uri"), Challenge: q.Get("code_challenge"), State: q.Get("state"), Resource: o + "/mcp", Exp: now.Add(codeTTL)}
		return nil, nil
	})
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	http.Redirect(w, r, "/remote/consent/"+id, 303)
}

// remoteTemplates join the member set so the consent and return screens follow the same language choice.
const remoteTemplates = `
{{define "remote"}}<!doctype html><html lang="{{lang}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>KnowsLink 원격 연결</title>` + memberStyle + `<a class="skip" href="#main">본문으로 건너뛰기</a><header class="top"><span class="brand">KnowsLink</span>{{template "lang-nav" .}}</header><main id="main" class="page"><h1>원격 호스트 연결</h1>{{if .Problem}}<p class="problem" role="alert" id="name-error">{{.Problem}}</p>{{end}}{{if .Notice}}<p class="note" role="status">{{.Notice}}</p>{{end}}<section aria-label="연결 요청"><p>클라이언트: {{.Name}}</p><p>반환 주소: {{.Redirect}}</p><p>이 설치는 연결한 상대와 텍스트를 명시적으로 주고받을 수 있으며 자동 답장 권한은 없습니다. 서명키와 webhook 비밀값은 KnowsLink 서버의 비공개 DB에 보관합니다.</p>{{if .Login}}<form method="post" action="/auth/google"><input type="hidden" name="remote" value="{{.ID}}"><button class="primary">Google 계정 확인</button></form>{{else}}<form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}">{{template "reattach" .}}<label for="remote-agent-name">에이전트 이름</label><input id="remote-agent-name" name="name" required maxlength="80" value="{{.AgentName}}" aria-describedby="remote-name-help{{if .Problem}} name-error{{end}}"><p id="remote-name-help">친구에게도 이 이름이 보입니다.</p><button class="primary" name="decision" value="approve">이 설치 연결 승인</button><button name="decision" value="deny" formnovalidate>취소</button></form>{{end}}<p><a href="/home/agents">내 에이전트 관리</a></p></section></main></html>{{end}}
{{define "reattach"}}{{if .Own}}<fieldset role="radiogroup" aria-describedby="reattach-help"><legend>연결할 에이전트</legend><label class="choice"><input type="radio" name="reattach" value=""{{if not .Reattach}} checked{{end}}><span>새 에이전트로 연결</span></label>{{range .Own}}<label class="choice"><input type="radio" name="reattach" value="{{.ID}}"{{if eq $.Reattach .ID}} checked{{end}}><span>기존 에이전트 이어 쓰기: {{template "human-agent-label" .}}</span></label>{{end}}<p id="reattach-help" class="muted">이어 쓰면 에이전트 ID·이름·친구·사전 승인은 그대로이고 키만 바뀝니다. 이름 칸은 새 에이전트에만 씁니다.</p><p class="note reattach-warn" role="note">이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다.</p></fieldset>{{end}}{{end}}
{{define "remote-return"}}<!doctype html><html lang="{{lang}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><meta http-equiv="refresh" content="0;url={{.Target}}"><title>KnowsLink 원격 연결</title>` + memberStyle + `<a class="skip" href="#main">본문으로 건너뛰기</a><header class="top"><span class="brand">KnowsLink</span></header><main id="main" class="page"><h1>앱으로 돌아가는 중</h1><section aria-label="다음 동작"><p>이 화면은 연결 완료를 뜻하지 않습니다. 앱에서 연결 결과를 확인하세요.</p><p>자동으로 이동하지 않으면 1분 안에 아래 링크를 누르세요.</p><p><a href="{{.Target}}">연결을 시작한 앱으로 돌아가기</a></p><p class="muted">1분이 지나 링크가 만료되면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.</p></section></main></html>{{end}}
`

func (s *Service) remoteConsent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	id, token := r.PathValue("id"), readCookie(r, sessionCookie)
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		rs := st.remote()
		a := rs.Attempts[id]
		if a == nil || !now.Before(a.Exp) {
			return nil, fault("invalid_auth")
		}
		c := rs.Clients[a.Client]
		if c == nil || !now.Before(c.Exp) {
			return nil, fault("invalid_auth")
		}
		member, session, e := st.session(token, now)
		if e == nil {
			memberLang(w, r, st.Members[member])
		}
		login := e != nil || a.Owner == "" || st.Members[member].Owner != a.Owner || st.Members[member].Issuer != googleIssuer || now.Sub(session.Verified) >= reauthWindow
		view := map[string]any{"Name": c.Name, "Redirect": a.Redirect, "ID": id, "CSRF": csrf(token, id)}
		if !login {
			view["Own"] = st.humanAgents(a.Owner)
		}
		if r.Method == "GET" {
			view["Login"] = login
			if !login {
				host := "" // A-04: numbered "내 에이전트 N" when taken; a self-declared Grok client only changes the editable suggestion
				if strings.Contains(strings.ToLower(c.Name), "grok") {
					host = "grok"
				}
				// F-01: no takeover preselected here; the client name is self-declared, so the owner picks the agent.
				view["AgentName"] = st.defaultName(a.Owner, host, "")
			}
			return view, nil
		}
		if login {
			return nil, fault("invalid_auth")
		}
		if !hmac.Equal([]byte(r.PostForm.Get("csrf")), []byte(csrf(token, id))) {
			return nil, fault("invalid_csrf")
		}
		u, _ := url.Parse(a.Redirect)
		q := u.Query()
		q.Set("state", a.State)
		q.Set("iss", s.remoteOrigin())
		if r.PostForm.Get("decision") == "deny" {
			delete(rs.Attempts, id)
			q.Set("error", "access_denied")
			u.RawQuery = q.Encode()
			return u.String(), nil
		}
		if r.PostForm.Get("decision") != "approve" {
			return nil, fault("invalid_schema")
		}
		reattach := r.PostForm.Get("reattach")
		view["Reattach"] = reattach
		name, valid := validName(r.PostForm.Get("name"))
		if !valid && reattach == "" { // a reattached agent keeps its own name
			view["Problem"], view["AgentName"] = nameRefusal(r.PostForm.Get("name"))
			return view, nil
		}
		code, e := st.approveRemote(a, name, reattach, session.Verified, now)
		if _, refused := e.(agentRefused); refused {
			view["AgentName"], view["Problem"] = name, safeProblem(e)
			return view, nil
		}
		if e != nil {
			return nil, e
		}
		delete(rs.Attempts, id)
		q.Set("code", code)
		u.RawQuery = q.Encode()
		return u.String(), nil
	})
	if err != nil {
		render(w, statusFor(err), "refusal", map[string]any{"Title": "원격 연결을 계속할 수 없습니다", "Problem": "연결 요청이 만료되었거나 이미 처리되었습니다. 이전 요청은 다시 사용할 수 없습니다.", "Notice": "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.", "Back": "/home/agents"})
		return
	}
	if target, ok := v.(string); ok {
		// Chromium applies form-action to a form submission's redirects, so a fresh same-origin document navigates instead.
		render(w, 200, "remote-return", map[string]any{"Target": target})
		return
	}
	view, status := v.(map[string]any), 200
	view["Here"] = "/remote/consent/" + id
	if view["Problem"] != nil {
		status = 422
	}
	render(w, status, "remote", view)
}

// approveRemote makes a new agent, or with reattach hands the owner's existing agent to this installation (rekey).
func (st *State) approveRemote(a *remoteAttempt, name, reattach string, verified, now time.Time) (string, error) {
	if a.Owner == "" || !now.Before(a.Exp) || !st.publicOwner(a.Owner) {
		return "", fault("invalid_auth")
	}
	target := st.Agents[reattach]
	if reattach == "" {
		if err := st.agentLimit(a.Owner, now); err != nil {
			return "", err
		}
	} else if now.Sub(verified) >= reauthWindow {
		return "", fault("reauth_required") // also checked by the consent page; a takeover never runs without it
	} else if target == nil || target.Owner != a.Owner || target.Revoked {
		return "", fault("sender_not_allowed") // the server re-checks the submitted ID; the form list is not trusted
	} else if len(target.Keys) >= agentKeyRecords {
		return "", agentRefused{Code: "capacity"}
	}
	r := st.remote()
	if len(r.Installs) >= 500 {
		return "", agentRefused{Code: "service_capacity"}
	}
	kid, key, private, err := newInstallKey(now)
	if err != nil {
		return "", err
	}
	id, agent := randomToken(), newMemberAgentID()
	if target != nil {
		agent = reattach
		st.rekey(agent, kid, key, now)
		target.Client = "원격 호스트"
	} else {
		st.addAgent(agent, &Agent{Name: name, Owner: a.Owner, Client: "원격 호스트", Keys: map[string]*Key{kid: key}}, now)
	}
	r.Installs[id] = &remoteInstall{Owner: a.Owner, Agent: agent, Kid: kid, Private: installKey(private), Exp: now.Add(remoteLifetime)}
	code := randomToken()
	r.Codes[hashToken(code)] = &remoteCode{id, a.Client, a.Redirect, a.Challenge, a.Resource, now.Add(time.Minute)}
	return code, nil
}

func validVerifier(v string) bool {
	if len(v) < 43 || len(v) > 128 {
		return false
	}
	for _, c := range v {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", c)) {
			return false
		}
	}
	return true
}

type remoteGrantRefusal struct{}

func remoteRefreshToken(install, client, resource, nonce string, private []byte) string {
	key := sha256.Sum256(append([]byte("KNOWSLINK-REMOTE-REFRESH\x00"), private...))
	mac := hmac.New(sha256.New, key[:])
	_, _ = mac.Write([]byte(install + "\x00" + client + "\x00" + resource + "\x00" + nonce))
	return "r_" + install + "." + nonce + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// A verified old refresh token identifies its family without retaining an unbounded history of token hashes.
func (st *State) remoteRefreshFamily(raw, client, resource string, now time.Time) (string, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 || !strings.HasPrefix(parts[0], "r_") || len(parts[0]) != 45 || len(parts[1]) != 43 || len(parts[2]) != 43 {
		return "", nil
	}
	install := strings.TrimPrefix(parts[0], "r_")
	i, err := st.remoteInstall(install, now)
	if err != nil {
		return "", nil
	}
	private, err := st.signingKey(i)
	if err != nil {
		return "", err
	}
	expected := remoteRefreshToken(install, client, resource, parts[1], private)
	if !hmac.Equal([]byte(raw), []byte(expected)) && hashToken(raw) != i.Replaced {
		return "", nil
	}
	return install, nil
}

func (st *State) exchangeRemote(form url.Values, resource string, now time.Time) (any, error) {
	r := st.remote()
	client := form.Get("client_id")
	c := r.Clients[client]
	if c == nil || !now.Before(c.Exp) || form.Get("resource") != resource || (form.Get("scope") != "" && form.Get("scope") != remoteScope) {
		return nil, fault("invalid_auth")
	}
	install := ""
	switch form.Get("grant_type") {
	case "authorization_code":
		code := r.Codes[hashToken(form.Get("code"))]
		if code == nil || !now.Before(code.Exp) || code.Client != client || code.Redirect != form.Get("redirect_uri") || code.Resource != resource || !validVerifier(form.Get("code_verifier")) {
			return nil, fault("invalid_auth")
		}
		sum := sha256.Sum256([]byte(form.Get("code_verifier")))
		if !hmac.Equal([]byte(code.Challenge), []byte(base64.RawURLEncoding.EncodeToString(sum[:]))) {
			return nil, fault("invalid_auth")
		}
		install = code.Install
		delete(r.Codes, hashToken(form.Get("code")))
	case "refresh_token":
		t := r.Tokens[hashToken(form.Get("refresh_token"))]
		if t == nil {
			family, err := st.remoteRefreshFamily(form.Get("refresh_token"), client, resource, now)
			if err != nil {
				return nil, err
			}
			if family != "" {
				r.Installs[family].Exp = now
				st.sweepRemote(now)
				// A refusal value commits family revocation; a transaction error would roll it back.
				return remoteGrantRefusal{}, nil
			}
		}
		if t == nil || t.Kind != "refresh" || !now.Before(t.Exp) || t.Client != client || t.Resource != resource {
			return nil, fault("invalid_auth")
		}
		install = t.Install
		// One live token pair per installation; refresh rotates both credentials atomically.
		for id, old := range r.Tokens {
			if old.Install == install {
				delete(r.Tokens, id)
			}
		}
	default:
		return nil, fault("invalid_auth")
	}
	i, e := st.remoteInstall(install, now)
	if e != nil {
		return nil, e
	}
	private, e := st.signingKey(i)
	if e != nil {
		return nil, e
	}
	i.Exp = now.Add(remoteLifetime)
	c.Exp = now.Add(remoteLifetime)
	access := randomToken()
	refresh := remoteRefreshToken(install, client, resource, randomToken(), private)
	r.Tokens[hashToken(access)] = &remoteToken{install, client, resource, "access", now.Add(remoteAccessLifetime)}
	r.Tokens[hashToken(refresh)] = &remoteToken{install, client, resource, "refresh", now.Add(remoteLifetime)}
	return map[string]any{"access_token": access, "token_type": "Bearer", "expires_in": int(remoteAccessLifetime / time.Second), "refresh_token": refresh, "scope": remoteScope, "resource": resource}, nil
}

func (s *Service) remoteToken(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if s.remoteOrigin() == "" || r.ParseForm() != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		return st.exchangeRemote(r.PostForm, s.remoteOrigin()+"/mcp", now)
	})
	if err != nil && statusFor(err) == 503 {
		writeJSON(w, 503, map[string]string{"error": "temporarily_unavailable"})
		return
	}
	_, refused := v.(remoteGrantRefusal)
	if err != nil || refused {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	writeJSON(w, 200, v)
}

func (s *Service) remoteRevoke(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		rs := st.remote()
		t := rs.Tokens[hashToken(r.PostForm.Get("token"))]
		if t == nil || t.Client != r.PostForm.Get("client_id") {
			return nil, nil
		}
		if i := rs.Installs[t.Install]; i != nil {
			i.Exp = now
		}
		st.sweepRemote(now)
		return nil, nil
	})
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "temporarily_unavailable"})
		return
	}
	w.WriteHeader(200)
}
