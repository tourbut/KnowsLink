// The Postgres row lock serializes authorization, inbox, idempotency, and claims across relay processes; message
// records themselves live only in Redis (ephemeral.go).
package relay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/tourbut/KnowsLink/internal/database"
)

type Owner struct {
	Credential string
	Active     bool
}
type Key struct {
	Public     []byte
	Revoked    bool
	Changed    time.Time
	Credential string
}
type Agent struct {
	Name       string
	Client     string
	Owner      string
	Credential string
	Keys       map[string]*Key
	Revoked    bool
	Changed    time.Time
	Created    time.Time `json:",omitzero"` // counted by the 24h new-agent rate (L-04); zero for agents made before it
	Used       time.Time `json:",omitzero"` // last authenticated request, to the minute; shown only to the owner
}
type Pair struct {
	A, B, Inviter, Recipient, State string
	Generation                      int64
	Exp                             time.Time
}
type Receipt struct {
	ID       string    `json:"id"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Intent   string    `json:"intent"`
	Digest   string    `json:"digest"`
	Exp      time.Time `json:"exp"`
	Accepted time.Time `json:"accepted_at"`
	State    string    `json:"transport"`
}
type Message struct {
	Scope           string
	Conversation    *ConversationCopy `json:",omitempty"`
	Receipt         Receipt
	Key, Kid        string
	Parent          string
	Deliver         string
	Envelope        json.RawMessage `json:"Envelope,omitempty"`
	Inbox           json.RawMessage `json:"Inbox,omitempty"`
	Generation      int64
	Attempts        int
	LeaseGeneration int64
	LeaseToken      string
	LeaseUntil      time.Time
	Persisted       bool
	Claimed         bool
	ClaimToken      string
	Completion      string
	ReplyID         string
	SessionSeen     time.Time `json:",omitzero"` // the recipient's work session showed the text (SP-12), distinct from relay delivery
}
type Gate struct {
	ID, Owner, Parent, Digest, From, To, Policy, State string
	Generation                                         int64
	Exp                                                time.Time
	Consumed                                           bool
}
type State struct {
	HumanModel      int
	Friends         map[string]*Friend
	Remote          *remoteState           `json:",omitempty"`
	Streams         map[string]eventStream `json:",omitempty"`
	GoogleAttempts  map[string]*googleAttempt
	Owners          map[string]*Owner
	Agents          map[string]*Agent
	Pairs           map[string]*Pair
	Messages        map[string]*Message `json:"-"`          // Redis only (ephemeral.go)
	Idempotency     map[string]string   `json:"-"`          // Redis only (ephemeral.go)
	Files           map[string]*File    `json:"-"`          // Redis only (ephemeral.go)
	Ephemeral       string              `json:",omitempty"` // random Redis key name of this commit's message records
	Gates           map[string]*Gate
	Members         map[string]*Member
	Identities      map[string]string
	Sessions        map[string]*Session
	Challenges      map[string]*Challenge
	Rates           map[string][]time.Time
	HTTP            map[string]admission
	Connections     map[string]*Connection
	Grants          map[string]*Grant `json:",omitempty"`
	TestAgents      map[string]bool   `json:"-"`
	SyntheticSignup bool              `json:"-"`
	Sealer          *Sealer           `json:"-"` // Service.Sealer, inside a transaction
}

func newState() *State {
	return &State{Friends: map[string]*Friend{}, GoogleAttempts: map[string]*googleAttempt{}, Owners: map[string]*Owner{}, Agents: map[string]*Agent{}, Pairs: map[string]*Pair{}, Messages: map[string]*Message{}, Idempotency: map[string]string{}, Gates: map[string]*Gate{},
		Members: map[string]*Member{}, Identities: map[string]string{}, Sessions: map[string]*Session{}, Challenges: map[string]*Challenge{}, Rates: map[string][]time.Time{}, Connections: map[string]*Connection{}, HTTP: map[string]admission{}, Grants: map[string]*Grant{}}
}

type Service struct {
	httpOnce           sync.Once
	httpNew, httpClean chan struct{}
	live               atomic.Pointer[committed]
	reading            chan struct{} // one snapshot refresh read at a time
	readAt             time.Time     // start of the last refresh read, guarded by reading
	cleaning           sync.Map      // fairness units holding the local cleanup channel
	orphans            sync.Map      // shared admission tokens whose finish transaction failed
	transactionOnce    sync.Once
	transactionSlots   chan struct{} // bounds concurrent transactions so one pool connection stays free
	Pool               *pgxpool.Pool
	// Redis holds message records without disk persistence; nil makes every transaction unavailable.
	Redis      *redis.Client
	TestAgents map[string]bool
	// SyntheticSignup keeps the local /v1/owners fixture; public members require verified identity.
	SyntheticSignup bool
	Google          *GoogleLogin
	Mail            Mailer
	ClientIPHeader  string
	// InstallDir holds released auto-setup files (<version>/<file>); empty serves none.
	InstallDir string
	// Sealer encrypts stored webhook secrets and remote installation keys; nil (no KNOWSLINK_SEAL_KEY) refuses new webhook subscriptions.
	Sealer *Sealer
	// DataKeys wraps each owner's data key (KNOWSLINK_DATA_KEYS); nil refuses stored memories and files. Memory and Files limit them.
	DataKeys     *Sealer
	Memory       MemoryLimits
	Files        FileSettings
	transferring sync.Map     // owners with a file upload or download running
	transfers    atomic.Int32 // how many run
	// WebUI is the built web app (index.html, assets/); nil keeps the server-rendered pages (KNOWSLINK_WEB_UI).
	WebUI fs.FS
	// Stopping is cancelled on shutdown; it ends SSE streams so Shutdown can drain and their admissions are released.
	Stopping context.Context
}

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
func pairID(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "/" + b
}
func (s *Service) transaction(ctx context.Context, operation func(*State, time.Time) (any, error)) (any, error) {
	if err := s.enterTransaction(ctx); err != nil {
		return nil, err
	}
	defer func() { <-s.transactionSlots }()
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, fault("unavailable")
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	// ponytail: one global row lock bounds local MVP throughput; normalize entities before public scale.
	row, err := q.LockRelay(ctx)
	if err != nil {
		return nil, fault("unavailable")
	}
	now := row.Now.Time.UTC()
	if !row.Now.Valid || !row.Clock.Valid || now.Before(row.Clock.Time) {
		return nil, fault("abnormal_clock")
	}
	var stored []byte // the Redis copy this row points to, read once
	kept := false     // stored came from this process because Redis no longer had it
	load := func() (*State, error) {
		st := newState()
		if err := json.Unmarshal(row.State, st); err != nil {
			return nil, fault("unavailable")
		}
		if stored == nil {
			if stored, err = readEphemeral(ctx, s.Redis, st.Ephemeral); err != nil {
				return nil, err
			}
			if len(stored) == 0 {
				stored = s.keptEphemeral(st.Ephemeral)
				kept = len(stored) > 0
			}
		}
		if err := st.attachEphemeral(stored); err != nil {
			return nil, err
		}
		st.TestAgents, st.SyntheticSignup, st.Sealer = s.TestAgents, s.SyntheticSignup, s.Sealer
		return st, st.migrateHuman()
	}
	state, err := load()
	if err != nil {
		return nil, err
	}
	beforeEvents := state.eventVersion(now)
	state.sweep(now)
	orphans := s.reclaim(state)
	value, opErr := operation(state, now)
	// Even a rejected request commits only cleanup and its spent request budget, never partial operation state.
	if opErr != nil {
		rates := state.Rates
		if state, err = load(); err != nil {
			return nil, err
		}
		state.sweep(now)
		s.reclaim(state)
		state.Rates = rates
	}
	state.rotateInstalls(now)
	previous := state.Ephemeral
	if kept {
		stored = nil // written to Redis again even when unchanged
	}
	replaced, err := writeEphemeral(ctx, s.Redis, state, stored)
	if err != nil {
		return nil, err
	}
	// A copy written for a commit that surely did not happen would otherwise stay in Redis until its TTL.
	// A Commit error is ambiguous, so that copy is kept and the TTL bounds it.
	abandon := func() (any, error) {
		if state.Ephemeral != previous {
			retire(context.WithoutCancel(ctx), s.Redis, state.Ephemeral)
		}
		return nil, fault("unavailable")
	}
	state.sealInstalls()
	raw, err := json.Marshal(state)
	if err != nil || encodedNUL(raw) {
		return abandon()
	}
	changed, err := q.SaveRelay(ctx, database.SaveRelayParams{State: raw, HumanModel: int32(state.HumanModel), Clock: row.Now, Epoch: row.Epoch})
	if err != nil || changed != 1 {
		return abandon()
	}
	if beforeEvents != state.eventVersion(now) {
		// Empty notifications cross processes and become visible only with this commit.
		if _, err = tx.Exec(ctx, "SELECT pg_notify('knowslink_text', '')"); err != nil {
			return abandon()
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, fault("unavailable")
	}
	// The snapshot moves to this commit before the replaced Redis copy goes, so no reader of it (keptEphemeral after a
	// Redis restart) holds a state whose copy is already deleted. Orphans only name tokens this commit dropped from HTTP.
	s.remember(state, now, row.Epoch+1)
	retire(context.WithoutCancel(ctx), s.Redis, replaced)
	for _, token := range orphans {
		s.orphans.Delete(token)
	}
	return value, opErr
}

// reclaim drops shared admissions this process failed to finish, at its next commit (the 1s sweep at the latest).
func (s *Service) reclaim(st *State) (tokens []string) {
	s.orphans.Range(func(token, _ any) bool {
		delete(st.HTTP, token.(string))
		tokens = append(tokens, token.(string))
		return true
	})
	return tokens
}
func (st *State) current(m *Message) bool {
	if m.Receipt.Intent == "relay.test.message" && (!st.TestAgents[m.Receipt.From] || !st.TestAgents[m.Receipt.To]) {
		return false
	}
	a, b := st.Agents[m.Receipt.From], st.Agents[m.Receipt.To]
	if a == nil || b == nil || a.Revoked || b.Revoked {
		return false
	}
	ownerA, ownerB := st.Owners[a.Owner], st.Owners[b.Owner]
	if ownerA == nil || ownerB == nil || !ownerA.Active || !ownerB.Active {
		return false
	}
	recipientKey := false
	for _, key := range b.Keys {
		if !key.Revoked {
			recipientKey = true
			break
		}
	}
	if !recipientKey {
		return false
	}
	if m.Receipt.Intent == publicTextIntent && (!st.publicOwner(a.Owner) || !st.publicOwner(b.Owner)) {
		return false
	}
	if m.Conversation == nil || m.Conversation.Authorship != "owner" {
		key := a.Keys[m.Kid]
		if key == nil || key.Revoked {
			return false
		}
	} else if !st.publicOwner(a.Owner) {
		return false
	}
	if m.Receipt.Intent == publicTextIntent && m.Parent != "" {
		parent := st.Messages[m.Parent]
		return parent != nil && parent.Parent == "" && parent.Receipt.Intent == publicTextIntent && parent.Generation == m.Generation && st.current(parent)
	}
	if m.Receipt.Intent == "relay.result" {
		parent := st.Messages[m.Parent]
		return parent != nil && parent.Receipt.Intent != "relay.result" && parent.Receipt.Intent != "relay.approval.request" && st.current(parent)
	}
	if m.Receipt.Intent == "relay.approval.request" {
		g := st.Gates[m.Receipt.ID]
		if g == nil {
			return false
		}
		parent := st.Messages[g.Parent]
		return parent != nil && st.current(parent)
	}
	scope, generation, ok := st.authority(m.Receipt.From, m.Receipt.To)
	return ok && scope == m.Scope && generation == m.Generation
}

const peerEnvelopeTTL = 300 * time.Second

// envelopeTTL is a /v1/send ceiling (D076): the human approval wait and other pairs' task requests stay at 300 s, and
// only one owner's self agents get 1 hour. Texts wait up to messageRetention between every pair since 2026-12-28.
func (st *State) envelopeTTL(e *Envelope) time.Duration {
	if e.Intent != "relay.approval.request" && st.selfAgents(e.From, e.To) {
		return messageRetention
	}
	return peerEnvelopeTTL
}

func (st *State) sweep(now time.Time) {
	st.sweepFriends(now)
	st.sweepRemote(now)
	for id, stream := range st.Streams {
		if !now.Before(stream.Exp) {
			delete(st.Streams, id)
		}
	}
	for token, a := range st.HTTP {
		if !now.Before(a.Exp) {
			delete(st.HTTP, token)
		}
	}
	st.sweepIdentity(now)
	st.sweepConnections(now)
	st.sweepGrants(now)
	st.sweepFiles(now)
	for id, m := range st.Messages {
		if now.Sub(m.Receipt.Accepted) >= messageRetention {
			delete(st.Idempotency, m.Receipt.From+"/"+m.Key)
			delete(st.Messages, id)
			delete(st.Gates, id)
			continue
		}
		// Expiry clears transport and claims before any authorization scan; expired history needs none.
		if expired := !now.Before(m.Receipt.Exp); expired || !st.current(m) {
			failure := "failed:revoked"
			if expired {
				failure = "failed:expired"
				if m.Completion == "" && m.Claimed {
					m.Completion = failure
				}
			}
			if m.Receipt.State != "delivered" {
				m.Receipt.State = failure
			}
			m.Envelope, m.Inbox, m.LeaseToken, m.ClaimToken = nil, nil, "", ""
		}
		if m.Receipt.State == "leased" && !now.Before(m.LeaseUntil) {
			m.LeaseToken = ""
			m.Persisted = false
			if m.Attempts >= 3 {
				m.Receipt.State = "failed:max_attempts"
				m.Envelope = nil
				m.Inbox = nil
			} else {
				m.Receipt.State = "queued"
			}
		}
	}
	for id, g := range st.Gates {
		parent := st.Messages[g.Parent]
		h := st.Messages[g.ID]
		if h == nil { // its approval request left Redis (retention or a Redis restart); the gate has nothing left to decide
			delete(st.Gates, id)
			continue
		}
		if !now.Before(g.Exp) {
			g.State = "expired"
			continue
		}
		if parent != nil && h != nil && (!st.current(parent) || !st.current(h)) {
			g.State = "revoked"
			continue
		}
		if parent == nil || h == nil || len(parent.Envelope) == 0 {
			if g.State == "pending" || (g.State == "approved" && !g.Consumed) {
				g.State = "unavailable"
			}
		}
	}
}
func (st *State) principal(token, kind string) (string, error) {
	hash := hashToken(token)
	if token == "" {
		return "", fault("invalid_auth")
	}
	if kind == "owner" {
		for id, o := range st.Owners {
			if o.Active && o.Credential == hash {
				return id, nil
			}
		}
	} else {
		for id, a := range st.Agents {
			o := st.Owners[a.Owner]
			if o == nil || !o.Active || a.Revoked {
				continue
			}
			for _, k := range a.Keys {
				if !k.Revoked && (k.Credential == hash || a.Credential == hash) {
					return id, nil
				}
			}
		}
	}
	return "", fault("invalid_auth")
}
func require(condition bool, code string) error {
	if !condition {
		return fault(code)
	}
	return nil
}
func policy(intent string) string {
	if intent == "schedule.query" {
		return "schedule.query: disclosure policy absent; deny even after gate approve"
	}
	return "schedule.commit: human gate required; non-executable stub even after approve"
}
func (st *State) parentRouting(agent, id string) (*Message, error) {
	m := st.Messages[id]
	// The one parent boundary for authorize, gate-consume, H, and R: claims stored before Deliver existed fail closed (C1).
	if m == nil || m.Receipt.To != agent || m.Deliver != "agent" || m.Receipt.Intent == "relay.result" || m.Receipt.Intent == "relay.approval.request" || m.Receipt.Intent == "relay.test.message" || m.Receipt.Intent == publicTextIntent || m.Receipt.State != "delivered" || !m.Claimed || !st.current(m) {
		return nil, fault("sender_not_allowed")
	}
	return m, nil
}
func (st *State) parentFor(agent, id string, now time.Time) (*Message, error) {
	m, err := st.parentRouting(agent, id)
	if err != nil {
		return nil, err
	}
	if !now.Before(m.Receipt.Exp) {
		return nil, fault("expired")
	}
	return m, nil
}
func (st *State) leaseMessage(agent string, now time.Time) (any, error) {
	return st.leaseMatching(agent, now, false, false)
}
func (st *State) leaseMatching(agent string, now time.Time, testOnly, publicOnly bool) (any, error) {
	var selected *Message
	for _, m := range st.Messages {
		if (m.Receipt.Intent == publicTextIntent) != publicOnly {
			continue
		}
		if testOnly && m.Receipt.Intent != "relay.test.message" {
			continue
		}
		if m.Receipt.To == agent && m.Receipt.State == "queued" && m.Deliver == "agent" && st.current(m) && now.Before(m.Receipt.Exp) {
			if selected == nil || m.Receipt.Accepted.Before(selected.Receipt.Accepted) {
				selected = m
			}
		}
	}
	if selected == nil {
		return nil, nil
	}
	m := selected
	m.Attempts++
	m.LeaseGeneration++
	m.LeaseToken = randomToken()
	m.LeaseUntil = now.Add(30 * time.Second)
	if m.Receipt.Exp.Before(m.LeaseUntil) {
		m.LeaseUntil = m.Receipt.Exp
	}
	m.Receipt.State = "leased"
	return map[string]any{"envelope": m.Envelope, "lease_token": m.LeaseToken, "lease_until": m.LeaseUntil, "generation": m.LeaseGeneration, "attempts": m.Attempts}, nil
}
func (st *State) leased(agent, id, token string, now time.Time) (*Message, error) {
	m := st.Messages[id]
	if m == nil || m.Receipt.To != agent || m.Deliver != "agent" || m.Receipt.State != "leased" || token == "" || m.LeaseToken != token || !now.Before(m.LeaseUntil) || !now.Before(m.Receipt.Exp) || !st.current(m) {
		return nil, fault("invalid_lease")
	}
	return m, nil
}
func (st *State) ingest(agent string, e *Envelope, claim string, now time.Time) (any, error) {
	if e.Intent == "relay.test.message" && (!st.TestAgents[e.From] || !st.TestAgents[e.To]) {
		return nil, fault("sender_not_allowed")
	}
	a := st.Agents[e.From]
	if agent != e.From || a == nil {
		return nil, fault("sender_not_allowed")
	}
	key := a.Keys[e.Sig.Kid]
	if key == nil || key.Revoked {
		return nil, fault("invalid_auth")
	}
	if !e.Verify(key.Public) {
		return nil, fault("invalid_signature")
	}
	b := st.Agents[e.To]
	if b == nil || st.Owners[b.Owner] == nil || !st.Owners[b.Owner].Active {
		return nil, fault("sender_not_allowed")
	}
	var generation int64
	var parent *Message
	if e.Intent == "relay.approval.request" {
		var err error
		parent, err = st.parentRouting(agent, e.ReplyTo)
		if err != nil {
			return nil, err
		}
		if e.From != e.To || e.To != parent.Receipt.To || e.Body["request_digest"] != parent.Receipt.Digest {
			return nil, fault("sender_not_allowed")
		}
		generation = parent.Generation
	} else {
		// No owner inbox serves direct human delivery, so an agent credential must never process it (C1).
		if e.Deliver != "agent" {
			return nil, fault("sender_not_allowed")
		}
		_, g, ok := st.authority(e.From, e.To)
		if !ok || e.From == e.To {
			return nil, fault("human_invite_required")
		}
		generation = g
		if e.Intent == "relay.result" {
			var err error
			parent, err = st.parentRouting(agent, e.ReplyTo)
			if err != nil {
				return nil, err
			}
			if e.From != parent.Receipt.To || e.To != parent.Receipt.From || generation != parent.Generation {
				return nil, fault("sender_not_allowed")
			}
			if e.Body["status"] == "done" {
				return nil, fault("disclosure_denied")
			}
		}
	}
	digest := e.Digest()
	scope := e.From + "/" + e.Key
	if id, ok := st.Idempotency[scope]; ok {
		m := st.Messages[id]
		if m.Receipt.Digest != digest {
			return nil, fault("idempotency_conflict")
		}
		if m.Generation != generation || !st.current(m) {
			return nil, fault("sender_not_allowed")
		}
		return m.Receipt, nil
	}
	if parent != nil && (claim == "" || parent.ClaimToken != claim) {
		return nil, fault("sender_not_allowed")
	}
	exp, _ := instant(e.Exp)
	if !exp.After(now) {
		return nil, fault("expired")
	}
	if exp.After(now.Add(st.envelopeTTL(e))) {
		return nil, fault("ttl_too_long")
	}
	if st.Messages[e.ID] != nil {
		return nil, fault("id_collision")
	}
	if parent != nil && exp.After(parent.Receipt.Exp) {
		return nil, fault("expired")
	}
	raw, err := Canonical(e.Raw)
	if err != nil {
		return nil, fault("invalid_schema")
	}
	m := &Message{Receipt: Receipt{e.ID, e.From, e.To, e.Intent, digest, exp, now, "queued"}, Key: e.Key, Kid: e.Sig.Kid, Envelope: raw, Generation: generation, Parent: e.ReplyTo, Deliver: e.Deliver}
	if !st.messageCapacity(e.Intent == "relay.approval.request", e.From, messageBytes(m)) {
		return nil, fault("capacity")
	}
	if e.Intent == "relay.approval.request" {
		if len(parent.Envelope) == 0 {
			return nil, fault("unavailable")
		}
		for _, g := range st.Gates {
			if g.Parent == e.ReplyTo {
				return nil, fault("duplicate_gate")
			}
		}
		st.Gates[e.ID] = &Gate{ID: e.ID, Owner: b.Owner, Parent: e.ReplyTo, Digest: parent.Receipt.Digest, From: parent.Receipt.From, To: parent.Receipt.To, Policy: policy(parent.Receipt.Intent), State: "pending", Generation: generation, Exp: exp}
	}
	m.Scope, _, _ = st.authority(e.From, e.To)
	if parent != nil {
		m.Scope = parent.Scope
	}
	if !st.current(m) {
		return nil, fault("sender_not_allowed")
	}
	st.Messages[e.ID] = m
	st.Idempotency[scope] = e.ID
	if e.Intent == "relay.result" {
		parent.Completion = fmt.Sprint(e.Body["status"])
		parent.Envelope = nil
		parent.Inbox = nil
		parent.ClaimToken = ""
	}
	return m.Receipt, nil
}
