// Claude routine wake calls the owner's claude.ai scheduled task through its fire API when text waits for a remote agent.
// It shares the Grok engine (routine_wake.go): arrival detection, spacing, hourly cap, lease and sealing.
package relay

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Only the fire endpoint of one task: no other host, path, query, port or userinfo.
var claudeURLPattern = regexp.MustCompile(`^https://api\.anthropic\.com/v1/claude_code/routines/trig_[A-Za-z0-9_-]{1,128}/fire$`)
var claudeKeyPattern = regexp.MustCompile(`^sk-ant-oat01-[A-Za-z0-9_-]{8,512}$`)

// claudeClient is replaced only by tests; production posts through the SSRF-guarded remote client with a longer wait.
var claudeClient = func() *http.Client {
	c := remoteHTTPClient()
	c.Timeout = claudeTimeout
	c.Transport.(*http.Transport).ResponseHeaderTimeout = claudeTimeout
	return c
}

const (
	// The fire API answers once the session exists, which can take longer than the 5 s Events callbacks get.
	claudeTimeout = 30 * time.Second
	// The lease outlives the call and its finish transaction, so a running call is never claimed twice.
	claudeLease   = 45 * time.Second
	claudeVersion = "2023-06-01"
)

// claudeBuiltinDeny lists built-in tools (code.claude.com/docs/en/tools-reference) that write files, run commands or
// send anything out of a called session, let it keep waking itself (McpEvents, ScheduleWakeup) and spend usage, or leave
// a mark on the next run or the owner's account (worktrees, scheduled tasks, connector/plugin/skill suggestions).
// mcp__claude-code-remote__* holds add_repo, which would add a repository whose rules no longer apply, and PR subscriptions.
var claudeBuiltinDeny = []string{"Agent", "Artifact", "Bash", "CodeHost", "CronCreate", "CronDelete", "Edit", "EnterWorktree", "ExitWorktree", "McpEvents", "Monitor", "NotebookEdit", "PowerShell", "PushNotification", "REPL", "RemoteTrigger",
	"SavePlugin", // not in the official table; seen in a real routine run on 2026-12-27
	"ScheduleWakeup", "SendMessage", "SendUserFile", "ShareOnboardingGuide", "SuggestConnectors", "SuggestPluginInstall", "SuggestSkills", "WebFetch", "WebSearch", "Workflow", "Write",
	"mcp__claude-code-remote__*"}

// claudeReadable are the only KnowsLink tools a called session keeps; every other remote tool, new ones included, is denied.
var claudeReadable = []string{"knowslink_receive", "knowslink_status"}

// claudeGuard is the .claude/settings.json the owner puts alone in the private repository the task runs in.
func claudeGuard() string {
	deny := append([]string{}, claudeBuiltinDeny...)
	for _, tool := range remoteTools() {
		name, _ := tool.(map[string]any)["name"].(string)
		if !slices.Contains(claudeReadable, name) {
			deny = append(deny, "mcp__*__"+name)
		}
	}
	raw, _ := json.MarshalIndent(map[string]any{"permissions": map[string]any{"deny": deny}}, "", "  ")
	return string(raw)
}

type claudeView struct {
	Agent                             humanAgent
	Registered, On, Unknown           bool
	Tail, State, Cause, Until, LastOK string
}

func (st *State) setClaudeRoutine(sealer *Sealer, owner, agent, target, key string, now time.Time) error {
	return st.storeRoutine(sealer, owner, agent, target, key, true, now)
}

func (st *State) removeClaudeRoutine(owner, agent string) error {
	return st.dropRoutine(owner, agent, true)
}

// switchClaudeRoutine turns a saved task off (the sealed token stays) or on again, also after a stop the owner fixed on
// claude.ai (paused task, permission); only an unreadable token needs a new registration. Text that arrived while it was
// off or stopped does not ring on resume, only the next new arrival does, and a 429 rest stays.
func (st *State) switchClaudeRoutine(owner, agent string, on bool, now time.Time) error {
	a, w := st.Agents[agent], st.wakes(true)[agent]
	if a == nil || a.Owner != owner || w == nil || w.URL == "" {
		return fault("sender_not_allowed")
	}
	if on && w.Broken && w.Result == routineSealLost {
		return fault("claude_reregister")
	}
	// Dropping the lease makes a call still in flight finish without touching the new state.
	w.Off, w.Lease, w.LeaseUntil, w.Pending = !on, "", time.Time{}, ""
	if on {
		w.Broken, w.Seen = false, st.eventPending(agent, now)
	}
	return nil
}

