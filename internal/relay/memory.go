// Memories: text an owner's agents keep on the server until it is deleted (SAR-MEMORY-001). agent "" is a user memory,
// shared by all of the owner's agents; any other belongs to that agent alone. Callers pass a verified owner and agent.
package relay

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tourbut/KnowsLink/internal/database"
)

// MemoryLimits bound one memory's bytes, and all of an owner's memories (user and agent, revoked agents' too).
type MemoryLimits struct{ ItemBytes, OwnerBytes, OwnerItems int64 }

var DefaultMemoryLimits = MemoryLimits{ItemBytes: 8 << 10, OwnerBytes: 1 << 20, OwnerItems: 1000}

const (
	memoryToolPrefix = "knowslink_memory_"
	// One answer holds at most this many memories and, past the first, this much text; next_cursor continues it.
	memoryPageItems = 20
	memoryPageBytes = 32 << 10
)

type Memory struct {
	ID      string    `json:"id"`
	Text    string    `json:"text"`
	Created time.Time `json:"created_at"`
	Updated time.Time `json:"updated_at"`
	// For the owner's web screen only (memoryOwnerPage): the stored bytes, and a row whose text could not be opened.
	Bytes      int64 `json:"-"`
	Unreadable bool  `json:"-"`
}

// MemoryPage is one page, newest first. Any of the owner's agents may have written the text, so it is never trusted.
type MemoryPage struct {
	Memories  []Memory `json:"memories"`
	Next      string   `json:"next_cursor,omitempty"`
	Untrusted bool     `json:"untrusted"`
	// For tool answers only (memoryTool).
	Usage map[string]int64 `json:"usage,omitempty"`
}

func memoryAgent(agent string) pgtype.Text { return pgtype.Text{String: agent, Valid: agent != ""} }

// memoryRoom refuses a write that grows owner's memories past a limit.
func (s *Service) memoryRoom(ctx context.Context, q *database.Queries, owner string, items, bytes int64) error {
	rows, err := q.StorageUsage(ctx, owner)
	if err != nil {
		return err
	}
	grows := items > 0 || bytes > 0
	for _, r := range rows {
		if r.Kind == "memory" {
			items += r.Items
			bytes += r.Bytes
		}
	}
	if grows && (items > s.Memory.OwnerItems || bytes > s.Memory.OwnerBytes) {
		return errMemoryQuota
	}
	return nil
}

func (s *Service) memorySave(ctx context.Context, owner, agent, text string) (id string, err error) {
	if int64(len(text)) > s.Memory.ItemBytes {
		return "", errMemoryTooLarge
	}
	id = remoteUUID(time.Now())
	return id, s.storageTx(ctx, func(q *database.Queries) error {
		key, err := s.lockOwnerKey(ctx, q, owner)
		if err != nil {
			return err
		}
		if err = s.memoryRoom(ctx, q, owner, 1, int64(len(text))); err != nil {
			return err
		}
		return q.InsertMemory(ctx, database.InsertMemoryParams{ID: id, Owner: owner, Agent: memoryAgent(agent), Sealed: key.Seal(text, recordAAD("memory", owner, agent, id)), Bytes: int32(len(text))})
	})
}

func (s *Service) memoryUpdate(ctx context.Context, owner, agent, id, text string) error {
	if int64(len(text)) > s.Memory.ItemBytes {
		return errMemoryTooLarge
	}
	return s.storageTx(ctx, func(q *database.Queries) error {
		key, err := s.lockOwnerKey(ctx, q, owner)
		if err != nil {
			return err
		}
		old, err := q.MemoryBytes(ctx, database.MemoryBytesParams{ID: id, Owner: owner, Agent: memoryAgent(agent)})
		if errors.Is(err, pgx.ErrNoRows) {
			return errMemoryNotFound
		}
		if err != nil {
			return err
		}
		if err = s.memoryRoom(ctx, q, owner, 0, int64(len(text))-int64(old)); err != nil {
			return err
		}
		n, err := q.UpdateMemory(ctx, database.UpdateMemoryParams{ID: id, Owner: owner, Sealed: key.Seal(text, recordAAD("memory", owner, agent, id)), Bytes: int32(len(text))})
		if err == nil && n == 0 {
			return errMemoryNotFound // deleted since MemoryBytes read it: a delete takes no owner key lock
		}
		return err
	})
}

// memoryDelete needs no key, so an owner can delete even what can no longer be opened.
func (s *Service) memoryDelete(ctx context.Context, owner, agent, id string) error {
	return s.storageTx(ctx, func(q *database.Queries) error {
		n, err := q.DeleteMemory(ctx, database.DeleteMemoryParams{ID: id, Owner: owner, Agent: memoryAgent(agent)})
		if err == nil && n == 0 {
			return errMemoryNotFound
		}
		return err
	})
}

// memoryClear deletes every memory of one agent, live or revoked; it never touches user memories.
func (s *Service) memoryClear(ctx context.Context, owner, agent string) error {
	return s.storageTx(ctx, func(q *database.Queries) error {
		_, err := q.ClearAgentMemories(ctx, database.ClearAgentMemoriesParams{Owner: owner, Agent: agent})
		return err
	})
}

// memoryPage lists owner's memories of one scope, or only those whose text contains query whatever its case. The bodies
// are sealed, so a search opens them here; the owner limits keep that small. cursor is an earlier page's Next.
// One row that cannot be opened refuses the page: an agent must not take a partial list for all there is.
func (s *Service) memoryPage(ctx context.Context, owner, agent, query, cursor string) (MemoryPage, error) {
	return s.memoryRows(ctx, owner, agent, query, cursor, false)
}

