// What an owner keeps on the server (memories; files are in files.go) lives in its own tables, never in the relay_state row, so it
// holds no relay row lock. Each owner's data is sealed with a random key of its own, and Service.DataKeys only wraps
// those keys: replacing the master key rewraps one short row per owner, and deleting that row erases the owner's data.
package relay

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/tourbut/KnowsLink/internal/database"
)

var (
	errStorageOff     = fault("storage_unavailable") // no KNOWSLINK_DATA_KEYS
	errMemoryTooLarge = fault("memory_too_large")
	errMemoryQuota    = fault("memory_quota")
	errMemoryNotFound = fault("memory_not_found")
)

// storageRefusals are the errors storageTx hands to the caller; any other failure is the store's and reads unavailable.
var storageRefusals = []error{errSealedUnreadable, errMemoryTooLarge, errMemoryQuota, errMemoryNotFound}

// storageTx runs op in one transaction, counted with the relay's own against the connection pool.
func (s *Service) storageTx(ctx context.Context, op func(*database.Queries) error) error {
	// finishWait stays free for boundedHTTP to release its admission inside the request's deadline.
	if deadline, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline.Add(-finishWait))
		defer cancel()
	}
	if err := s.enterTransaction(ctx); err != nil {
		return err
	}
	defer func() { <-s.transactionSlots }()
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error { return op(database.New(tx)) })
	if err != nil && !slices.ContainsFunc(storageRefusals, func(r error) bool { return errors.Is(err, r) }) {
		return fault("unavailable")
	}
	return err
}

func ownerKeyAAD(owner string) string { return "owner-key\x00" + owner }

// recordAAD ties a sealed value to its record, so a value copied to another kind, owner, agent or ID does not open.
func recordAAD(kind, owner, agent, id string) string {
	return strings.Join([]string{kind, owner, agent, id}, "\x00")
}

// lockOwnerKey returns owner's data key for a write, creating it on first use. The row lock it takes makes one owner's
// quota checks run one at a time.
func (s *Service) lockOwnerKey(ctx context.Context, q *database.Queries, owner string) (*Sealer, error) {
	sealed, err := q.LockOwnerKey(ctx, owner)
	if errors.Is(err, pgx.ErrNoRows) {
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			panic(err)
		}
		wrapped := s.DataKeys.Seal(base64.StdEncoding.EncodeToString(raw), ownerKeyAAD(owner))
		if err = q.CreateOwnerKey(ctx, database.CreateOwnerKeyParams{Owner: owner, Sealed: wrapped}); err != nil {
			return nil, err
		}
		sealed, err = q.LockOwnerKey(ctx, owner) // another process may have created it first
	}
	if err != nil {
		return nil, err
	}
	return s.openOwnerKey(sealed, owner)
}

// readOwnerKey returns owner's data key for a read, or nil for an owner that has stored nothing.
func (s *Service) readOwnerKey(ctx context.Context, q *database.Queries, owner string) (*Sealer, error) {
	sealed, err := q.ReadOwnerKey(ctx, owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.openOwnerKey(sealed, owner)
}

// shortcut: an owner's data key is always number 1; a second one needs a number column when a data key must be replaced.
func (s *Service) openOwnerKey(sealed, owner string) (*Sealer, error) {
	key, err := s.DataKeys.Open(sealed, ownerKeyAAD(owner))
	if err != nil {
		return nil, err
	}
	return NewSealer("1:" + key)
}

// Usage is what one agent of an owner stores of one kind ("memory" or "file"); Agent "" is what the owner's agents share. A revoked
// agent's data still counts.
type Usage struct {
	Kind  string `json:"kind"`
	Agent string `json:"agent"`
	Items int64  `json:"items"`
	Bytes int64  `json:"bytes"`
}

// storageUsage counts owner's stored plaintext bytes and items per kind and agent.
func (s *Service) storageUsage(ctx context.Context, owner string) ([]Usage, error) {
	out := []Usage{}
	err := s.storageTx(ctx, func(q *database.Queries) error {
		rows, err := q.StorageUsage(ctx, owner)
		for _, r := range rows {
			out = append(out, Usage(r))
		}
		return err
	})
	if err != nil {
		return out, err
	}
	// A file counts for the agent that sent it until it is acknowledged or expires (files.go). The last commit, at most
	// a cleanup tick old, is exact enough for a count.
	files := map[string]*Usage{}
	if c := s.live.Load(); c != nil {
		for _, f := range c.st.Files {
			if f.Owner != owner || !f.Ready {
				continue
			}
			if files[f.From] == nil {
				files[f.From] = &Usage{Kind: "file", Agent: f.From}
			}
			files[f.From].Items++
			files[f.From].Bytes += f.Size
		}
	}
	for _, agent := range slices.Sorted(maps.Keys(files)) {
		out = append(out, *files[agent])
	}
	return out, nil
}

// Reseal moves every stored value that an older key sealed to the current key, at startup: webhook secrets and
// installation keys in the relay state under Sealer, owner data keys under DataKeys. An old key may leave the list once unreadable is 0 and no error.
func (s *Service) Reseal(ctx context.Context) (moved, unreadable int, err error) {
	reseal := func(k *Sealer, value *string, aad string) {
		out, changed, err := k.Reseal(*value, aad)
		if err != nil {
			unreadable++
		} else if changed {
			*value = out
			moved++
		}
	}
	if s.Sealer != nil && s.Sealer.Numbered() {
		if _, err = s.transaction(ctx, func(st *State, _ time.Time) (any, error) {
			if st.Remote == nil {
				return nil, nil
			}
			unreadable += st.sealInstalls() // not in moved: every commit moves them, whichever comes first
			for id, sub := range st.Remote.Subscriptions {
				for _, secret := range []*string{&sub.Secret, &sub.OldSecret} {
					if strings.HasPrefix(*secret, "sealed:") { // else none, or a whsec_ from before sealing
						reseal(s.Sealer, secret, id)
					}
				}
			}
			for _, claude := range []bool{false, true} {
				for agent, w := range st.wakes(claude) {
					if w.Key != "" { // else removed, kept only for its rate counters
						reseal(s.Sealer, &w.Key, routineAAD(claude, agent))
					}
				}
			}
			return nil, nil
		}); err != nil {
			return moved, unreadable, err
		}
	}
	if s.DataKeys == nil {
		return moved, unreadable, nil
	}
	rows, err := database.New(s.Pool).ListOwnerKeys(ctx)
	if err != nil {
		return moved, unreadable, err
	}
	for _, row := range rows {
		sealed, before := row.Sealed, moved
		if reseal(s.DataKeys, &sealed, ownerKeyAAD(row.Owner)); moved == before {
			continue
		}
		if _, err = database.New(s.Pool).ReplaceOwnerKey(ctx, database.ReplaceOwnerKeyParams{Sealed: sealed, Owner: row.Owner, Old: row.Sealed}); err != nil {
			return moved, unreadable, err
		}
	}
	return moved, unreadable, nil
}
