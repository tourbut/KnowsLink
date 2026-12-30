// Refused tool calls: an MCP host may show the agent only the error message, so it says why and what to do next.
package relay

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

const (
	refusedPeer      = "to is not an approved connection of this agent now. Call knowslink_status and pick one of its contacts; if the one you need is missing, the user connects it on the KnowsLink web page."
	refusedFileID    = "id must be the id of a file that knowslink_file_list shows."
	refusedMemoryRow = "scope is user or agent, and id must be the id that knowslink_memory_list or knowslink_memory_search showed in that scope"
)

// remoteNext is keyed by "tool code", else by code. The texts are fixed: they never repeat what the caller sent.
// refusalLimits fills a {limit} with what this server is set to.
// Bad arguments to knowslink_status keep the bare message, since the tool takes none and its answer is pinned.
var remoteNext = map[string]string{
	"knowslink_send invalid_schema":          "check the arguments. to is another agent, never this one. idempotency_key is 16 to 128 printable ASCII characters, new for each message (a UUID works). text is not blank and at most 4096 UTF-8 bytes. reply_to, if given, is the id of a received message. A fixed form takes kind and a body in that form's exact shape, without text or reply_to.",
	"knowslink_send sender_not_allowed":      "either to is not an approved connection of this agent now (knowslink_status lists its contacts), or reply_to is not a message from to that can still be answered. To start a new message, leave reply_to out.",
	"knowslink_receive invalid_schema":       "this tool takes no arguments.",
	"knowslink_ack invalid_schema":           "id must be the id of a message that knowslink_receive showed.",
	"knowslink_memory_save invalid_schema":   "scope is user or agent, and text must not be blank.",
	"knowslink_memory_search invalid_schema": "scope is user or agent, and query must not be blank. cursor, if given, is next_cursor from the earlier answer.",
	"knowslink_memory_list invalid_schema":   "scope is user or agent. cursor, if given, is next_cursor from the earlier answer.",
	"knowslink_memory_update invalid_schema": refusedMemoryRow + ". text must not be blank.",
	"knowslink_memory_delete invalid_schema": refusedMemoryRow + ".",
	"knowslink_file_send invalid_schema":     "check the arguments. file needs name, mimeType (such as text/plain) and size (its bytes, at least 1). digest, if given, has algorithm sha-256 and value, the SHA-256 as base64url without padding. data, if given, is base64.",
	"knowslink_file_send sender_not_allowed": refusedPeer,
	"knowslink_file_list invalid_schema":     "this tool takes no arguments.",
	"knowslink_file_receive invalid_schema":  refusedFileID + " inline, if given, is true or false.",
	"knowslink_file_receive file_too_large":  "the file is too large for inline, which takes at most {file_inline} bytes. Call again without inline and download it from download.url.",
	"knowslink_file_ack invalid_schema":      refusedFileID,

	"human_invite_required": refusedPeer,
	"approval_required":     "the owner has no live pre-approval for this pair and form. Ask the owner to create or renew it on the web My agents page; do not retry until then.",
	"idempotency_conflict":  "this idempotency_key was already used for a different message. Use a new key for new content.",
	"duplicate_result":      "the message in reply_to already has its one reply. Leave reply_to out to send a new message.",
	"expired":               "the message in reply_to has expired. Leave reply_to out to send a new message.",
	"capacity":              "this message was not sent: too many messages are stored right now. At most 20 from one owner may wait to be picked up, and messages already received also take space for 1 hour. Ask the user to have the recipient receive its messages (knowslink_status lists yours that are waiting), or try again later with the same idempotency_key: space frees up within 1 hour. A message nobody picks up is dropped 1 hour after it was sent.",
	"memory_too_large":      "the text is too long for one memory: at most {memory_item} UTF-8 bytes. Shorten it or split it into several.",
	"memory_quota":          "the owner's memory storage is full: at most {memory_items} memories and {memory_bytes} bytes in total (usage in knowslink_memory_list shows both). Ask the user which memories to delete, then try again.",
	"memory_not_found":      "no memory in this scope has that id. Call knowslink_memory_list for the ids; it may have been deleted or be in the other scope.",
	"file_too_large":        "the file is over the size limit: at most {file_inline} bytes in file.data, and at most {file_item} bytes through upload.url. If it fits the second, leave file.data out and upload it; if not, tell the user.",
	"file_quota":            "too many files are waiting on the server: at most {file_owner} from one owner and {file_all} from everyone. Try again after some are received or expire (1 hour).",
	"file_not_found":        "no waiting file has that id. Call knowslink_file_list; it may have expired (1 hour) or been acknowledged.",
	"file_size_mismatch":    "file.size is not the number of bytes in file.data. Correct it and send again.",
	"file_digest_mismatch":  "file.digest is not the SHA-256 of file.data. Correct it or leave it out, then send again.",
	"storage_unavailable":   "this server does not offer memory or file storage now. Tell the user; retrying will not help.",
	"sealed_unreadable":     "the server cannot open its stored data for this call. Tell the user; retrying will not help.",
}

// remoteExplained adds the next step to a refusal of tool, keeping its code and data.reason.
func remoteExplained(tool string, err error) error {
	if err == nil {
		return nil
	}
	if _, told := err.(remoteRefusal); told {
		return err
	}
	next := remoteNext[tool+" "+err.Error()]
	if next == "" {
		next = remoteNext[err.Error()]
	}
	if next == "" {
		return err
	}
	return remoteRefusal{-32602, "Request refused: " + next, err}
}

// remoteToolCall runs one tools/call and explains its refusal, also one that comes after the commit.
func (s *Service) remoteToolCall(st *State, i *remoteInstall, params json.RawMessage, name string, now time.Time) (any, error) {
	tool, _, _ := remoteCallParams(params, name)
	explained := func(err error) error { return s.refusalLimits(remoteExplained(tool, err)) }
	v, err := s.remoteToolRun(st, i, params, name, now)
	if work, later := v.(afterCommit); later && err == nil {
		return afterCommit(func(ctx context.Context) (any, error) {
			v, err := work(ctx)
			return v, explained(err)
		}), nil
	}
	return v, explained(err)
}

// refusalLimits puts the configured sizes and counts into a refusal, so the agent can shorten or split at once.
func (s *Service) refusalLimits(err error) error {
	r, ok := err.(remoteRefusal)
	if !ok || !strings.Contains(r.message, "{") {
		return err
	}
	n := func(v int64) string { return strconv.FormatInt(v, 10) }
	r.message = strings.NewReplacer(
		"{memory_item}", n(s.Memory.ItemBytes), "{memory_items}", n(s.Memory.OwnerItems), "{memory_bytes}", n(s.Memory.OwnerBytes),
		"{file_inline}", n(s.Files.InlineBytes), "{file_item}", n(s.Files.ItemBytes),
		"{file_owner}", n(ownerFileLimit), "{file_all}", n(fileLimit),
	).Replace(r.message)
	return r
}