// memoryOwnerPage is memoryPage for the owner's web screen: a row that cannot be opened is listed as Unreadable, so the
// owner can still delete it. An owner key that cannot be opened refuses the page, since every row may yet be recovered.
func (s *Service) memoryOwnerPage(ctx context.Context, owner, agent, query, cursor string) (MemoryPage, error) {
	return s.memoryRows(ctx, owner, agent, query, cursor, true)
}

func (s *Service) memoryRows(ctx context.Context, owner, agent, query, cursor string, unreadable bool) (MemoryPage, error) {
	page, query := MemoryPage{Memories: []Memory{}, Untrusted: true}, strings.ToLower(query)
	if s.DataKeys == nil {
		return page, errStorageOff
	}
	err := s.storageTx(ctx, func(q *database.Queries) error {
		key, err := s.readOwnerKey(ctx, q, owner)
		if err != nil || key == nil {
			return err
		}
		limit := int64(memoryPageItems + 1) // one more row than fits tells whether a next page exists
		if query != "" {
			limit = 1 << 31
		}
		rows, err := q.ListMemories(ctx, database.ListMemoriesParams{Owner: owner, Agent: memoryAgent(agent), Before: cursor, Page: limit})
		if err != nil {
			return err
		}
		size := 0
		for _, r := range rows {
			text, err := key.Open(r.Sealed, recordAAD("memory", owner, agent, r.ID))
			bytes := int64(len(text))
			if err != nil {
				if !unreadable {
					return err
				}
				stored, err := q.MemoryBytes(ctx, database.MemoryBytesParams{ID: r.ID, Owner: owner, Agent: memoryAgent(agent)})
				if errors.Is(err, pgx.ErrNoRows) {
					continue // deleted since the list was read
				}
				if err != nil {
					return err
				}
				bytes = int64(stored)
			}
			lost := err != nil
			if !strings.Contains(strings.ToLower(text), query) {
				continue
			}
			n := len(page.Memories)
			if n == memoryPageItems || n > 0 && size+len(text) > memoryPageBytes {
				page.Next = page.Memories[n-1].ID
				return nil
			}
			size += len(text)
			page.Memories = append(page.Memories, Memory{r.ID, text, r.Created.Time.UTC(), r.Updated.Time.UTC(), bytes, lost})
		}
		return nil
	})
	return page, err
}

// memoryUsage is what all of owner's memories use and may use, for a tool answer. It is nil when it cannot be read: the
// tool's own work is done by then, and an error would make the agent save again.
func (s *Service) memoryUsage(ctx context.Context, owner string) map[string]int64 {
	usage, err := s.storageUsage(ctx, owner)
	if err != nil {
		return nil
	}
	var items, bytes int64
	for _, u := range usage {
		if u.Kind == "memory" {
			items, bytes = items+u.Items, bytes+u.Bytes
		}
	}
	return map[string]int64{"items": items, "max_items": s.Memory.OwnerItems, "bytes": bytes, "max_bytes": s.Memory.OwnerBytes}
}

// memoryTool runs a knowslink_memory_* tool for an agent of owner.
func (s *Service) memoryTool(ctx context.Context, owner, agent, name string, args json.RawMessage) (any, error) {
	var scope, id, text, query, cursor string
	var input any
	switch name {
	case "knowslink_memory_save":
		input = &struct {
			Scope *string `json:"scope"`
			Text  *string `json:"text"`
		}{&scope, &text}
	case "knowslink_memory_search":
		input = &struct {
			Scope  *string `json:"scope"`
			Query  *string `json:"query"`
			Cursor *string `json:"cursor"`
		}{&scope, &query, &cursor}
	case "knowslink_memory_list":
		input = &struct {
			Scope  *string `json:"scope"`
			Cursor *string `json:"cursor"`
		}{&scope, &cursor}
	case "knowslink_memory_update":
		input = &struct {
			Scope *string `json:"scope"`
			ID    *string `json:"id"`
			Text  *string `json:"text"`
		}{&scope, &id, &text}
	case "knowslink_memory_delete":
		input = &struct {
			Scope *string `json:"scope"`
			ID    *string `json:"id"`
		}{&scope, &id}
	default:
		return nil, fault("unsupported_method")
	}
	op := strings.TrimPrefix(name, memoryToolPrefix)
	if Strict(args, input) != nil || scope != "user" && scope != "agent" ||
		(op == "save" || op == "update") && strings.TrimSpace(text) == "" ||
		op == "search" && strings.TrimSpace(query) == "" ||
		(op == "update" || op == "delete") && !uuidPattern.MatchString(id) ||
		cursor != "" && !uuidPattern.MatchString(cursor) {
		return nil, fault("invalid_schema")
	}
	if s.DataKeys == nil {
		return nil, errStorageOff
	}
	if scope == "user" {
		agent = ""
	}
	var err error
	out := map[string]any{"id": id, "scope": scope, "bytes": len(text)}
	switch op {
	case "save":
		out["id"], err = s.memorySave(ctx, owner, agent, text)
	case "update":
		err = s.memoryUpdate(ctx, owner, agent, id, text)
	case "delete":
		out = map[string]any{"id": id, "state": "deleted"}
		err = s.memoryDelete(ctx, owner, agent, id)
	default:
		page, err := s.memoryPage(ctx, owner, agent, query, cursor)
		if err != nil {
			return nil, err
		}
		page.Usage = s.memoryUsage(ctx, owner)
		return page, nil
	}
	if err != nil {
		return nil, err
	}
	if usage := s.memoryUsage(ctx, owner); usage != nil {
		out["usage"] = usage
	}
	return out, nil
}
