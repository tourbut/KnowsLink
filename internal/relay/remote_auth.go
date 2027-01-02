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

// eventsScope grants only the arrival stream of an agent an owner already connected by remote MCP (Claude Code channel):
// no agent, key or connection is made or replaced, and the token never reaches /mcp.
const eventsScope = "knowslink.events"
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
	Scope                                               string `json:",omitempty"` // "" is remoteScope
}
type remoteCode struct {
	Install, Client, Redirect, Challenge, Resource string
	Exp                                            time.Time
	Scope                                          string `json:",omitempty"`
}
type remoteToken struct {
	Install, Client, Resource, Kind string
	Exp                             time.Time
	Scope                           string `json:",omitempty"`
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
	// Claude maps an agent ID to its claude.ai scheduled task (claude_wake.go). A separate field so an older relay drops
	// it on its next save instead of sending a Grok webhook request to the Anthropic address.
	Claude map[string]*routineWake `json:",omitempty"`
}

func (st *State) remote() *remoteState {
	if st.Remote == nil {
		st.Remote = &remoteState{map[string]*remoteClient{}, map[string]*remoteAttempt{}, map[string]*remoteCode{}, map[string]*remoteToken{}, map[string]*remoteInstall{}, map[string]*remoteSubscription{}, map[string]*routineWake{}, map[string]*routineWake{}}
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
			if t.Install == id && t.Kind == "refresh" && t.Scope == "" {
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

// endsAgent reports whether revoking kid ends all of agent: sweepRemote revokes an agent whose remote installation has
// lost its key. The key screen says so before the press.
func (st *State) endsAgent(agent, kid string) bool {
	if st.Remote != nil {
		for _, i := range st.Remote.Installs {
			if i.Agent == agent && i.Kid == kid {
				return true
			}
		}
	}
	return false
}

func (st *State) remotePrincipal(token, resource string, now time.Time) (string, *remoteInstall, error) {
	if st.Remote == nil || len(token) != 43 {
		return "", nil, fault("invalid_auth")
	}
	t := st.Remote.Tokens[hashToken(token)]
	if t == nil || t.Kind != "access" || t.Scope != "" || t.Resource != resource || !now.Before(t.Exp) {
		return "", nil, fault("invalid_auth")
	}
	i, err := st.remoteInstall(t.Install, now)
	return t.Install, i, err
}

// eventsPrincipal is the agent whose arrival stream an eventsScope access token reads; nothing else accepts it.
func (st *State) eventsPrincipal(token, resource string, now time.Time) (string, error) {
	if st.Remote == nil || len(token) != 43 {
		return "", fault("invalid_auth")
	}
	t := st.Remote.Tokens[hashToken(token)]
	if t == nil || t.Kind != "events-access" || t.Scope != eventsScope || t.Resource != resource || !now.Before(t.Exp) {
		return "", fault("invalid_auth")
	}
	i, err := st.remoteInstall(t.Install, now)
	if err != nil {
		return "", err
	}
	return i.Agent, nil
}

// eventsInstall is the owner's newest live remote installation of agent, or "".
func (st *State) eventsInstall(owner, agent string, now time.Time) string {
	best := ""
	for id, i := range st.remote().Installs {
		if _, err := st.remoteInstall(id, now); err == nil && i.Owner == owner && i.Agent == agent && (best == "" || i.Exp.After(st.Remote.Installs[best].Exp)) {
			best = id
		}
	}
	return best
}

// dropInstalls ends every remote installation of agent with its codes, tokens and subscriptions, without revoking the
// agent (the sweep would, for a dead installation): a reattach takes the agent over, with what it had not acknowledged.
func (st *State) dropInstalls(agent string) {
	if st.Remote == nil {
		return
	}
	r, gone := st.Remote, map[string]bool{}
	for id, i := range r.Installs {
		if i.Agent == agent {
			gone[id] = true
			st.requeueInbox(i)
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

// requeueInbox puts the texts that i received but never acknowledged back in the queue, so whichever connection takes the
// agent over receives them, and a sender reads "expired" instead of "read" when none does. An answered one was read.
func (st *State) requeueInbox(i *remoteInstall) {
	for id, raw := range i.Inbox {
		m := st.Messages[id]
		if m == nil || m.Receipt.State != "delivered" || m.ReplyID != "" {
			continue
		}
		m.Receipt.State, m.Envelope, m.Completion = "queued", raw, ""
		m.SessionSeen, m.Persisted, m.Attempts = time.Time{}, false, 0
		if parent := st.Messages[m.Parent]; parent != nil {
			parent.Completion = "received" // its answer is on the way again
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
	for _, set := range []map[string]*routineWake{r.Routines, r.Claude} {
		for agent := range set {
			if !st.remoteAgent(agent, now) {
				delete(set, agent)
			}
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
		if t.Kind == "access" || t.Kind == "events-access" {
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

// oauthNext is the error_description (RFC 6749 section 5.2, RFC 7591 section 3.2.2) of each refusal that reaches the
// connecting app as JSON: the cause and what the person does next, since many apps show it as it is. The RFC allows only
// ASCII without quotes or backslashes, so it is English; the web connection guide explains the same codes in both languages.
var oauthNext = map[string]string{
	"invalid_client_metadata": "This server cannot accept the registration this app sent. Update the app, remove KnowsLink from it and add it again as the KnowsLink web page shows.",
	"invalid_redirect_uri":    "This server cannot send the sign-in back to the address this app gave. Update the app and connect again; if it still fails, use another app that the KnowsLink web page lists.",
	"invalid_request":         "This server cannot read the sign-in request this app sent. Update the app, then connect KnowsLink again.",
	"invalid_grant":           "This sign-in is no longer valid: it expired, was already used, or the connection was ended or replaced. Sign in to KnowsLink again from the app.",
	"temporarily_unavailable": "KnowsLink cannot answer right now. Wait a few minutes, then connect again from the app.",
	// Admission refused before the endpoint ran (capacityResponse, rateRefused): nothing was handled, so trying again is safe.
	"capacity":     "KnowsLink is handling as many requests as it can right now, so this one was not handled. Wait a moment, then try again from the app.",
	"rate_limited": "Too many requests came in, so this one was not handled. Wait until the retry time this answer gives, then try again from the app.",
	// Admission could not read the body (bodyUnread): over its limit or cut off, so nothing was handled.
	"invalid_json": "This server could not read the request this app sent: it was too large or arrived incomplete, so it was not handled. Update the app, then connect KnowsLink again.",
	// Admission could not reach the store (admissionFailed), so the endpoint never ran and a sign-in code stays unused.
	"unavailable": "KnowsLink cannot answer right now, so this request was not handled. Wait a few minutes, then try again; if the app still shows this, connect KnowsLink again from the app.",
}

func oauthRefused(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code, "error_description": oauthNext[code]})
}

func (s *Service) remoteMetadata(auth bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o := s.remoteOrigin()
		if o == "" {
			oauthRefused(w, 503, "temporarily_unavailable")
			return
		}
		v := map[string]any{"resource": o + "/mcp", "authorization_servers": []string{o}, "scopes_supported": []string{remoteScope, eventsScope}, "bearer_methods_supported": []string{"header"}}
		if auth {
			v = map[string]any{"issuer": o, "authorization_response_iss_parameter_supported": true, "authorization_endpoint": o + "/remote/oauth/authorize", "token_endpoint": o + "/remote/oauth/token", "registration_endpoint": o + "/remote/oauth/register", "revocation_endpoint": o + "/remote/oauth/revoke", "token_endpoint_auth_methods_supported": []string{"none"}, "revocation_endpoint_auth_methods_supported": []string{"none"}, "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code", "refresh_token"}, "code_challenge_methods_supported": []string{"S256"}, "scopes_supported": []string{remoteScope, eventsScope}}
		}
		writeJSON(w, 200, v)
	}
}

func (s *Service) remoteRegister(w http.ResponseWriter, r *http.Request) {
	if s.remoteOrigin() == "" {
		oauthRefused(w, 503, "temporarily_unavailable")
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
	if decodeCommand(w, r, &in) != nil || len(in.Name) > 128 || len(in.Redirects) == 0 || len(in.Redirects) > 5 || (in.Method != "" && in.Method != "none") || !knownScope(in.Scope) {
		oauthRefused(w, 400, "invalid_client_metadata")
		return
	}
	if slices.ContainsFunc(in.Redirects, func(u string) bool { return !redirectURL(u) }) {
		oauthRefused(w, 400, "invalid_redirect_uri")
		return
	}
	if slices.ContainsFunc(in.Grants, func(g string) bool { return g != "authorization_code" && g != "refresh_token" }) || slices.ContainsFunc(in.Responses, func(v string) bool { return v != "code" }) {
		oauthRefused(w, 400, "invalid_client_metadata")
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
		oauthRefused(w, statusFor(err), "temporarily_unavailable")
		return
	}
	writeJSON(w, 201, map[string]any{"client_id": id, "client_name": in.Name, "redirect_uris": in.Redirects, "token_endpoint_auth_method": "none", "grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"}, "scope": remoteScope})
}

func (s *Service) remoteAuthorize(w http.ResponseWriter, r *http.Request) {
	o := s.remoteOrigin()
	q := r.URL.Query()
	challenge, e := base64.RawURLEncoding.DecodeString(q.Get("code_challenge"))
	if o == "" || q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || e != nil || len(challenge) != 32 || q.Get("resource") != o+"/mcp" || !knownScope(q.Get("scope")) || len(q.Get("state")) > 2048 {
		authorizeRefused(w, r, fault("invalid_schema"))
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
		a := &remoteAttempt{Client: q.Get("client_id"), Redirect: q.Get("redirect_uri"), Challenge: q.Get("code_challenge"), State: q.Get("state"), Resource: o + "/mcp", Exp: now.Add(codeTTL)}
		if q.Get("scope") == eventsScope {
			a.Scope = eventsScope
		}
		rs.Attempts[id] = a
		return nil, nil
	})
	if err != nil {
		authorizeRefused(w, r, err)
		return
	}
	http.Redirect(w, r, "/remote/consent/"+id, 303)
}

// authorizeNext is the one error_description of every JSON authorize refusal: an app learns no more than invalid_request
// about which cause it was (D204), so the text names all four side by side, a bad request, an unknown or expired
// registration, too many attempts and a server that cannot answer, and gives the next step that holds for each.
const authorizeNext = "KnowsLink cannot start this sign-in now: the app may have sent a request this server cannot accept, its registration may be missing or expired, or the server may be busy or unable to answer. Wait 10 minutes, then connect KnowsLink again from the app. If it still fails, update the app, remove KnowsLink from it and add it again as the KnowsLink web page shows."

// authorizeRefused answers a refused authorize request: a person's browser gets the cause and the next step as a page,
// any other client the same status and text as JSON. It never redirects, as the redirect address is not proven here.
func authorizeRefused(w http.ResponseWriter, r *http.Request, err error) {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		writeJSON(w, 400, map[string]string{"error": "invalid_request", "error_description": authorizeNext})
		return
	}
	problem, notice := "지금 서버가 요청을 처리하지 못했습니다.", "잠시 뒤 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."
	switch err.Error() {
	case "invalid_schema":
		problem, notice = "연결을 시작한 앱이 보낸 요청을 이 서버가 받을 수 없습니다.", "앱을 최신 버전으로 올린 뒤 KnowsLink를 지우고 웹의 설치 안내에 있는 주소로 다시 추가하세요."
	case "invalid_auth":
		problem, notice = "이 앱의 KnowsLink 등록이 없거나 만료되었습니다.", "앱에서 KnowsLink를 지우고 다시 추가한 뒤 로그인하세요."
	case "capacity":
		problem, notice = "연결 요청이 몰려 지금은 새 연결을 시작할 수 없습니다.", "10분 뒤 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."
	}
	render(w, 400, "refusal", map[string]any{"Title": "원격 연결을 계속할 수 없습니다", "Problem": problem, "Notice": notice, "Back": "/"})
}

// remoteTemplates join the member set so the consent and return screens follow the same language choice.
const remoteTemplates = `
{{define "remote"}}<!doctype html><html lang="{{lang}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>KnowsLink 원격 연결</title>` + memberStyle + `<a class="skip" href="#main">본문으로 건너뛰기</a><header class="top"><span class="brand">KnowsLink</span>{{template "lang-nav" .}}</header><main id="main" class="page"><h1>원격 호스트 연결</h1>{{if .Problem}}<p class="problem" role="alert" id="name-error">{{.Problem}}</p>{{end}}{{if .Notice}}<p class="note" role="status">{{.Notice}}</p>{{end}}<section aria-label="연결 요청"><p>클라이언트: {{.Name}}</p><p>반환 주소: {{.Redirect}}</p>{{if .Events}}<p>이 앱은 고른 에이전트에 새 메시지가 도착했다는 알림만 받습니다. 메시지를 읽거나 보내지 못하고, 새 에이전트를 만들거나 기존 연결을 끊지 않습니다.</p>{{else}}<p id="scope">승인하면 이 앱이 할 수 있는 일</p><ul aria-labelledby="scope"><li>연결한 상대의 이름을 보고, 메시지와 파일을 주고받습니다.</li><li>메모리를 저장하고 찾고 고치고 지웁니다. 유저 메모리는 내 모든 에이전트가 함께 쓰므로 다른 에이전트가 저장한 것도 포함됩니다.</li></ul><p>자동 답장 권한은 없습니다. 서명키와 webhook 비밀값은 KnowsLink 서버의 비공개 DB에 보관합니다.</p>{{end}}{{if .Account}}<p>승인하는 Google 계정: {{.Account}}</p>{{end}}{{if .Login}}<form method="post" action="/auth/google"><input type="hidden" name="remote" value="{{.ID}}"><button class="primary">Google 계정 확인</button></form>{{else if .Events}}<form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}">{{if .Own}}<fieldset role="radiogroup"><legend>알림을 받을 에이전트</legend>{{range $i, $a := .Own}}<label class="choice"><input type="radio" name="agent" value="{{$a.ID}}" required{{if eq $i 0}} checked{{end}}><span>{{template "human-agent-label" $a}}</span></label>{{end}}</fieldset><button class="primary" name="decision" value="approve">도착 알림 연결 승인</button>{{else}}<p class="note" role="status">원격 MCP로 연결한 에이전트가 없습니다. 먼저 KnowsLink 원격 MCP를 연결하세요.</p>{{end}}<button name="decision" value="deny" formnovalidate>취소</button></form>{{else}}<form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}">{{template "reattach" .}}<label for="remote-agent-name">에이전트 이름</label><input id="remote-agent-name" name="name" required maxlength="80" value="{{.AgentName}}" aria-describedby="remote-name-help{{if and .Problem (not .Invalid)}} name-error{{end}}"><p id="remote-name-help">친구에게도 이 이름이 보입니다.</p>{{template "friend-ask" .}}<button class="primary" name="decision" value="approve">이 설치 연결 승인</button><button name="decision" value="deny" formnovalidate>취소</button></form>{{end}}<p><a href="/home/agents">내 에이전트 관리</a></p></section></main></html>{{end}}
{{define "reattach"}}{{if .Own}}<fieldset role="radiogroup" aria-describedby="reattach-help"><legend>연결할 에이전트</legend><label class="choice"><input type="radio" name="reattach" value=""{{if not .Reattach}} checked{{end}}><span>새 에이전트로 연결</span></label>{{range .Own}}<label class="choice"><input type="radio" name="reattach" value="{{.ID}}"{{if eq $.Reattach .ID}} checked{{end}}><span>기존 에이전트 이어 쓰기: {{template "human-agent-label" .}}</span></label>{{end}}<p id="reattach-help" class="muted">이어 쓰면 에이전트 ID·이름·친구·사전 승인은 그대로이고 키만 바뀝니다. 이름 칸은 새 에이전트에만 씁니다.</p><p class="note reattach-warn" role="note">이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다.</p></fieldset>{{end}}{{end}}
{{define "friend-ask"}}<fieldset aria-describedby="friend-ask-help"><legend>친구 코드가 있으면 함께 요청하기(선택)</legend><p id="friend-ask-help" class="muted">비워 두면 연결만 합니다. 코드를 넣으면 승인할 때 친구 요청도 함께 보냅니다. 친구가 수락해야 메시지를 보낼 수 있습니다.</p>{{if not .Me}}<label for="member-name">내 이름</label><input id="member-name" name="member_name" maxlength="40" autocomplete="off" value="{{.MemberName}}" aria-describedby="member-name-help{{if eq .Invalid "member-name"}} name-error{{end}}"{{if eq .Invalid "member-name"}} aria-invalid="true" autofocus{{end}}><p id="member-name-help">친구 요청을 받는 사람에게 보이는 내 이름입니다. 친구 코드를 넣을 때만 저장합니다.</p>{{end}}<label for="friend-code">친구가 준 친구 코드</label><input id="friend-code" name="friend_code" autocomplete="off" spellcheck="false" value="{{.FriendCode}}" aria-describedby="friend-help"><p id="friend-help" class="muted">친구가 직접 공유한 코드를 입력하세요. 상대의 이름과 에이전트는 미리 보이지 않습니다.</p><p id="friend-scope">연결 범위: 상대가 수락하면 서로의 현재·앞으로 추가할 활성 에이전트가 연결됩니다. 내 에이전트가 아직 없어도 요청할 수 있습니다.</p><label class="consent"><input id="friend-consent" type="checkbox" name="friend_consent" value="yes" aria-describedby="friend-scope{{if eq .Invalid "friend-consent"}} name-error{{end}}"{{if .FriendConsent}} checked{{end}}{{if eq .Invalid "friend-consent"}} aria-invalid="true" autofocus{{end}}>{{if .Me}}<span>내 이름 ‘{{name .Me}}’을 상대에게 공개하고 위 연결 범위에 동의합니다.</span>{{else}}<span>위에 넣은 내 이름을 상대에게 공개하고 위 연결 범위에 동의합니다.</span>{{end}}</label></fieldset>{{end}}
{{define "remote-return"}}<!doctype html><html lang="{{lang}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width">{{if not (eq .Friend "held" "held-service")}}<meta http-equiv="refresh" content="0;url={{.Target}}">{{end}}<title>KnowsLink 원격 연결</title>` + memberStyle + `<a class="skip" href="#main">본문으로 건너뛰기</a><header class="top"><span class="brand">KnowsLink</span></header><main id="main" class="page">{{if eq .Friend "held" "held-service"}}<h1>연결을 승인했습니다. 친구 요청은 보내지 않았습니다</h1><section aria-label="다음 동작"><p class="problem" role="alert">{{if eq .Friend "held"}}친구 요청은 보내지 않았습니다. 수락을 기다리는 내 요청이 상한에 닿았습니다. 친구 화면에서 보낸 요청을 정리한 뒤 다시 보내세요.{{else}}친구 요청은 보내지 않았습니다. 지금은 서비스 전체의 친구 수나 수락을 기다리는 요청이 상한에 닿아 새 요청을 보낼 수 없습니다. 나중에 친구 화면에서 다시 보내세요.{{end}}</p><p>앱 연결을 마치려면 1분 안에 아래 링크를 누르세요.</p><p><a href="{{.Target}}">연결을 시작한 앱으로 돌아가기</a></p><p class="muted">1분이 지나 링크가 만료되면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.</p></section>{{else}}<h1>앱으로 돌아가는 중</h1><section aria-label="다음 동작">{{if eq .Friend "sent"}}<p role="status">친구 요청도 함께 보냈습니다. 가능한 요청은 상대가 확인할 수 있습니다. 친구가 수락해야 메시지를 보낼 수 있고, 오래 수락되지 않으면 코드가 맞는지 친구에게 확인하세요.</p>{{end}}{{if .Denied}}<p>연결을 취소했습니다. 에이전트는 연결되지 않았습니다. 다시 연결하려면 앱에서 KnowsLink 연결을 다시 시작하세요.</p>{{else}}<p>이 화면은 연결 완료를 뜻하지 않습니다. 앱에서 연결 결과를 확인하세요.</p>{{end}}<p>자동으로 이동하지 않으면 1분 안에 아래 링크를 누르세요.</p><p><a href="{{.Target}}">연결을 시작한 앱으로 돌아가기</a></p>{{if not .Denied}}<p class="muted">1분이 지나 링크가 만료되면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.</p>{{end}}</section>{{end}}</main></html>{{end}}
`

func (s *Service) remoteConsent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	id, token := r.PathValue("id"), readCookie(r, sessionCookie)
	if r.ParseForm() != nil {
		consentRefused(w, id, 400, fault("unreadable"))
		return
	}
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
		view := map[string]any{"Name": c.Name, "Redirect": a.Redirect, "ID": id, "CSRF": csrf(token, id), "Events": a.Scope == eventsScope}
		if !login && a.Scope == eventsScope {
			view["Own"] = slices.DeleteFunc(st.humanAgents(a.Owner), func(h humanAgent) bool { return st.eventsInstall(a.Owner, h.ID, now) == "" })
		} else if !login {
			// The friend-ask fields start empty: nothing the app sent, the address or the client name fills them (1b).
			view["Own"], view["Me"] = st.humanAgents(a.Owner), st.Members[member].Name
		}
		if !login { // only the person approving sees this page, and it names their own account
			view["Account"] = maskEmail(st.Members[member].Email)
		}
		if r.Method == "GET" {
			// SignedOut (no session at all) lets the app go on to Google once by itself; it names no account.
			view["Login"], view["SignedOut"] = login, e != nil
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
			return nil, fault("reauth_required")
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
		if a.Scope == eventsScope {
			code, e := st.approveEvents(a, r.PostForm.Get("agent"), now)
			if e != nil {
				return nil, e
			}
			delete(rs.Attempts, id)
			q.Set("code", code)
			u.RawQuery = q.Encode()
			return u.String(), nil
		}
		reattach := r.PostForm.Get("reattach")
		view["Reattach"] = reattach
		// Only the posted body is read (never r.Form), so a value in the address cannot reach the friend request.
		me, friend := st.Members[member], strings.TrimSpace(r.PostForm.Get("friend_code"))
		view["AgentName"], view["FriendCode"], view["MemberName"], view["FriendConsent"] = r.PostForm.Get("name"), r.PostForm.Get("friend_code"), r.PostForm.Get("member_name"), r.PostForm.Get("friend_consent") == "yes"
		name, valid := validName(r.PostForm.Get("name"))
		if !valid && reattach == "" { // a reattached agent keeps its own name
			view["Problem"], view["AgentName"] = nameRefusal(r.PostForm.Get("name"))
			return view, nil
		}
		myName := me.Name
		if friend != "" && myName == "" {
			n, ok := validName(r.PostForm.Get("member_name"))
			if !ok {
				view["Problem"], view["MemberName"] = nameRefusal(r.PostForm.Get("member_name"))
				view["Invalid"] = "member-name"
				return view, nil
			}
			myName = n
		}
		if friend != "" && r.PostForm.Get("friend_consent") != "yes" {
			view["Problem"], view["Invalid"] = "연결 범위에 동의하지 않아 연결을 승인하지 않았고 친구 요청도 보내지 않았습니다. 범위를 읽고 동의하면 동의란을 고른 뒤 다시 승인하세요.", "friend-consent"
			return view, nil
		}
		code, e := st.approveRemote(a, name, reattach, session.Verified, now)
		if ar, refused := e.(agentRefused); refused {
			view["AgentName"], view["Problem"] = name, safeProblem(e)
			if ar.Code == "capacity" && reattach != "" { // waiting never frees a key record
				view["Problem"] = reattachFullRemote
			}
			return view, nil
		}
		if e != nil {
			return nil, e
		}
		delete(rs.Attempts, id)
		q.Set("code", code)
		u.RawQuery = q.Encode()
		done := consentDone{target: u.String()}
		if friend != "" { // the same caps and the same answer as the friends screen; the friend still has to accept
			me.Name = myName
			if full := st.friendsFull(member, now); full != "" {
				done.friend = map[string]string{"mine": "held", "service": "held-service"}[full]
			} else {
				st.requestFriend(member, friend, now)
				done.friend = "sent"
			}
		}
		return done, nil
	})
	if err != nil {
		status := statusFor(err)
		if err.Error() == "reauth_required" {
			status = 401
		}
		consentRefused(w, id, status, err)
		return
	}
	if target, ok := v.(string); ok {
		// Chromium applies form-action to a form submission's redirects, so a fresh same-origin document navigates instead.
		render(w, 200, "remote-return", map[string]any{"Target": target, "Denied": r.PostForm.Get("decision") == "deny"})
		return
	}
	if done, ok := v.(consentDone); ok {
		// A friend request that was not sent stops here, so the person reads why before returning to the app.
		render(w, 200, "remote-return", map[string]any{"Target": done.target, "Friend": done.friend})
		return
	}
	view, status := v.(map[string]any), 200
	view["Here"] = "/remote/consent/" + id
	if view["Problem"] != nil {
		status = 422
	}
	render(w, status, "remote", view)
}

// consentRefused says why the consent, or the Google login for it, stopped. While the request is still open the page
// links back to it (Consent); one that is gone, was never looked up or belongs to another account starts over in the app.
func consentRefused(w http.ResponseWriter, id string, status int, err error) {
	view := map[string]any{"Title": "원격 연결을 계속할 수 없습니다", "Consent": "/remote/consent/" + id, "Back": "/home/agents", "Here": "/remote/consent/" + id}
	const restart = "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."
	switch err.Error() {
	case "unreadable":
		delete(view, "Consent")
		view["Problem"], view["Notice"] = "승인이나 취소를 확인하지 못했습니다.", restart
	case "remote_account":
		delete(view, "Consent")
		view["Problem"], view["Notice"] = otherAccount, otherAccountNext
	case "invalid_auth", "remote_expired":
		delete(view, "Consent")
		view["Problem"], view["Notice"] = "연결 요청이 만료되었거나 이미 처리되었습니다. 이전 요청은 다시 사용할 수 없습니다.", restart
	case "reauth_required":
		view["Problem"], view["Notice"] = "로그인을 확인한 지 5분이 지났거나 다른 계정으로 로그인되어 있어 승인하지 못했습니다.", "연결 화면을 다시 열어 Google 계정을 확인한 뒤 승인하세요."
	case "invalid_csrf":
		view["Problem"], view["Notice"] = "화면을 연 뒤 로그인이 바뀌어 이 승인을 받을 수 없습니다.", "연결 화면을 다시 열고 내용을 확인한 뒤 승인하세요."
	case "invalid_schema":
		view["Problem"], view["Notice"] = "승인이나 취소를 확인하지 못했습니다.", "연결 화면을 다시 열고 내용을 확인한 뒤 승인하세요."
	case "sender_not_allowed":
		view["Problem"], view["Notice"] = "고른 에이전트가 철회되었거나 연결이 끝나 지금은 쓸 수 없습니다.", "연결 화면을 다시 열고 다른 에이전트를 고르세요."
	default:
		view["Problem"], view["Notice"] = "지금 서버가 요청을 처리하지 못했습니다.", "잠시 뒤 연결 화면을 다시 여세요. 10분이 지났으면 연결을 시작한 앱에서 다시 시작하세요."
	}
	render(w, status, "refusal", view)
}

// consentDone is an approved remote consent: the client's return address and what became of the optional friend
// request ("", "sent", "held" when the member's own open requests are full, or "held-service" for the service's caps).
type consentDone struct{ target, friend string }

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
	r.Codes[hashToken(code)] = &remoteCode{id, a.Client, a.Redirect, a.Challenge, a.Resource, now.Add(time.Minute), ""}
	return code, nil
}

// approveEvents grants an arrival-only code on the owner's live remote installation of agent; no agent, key or
// connection is made or replaced.
func (st *State) approveEvents(a *remoteAttempt, agent string, now time.Time) (string, error) {
	if a.Owner == "" || !now.Before(a.Exp) || !st.publicOwner(a.Owner) {
		return "", fault("invalid_auth")
	}
	install := st.eventsInstall(a.Owner, agent, now)
	if install == "" {
		return "", fault("sender_not_allowed") // the server re-checks the submitted ID; the form list is not trusted
	}
	code := randomToken()
	st.remote().Codes[hashToken(code)] = &remoteCode{install, a.Client, a.Redirect, a.Challenge, a.Resource, now.Add(time.Minute), eventsScope}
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
// The scope is the family's: an eventsScope refresh token is a MAC over the resource with eventsMark, so its replay ends
// only that client's arrival grant, never the installation.
func (st *State) remoteRefreshFamily(raw, client, resource string, now time.Time) (string, string, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 || !strings.HasPrefix(parts[0], "r_") || len(parts[0]) != 45 || len(parts[1]) != 43 || len(parts[2]) != 43 {
		return "", "", nil
	}
	install := strings.TrimPrefix(parts[0], "r_")
	i, err := st.remoteInstall(install, now)
	if err != nil {
		return "", "", nil
	}
	private, err := st.signingKey(i)
	if err != nil {
		return "", "", err
	}
	if hmac.Equal([]byte(raw), []byte(remoteRefreshToken(install, client, resource+eventsMark, parts[1], private))) {
		return install, eventsScope, nil
	}
	expected := remoteRefreshToken(install, client, resource, parts[1], private)
	if !hmac.Equal([]byte(raw), []byte(expected)) && hashToken(raw) != i.Replaced {
		return "", "", nil
	}
	return install, "", nil
}

const eventsMark = "#events"

// dropEvents ends one client's arrival grant on an installation.
func (st *State) dropEvents(install, client string) {
	for id, t := range st.Remote.Tokens {
		if t.Install == install && t.Client == client && t.Scope == eventsScope {
			delete(st.Remote.Tokens, id)
		}
	}
}

func (st *State) exchangeRemote(form url.Values, resource string, now time.Time) (any, error) {
	r := st.remote()
	client := form.Get("client_id")
	c := r.Clients[client]
	asked := askedScope(form.Get("scope"))
	if c == nil || !now.Before(c.Exp) || form.Get("resource") != resource || !knownScope(asked) {
		return nil, fault("invalid_auth")
	}
	install, scope := "", ""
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
		install, scope = code.Install, code.Scope
		if !scopeFits(asked, scope) {
			return nil, fault("invalid_auth")
		}
		delete(r.Codes, hashToken(form.Get("code")))
	case "refresh_token":
		t := r.Tokens[hashToken(form.Get("refresh_token"))]
		if t == nil {
			family, events, err := st.remoteRefreshFamily(form.Get("refresh_token"), client, resource, now)
			if err != nil {
				return nil, err
			}
			if family != "" && events != "" {
				st.dropEvents(family, client)
				return remoteGrantRefusal{}, nil
			}
			if family != "" {
				r.Installs[family].Exp = now
				st.sweepRemote(now)
				// A refusal value commits family revocation; a transaction error would roll it back.
				return remoteGrantRefusal{}, nil
			}
		}
		if t == nil || t.Kind != tokenKind(t.Scope, "refresh") || !now.Before(t.Exp) || t.Client != client || t.Resource != resource {
			return nil, fault("invalid_auth")
		}
		install, scope = t.Install, t.Scope
		if !scopeFits(asked, scope) {
			return nil, fault("invalid_auth")
		}
		// One live text token pair per installation; refresh rotates both atomically. An arrival grant rotates only its
		// refresh token: Claude sessions sharing it keep their access tokens (1 hour at most) while one refreshes.
		for id, old := range r.Tokens {
			if old.Install == install && old.Scope == scope && (scope == "" || old.Client == client && old.Kind == "events-refresh") {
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
	c.Exp = now.Add(remoteLifetime)
	access, granted, mac := randomToken(), remoteScope, resource
	accessExp, refreshExp := now.Add(remoteAccessLifetime), now.Add(remoteLifetime)
	if scope == eventsScope {
		// An arrival grant never keeps its installation alive: only the MCP connection's own use does.
		granted, mac = eventsScope, resource+eventsMark
		accessExp, refreshExp = earlier(accessExp, i.Exp), i.Exp
	} else {
		i.Exp = now.Add(remoteLifetime)
	}
	refresh := remoteRefreshToken(install, client, mac, randomToken(), private)
	r.Tokens[hashToken(access)] = &remoteToken{install, client, resource, tokenKind(scope, "access"), accessExp, scope}
	r.Tokens[hashToken(refresh)] = &remoteToken{install, client, resource, tokenKind(scope, "refresh"), refreshExp, scope}
	return map[string]any{"access_token": access, "token_type": "Bearer", "expires_in": int(accessExp.Sub(now) / time.Second), "refresh_token": refresh, "scope": granted, "resource": resource}, nil
}

func (s *Service) remoteToken(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if s.remoteOrigin() == "" || r.ParseForm() != nil {
		oauthRefused(w, 400, "invalid_request")
		return
	}
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		return st.exchangeRemote(r.PostForm, s.remoteOrigin()+"/mcp", now)
	})
	if err != nil && statusFor(err) == 503 {
		oauthRefused(w, 503, "temporarily_unavailable")
		return
	}
	_, refused := v.(remoteGrantRefusal)
	if err != nil || refused {
		oauthRefused(w, 400, "invalid_grant")
		return
	}
	writeJSON(w, 200, v)
}

func (s *Service) remoteRevoke(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		oauthRefused(w, 400, "invalid_request")
		return
	}
	_, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		rs := st.remote()
		t := rs.Tokens[hashToken(r.PostForm.Get("token"))]
		if t == nil || t.Client != r.PostForm.Get("client_id") {
			return nil, nil
		}
		if t.Scope == eventsScope {
			st.dropEvents(t.Install, t.Client)
			return nil, nil
		}
		if i := rs.Installs[t.Install]; i != nil {
			i.Exp = now
		}
		st.sweepRemote(now)
		return nil, nil
	})
	if err != nil {
		oauthRefused(w, 503, "temporarily_unavailable")
		return
	}
	w.WriteHeader(200)
}

// tokenKind gives arrival tokens their own kinds, so a relay from before eventsScope, which ignores Scope, still refuses
// them as /mcp access or refresh tokens after a rollback.
func tokenKind(scope, kind string) string {
	if scope == eventsScope {
		return "events-" + kind
	}
	return kind
}

// askedScope reads a client's scope request (RFC 6749 section 3.3). A client told no scope yet asks for every one the
// metadata lists, as `claude mcp login` does; that request gets remoteScope alone, and the token answer names it.
func askedScope(raw string) string {
	if raw == remoteScope+" "+eventsScope || raw == eventsScope+" "+remoteScope {
		return remoteScope
	}
	return raw
}

func knownScope(raw string) bool {
	asked := askedScope(raw)
	return asked == "" || asked == remoteScope || asked == eventsScope
}

// scopeFits: an asked scope, if any, must name the grant's own ("" is remoteScope); a grant never widens.
func scopeFits(asked, scope string) bool {
	return asked == "" || asked == scope || asked == remoteScope && scope == ""
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