// finishClaude judges a fire answer: 2xx started a session; no connection or 503 retries once after 30 s; an unknown answer
// or another 5xx is not repeated, since a session may exist; 429 rests until Retry-After; 400/401/403/404/410, a redirect
// or a lost key stops until the owner registers again.
func (st *State) finishClaude(w *routineWake, job routineJob, status int, now time.Time) {
	switch {
	case status >= 200 && status < 300:
		w.LastOK = now
	case status == 400 || status == 401 || status == 403 || status == 404 || status == 410 || status >= 300 && status < 400 || status == routineSealLost:
		w.Broken = true
	case status == 429:
		w.Next, w.Attempts = claudeRest(job.Retry, w.Window.Add(time.Hour), now), 0
		return
	case (status == 0 || status == 503) && w.Attempts < 2:
		w.Next = now.Add(routineRetry)
		return
	}
	w.Seen, w.Pending = job.Wake.Pending, ""
}

// claudeRest reads Retry-After as seconds or an HTTP date; a missing or unreadable value waits for fallback. The result
// stays between 30 s and 1 hour so an absurd value cannot hold the task for long.
func claudeRest(value string, fallback, now time.Time) time.Time {
	at := fallback
	value = strings.TrimSpace(value)
	if s, err := strconv.ParseInt(value, 10, 64); err == nil && s >= 0 {
		at = now.Add(time.Duration(min(s, 3600)) * time.Second)
	} else if t, err := http.ParseTime(value); err == nil {
		at = t
	}
	if floor := now.Add(routineRetry); at.Before(floor) {
		return floor
	}
	if ceil := now.Add(time.Hour); at.After(ceil) {
		return ceil
	}
	return at
}

// claudePost fires the task with no body: only the bearer token and API version, never text, names or IDs. A redirect
// comes back as its 3xx status, unfollowed.
func claudePost(ctx context.Context, client *http.Client, target, key string) (int, string) {
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	status, header := routineSend(ctx, &c, target, http.NoBody, map[string]string{"Authorization": "Bearer " + key, "anthropic-version": claudeVersion})
	return status, header.Get("Retry-After")
}

// claudeViews lists the owner's remote agents with the saved task's state; only the task ID's last 4 characters show.
func (st *State) claudeViews(own []humanAgent, now time.Time, lang string) []claudeView {
	views := []claudeView{}
	for _, a := range own {
		if !st.remoteAgent(a.ID, now) {
			continue
		}
		v := claudeView{Agent: a}
		if w := st.wakes(true)[a.ID]; w != nil && w.URL != "" {
			id := strings.TrimSuffix(w.URL, "/fire")
			v.Registered, v.On, v.Tail, v.State = true, !w.Off, id[len(id)-4:], "ok"
			// 503 is overload before a session exists; other 5xx and a lost answer may have started one.
			v.Unknown = w.Result == routineUnknown || w.Result >= 500 && w.Result != 503
			switch {
			case w.Broken:
				v.State, v.Cause = "stopped", claudeCause(w.Result)
			case w.Off:
				v.State = "off"
			case w.Result == 429 && now.Before(w.Next):
				v.State, v.Until = "rest", humanClock(w.Next, now, lang)
			}
			if !w.LastOK.IsZero() {
				v.LastOK = humanClock(w.LastOK, now, lang)
			}
		}
		views = append(views, v)
	}
	return views
}

func claudeCause(status int) string {
	switch {
	case status == 400:
		return "paused"
	case status == 401:
		return "mismatch"
	case status == 403:
		return "forbidden"
	case status == 404 || status == 410:
		return "missing"
	case status >= 300 && status < 400:
		return "redirect"
	case status == routineSealLost:
		return "seal"
	}
	return "other"
}
