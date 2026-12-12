// Authenticated, bounded arrival-only SSE uses transactional Postgres notifications, never idle queue polling.
package relay

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	eventLifetime = 55 * time.Second
	// Remote events/stream admissions take at most half of the 16, so remote installs cannot starve local auto-receive.
	streamLimit       = 16
	remoteStreamLimit = 8
)

type eventStream struct {
	Agent  string
	Exp    time.Time
	Remote bool `json:",omitempty"`
}

func (st *State) eventPending(agent string, now time.Time) string {
	ids := []string{}
	for id, m := range st.Messages {
		if m.Receipt.To == agent && m.Receipt.Intent == publicTextIntent && m.Receipt.State == "queued" && m.Deliver == "agent" && now.Before(m.Receipt.Exp) && st.current(m) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}

// Rates, sessions, HTTP admission and stream bookkeeping do not trigger notifications.
func (st *State) eventVersion(now time.Time) [32]byte {
	credentials, pending := map[string]string{}, map[string][]string{}
	for token, p := range st.liveCredentials() {
		if (p.kind == "agent" || p.kind == "remote") && st.publicOwner(st.Agents[p.id].Owner) {
			credentials[token] = p.id
		}
	}
	for id, m := range st.Messages {
		if m.Receipt.Intent == publicTextIntent && m.Receipt.State == "queued" && now.Before(m.Receipt.Exp) && st.current(m) {
			pending[m.Receipt.To] = append(pending[m.Receipt.To], id)
		}
	}
	for _, ids := range pending {
		sort.Strings(ids)
	}
	raw, _ := json.Marshal(struct {
		Credentials map[string]string
		Pending     map[string][]string
	}{credentials, pending})
	return sha256.Sum256(raw)
}

// streamPrincipal is the agent of a local agent credential or of a remote arrival grant (eventsScope); remote says which.
func (st *State) streamPrincipal(token, resource string, now time.Time) (string, bool, error) {
	if a, err := st.principal(token, "agent"); err == nil {
		return a, false, nil
	}
	a, err := st.eventsPrincipal(token, resource, now)
	return a, err == nil, err
}

// enterStream admits one stream of agent for life; expiry recovers an admission whose cleanup never ran.
func (st *State) enterStream(id, agent string, now time.Time, life time.Duration, remote bool) error {
	count, remotes := 0, 0
	for _, stream := range st.Streams {
		if stream.Agent == agent {
			count++
		}
		if stream.Remote {
			remotes++
		}
	}
	if len(st.Streams) >= streamLimit || count >= 2 || (remote && remotes >= remoteStreamLimit) {
		return fault("capacity")
	}
	if st.Streams == nil {
		st.Streams = map[string]eventStream{}
	}
	st.Streams[id] = eventStream{agent, now.Add(life + 10*time.Second), remote}
	return nil
}

// listen opens a dedicated LISTEN connection; dedicated connections cannot consume the pool needed for pull/ACK.
func (s *Service) listen(ctx context.Context) (*pgx.Conn, func(), error) {
	setup, done := context.WithTimeout(ctx, 3*time.Second)
	defer done()
	conn, err := pgx.ConnectConfig(setup, s.Pool.Config().ConnConfig.Copy())
	if err != nil {
		return nil, func() {}, err
	}
	_, err = conn.Exec(setup, "LISTEN knowslink_text")
	return conn, func() {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = conn.Close(c)
	}, err
}

// arrivalQueueHeader opts a client into a queue digest on arrival frames, so it can tell the queue each new stream
// repeats from a new arrival. Without it frames stay data: {}, which released adapters require exactly.
const arrivalQueueHeader = "X-Knowslink-Arrival"

// arrivalFrame names the queued set by a short digest of its sorted IDs: equal on a repeat, different once it changes.
func arrivalFrame(pending string, queue bool) string {
	if !queue {
		return "event: arrival\ndata: {}\n\n"
	}
	sum := sha256.Sum256([]byte(pending))
	return fmt.Sprintf("event: arrival\ndata: {\"queue\":\"%x\"}\n\n", sum[:8])
}

// arrivalMarksHeader opts a queue client into a queued: line as well. A separate header, because a relay before it
// compares arrivalQueueHeader to "queue" exactly, and frames for clients without it stay byte for byte as they were.
const arrivalMarksHeader = "X-Knowslink-Arrival-Marks"

// arrivalMarks bounds the queued: line so a frame stays inside the plugin's 4096-byte stream buffer.
const arrivalMarks = 256

// markedArrivalFrame adds each queued ID's own short hash, sorted, so a client can tell a shrinking set from a new
// arrival, which one digest cannot. It is a separate SSE field, which spec clients ignore, so the data line stays
// exactly what released plugins parse. Past arrivalMarks the line is left out and the client keeps the digest rule.
func markedArrivalFrame(pending string) string {
	frame := arrivalFrame(pending, true)
	ids := strings.Split(pending, ",")
	if len(ids) > arrivalMarks {
		return frame
	}
	marks := make([]string, len(ids))
	for i, id := range ids {
		sum := sha256.Sum256([]byte(id))
		marks[i] = fmt.Sprintf("%x", sum[:4])
	}
	sort.Strings(marks)
	return strings.TrimSuffix(frame, "\n") + "queued: " + strings.Join(marks, ",") + "\n\n"
}

func (s *Service) textEvents(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" || r.Header.Get("Authorization") == "" {
		respond(w, nil, fault("invalid_auth"))
		return
	}
	queue := r.Header.Get(arrivalQueueHeader) == "queue"
	frame := func(pending string) string { return arrivalFrame(pending, queue) }
	if queue && r.Header.Get(arrivalMarksHeader) == "1" {
		frame = markedArrivalFrame
	}
	id, agent, resource := randomToken(), "", s.remoteOrigin()+"/mcp"
	// Spend the existing rate/HTTP budget only during admission, then release it before streaming.
	s.boundedHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			a, remote, err := st.streamPrincipal(bearer(r), resource, now)
			if err != nil {
				return nil, err
			}
			if !st.publicOwner(st.Agents[a].Owner) {
				return nil, fault("sender_not_allowed")
			}
			if err = st.enterStream(id, a, now, eventLifetime, remote); err != nil {
				return nil, err
			}
			return a, nil
		})
		if err != nil {
			respond(w, nil, err)
			return
		}
		agent = value.(string)
	})).ServeHTTP(w, r)
	if agent == "" {
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
		defer cancel()
		// Expiry recovers an admission when disconnect cleanup cannot reach the DB.
		_, _ = s.transaction(ctx, func(st *State, _ time.Time) (any, error) { delete(st.Streams, id); return nil, nil })
	}()
	ctx, cancel := context.WithTimeout(r.Context(), eventLifetime)
	defer cancel()
	if s.Stopping != nil {
		defer context.AfterFunc(s.Stopping, cancel)()
	}
	// Shared admissions cap dedicated LISTEN connections at 16.
	conn, release, err := s.listen(ctx)
	defer release()
	if err != nil {
		respond(w, nil, fault("unavailable"))
		return
	}
	write := sseWriter(w)
	if write == nil {
		return
	}
	last := ""
	first := true
	for {
		// LISTEN precedes this read, closing the connect/send race. No reads run on heartbeat timeout.
		readCtx, readDone := context.WithTimeout(ctx, 3*time.Second)
		st, now, err := s.readEvents(readCtx, conn)
		readDone()
		if err != nil || st.HumanModel > 1 || st.HumanModel < 0 {
			return
		}
		current, _, authErr := st.streamPrincipal(bearer(r), resource, now)
		if authErr != nil || current != agent || !st.publicOwner(st.Agents[agent].Owner) {
			return
		}
		pending := st.eventPending(agent, now)
		if first {
			if write("event: ready\ndata: {}\n\n") != nil {
				return
			}
			first = false
		}
		if pending != "" && pending != last {
			if write(frame(pending)) != nil {
				return
			}
		}
		last = pending
		for {
			waitCtx, waitDone := context.WithTimeout(ctx, 15*time.Second)
			_, err = conn.WaitForNotification(waitCtx)
			waitDone()
			if ctx.Err() != nil {
				return
			}
			if errors.Is(err, context.DeadlineExceeded) {
				if write(": heartbeat\n\n") != nil {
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

// readEvents reads the committed row and its Redis message copy without a lock. A copy a later commit already
// replaced reads as missing, so the row is read again; a copy still missing after that is an empty store.
func (s *Service) readEvents(ctx context.Context, conn *pgx.Conn) (*State, time.Time, error) {
	for attempt := 0; ; attempt++ {
		st, now, raw := newState(), time.Time{}, []byte(nil)
		if err := conn.QueryRow(ctx, "SELECT state, clock_timestamp() FROM relay_state WHERE singleton = true").Scan(&raw, &now); err != nil {
			return nil, now, err
		}
		if err := json.Unmarshal(raw, st); err != nil {
			return nil, now, err
		}
		stored, err := readEphemeral(ctx, s.Redis, st.Ephemeral)
		if err != nil {
			return nil, now, err
		}
		if st.Ephemeral != "" && len(stored) == 0 && attempt < 2 {
			continue
		}
		return st, now, st.attachEphemeral(stored)
	}
}

// sseWriter clears the admission deadlines and starts an event stream; each write flushes under its own 3s deadline.
// nil means the connection cannot stream.
func sseWriter(w http.ResponseWriter) func(string) error {
	controller := http.NewResponseController(w)
	// The admission body's read deadline must not cancel a live stream's background socket read.
	if controller.SetReadDeadline(time.Time{}) != nil || controller.SetWriteDeadline(time.Time{}) != nil {
		return nil
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	return func(frame string) error {
		if err := controller.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
			return err
		}
		if _, err := io.WriteString(w, frame); err != nil {
			return err
		}
		err := controller.Flush()
		// Only writes have a 3s deadline; idle lifetime is bounded by ctx, not the next heartbeat.
		if err == nil {
			err = controller.SetWriteDeadline(time.Time{})
		}
		return err
	}
}
