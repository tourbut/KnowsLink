// Claude routine wake checks: fire URL and token refusal, the bare request, per-status handling, switching and the deny file.
package relay

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const claudeTestURL = "https://api.anthropic.com/v1/claude_code/routines/trig_FAKEtest0123/fire"
const claudeTestKey = "sk-ant-oat01-FAKE-not-a-real-token-0123456789"

func claudeFixture(t *testing.T) (*State, *Sealer, string, func(id string, at time.Time), time.Time) {
	t.Helper()
	st, sealer, agent, arrive, now := routineFixture(t)
	if err := st.setClaudeRoutine(sealer, "agent_b", agent, claudeTestURL, claudeTestKey, now); err != nil {
		t.Fatal(err)
	}
	return st, sealer, agent, arrive, now
}

func TestClaudeRoutineRegistrationRefusesBadInputAndSealsToken(t *testing.T) {
	st, sealer, agent, _, now := routineFixture(t)
	for _, bad := range []string{
		"http://api.anthropic.com/v1/claude_code/routines/trig_abc/fire",
		"https://api.anthropic.com.evil.example/v1/claude_code/routines/trig_abc/fire",
		"https://evil.example/v1/claude_code/routines/trig_abc/fire",
		"https://api.anthropic.com/v1/claude_code/routines/abc/fire",
		"https://api.anthropic.com/v1/claude_code/routines/trig_abc",
		"https://api.anthropic.com/v1/claude_code/routines/trig_abc/fire?x=1",
		"https://api.anthropic.com/v1/claude_code/routines/trig_abc/../fire",
		"https://user@api.anthropic.com/v1/claude_code/routines/trig_abc/fire",
		"https://api.anthropic.com:8443/v1/claude_code/routines/trig_abc/fire",
		routineTestURL,
	} {
		if err := st.setClaudeRoutine(sealer, "agent_b", agent, bad, claudeTestKey, now); err == nil || err.Error() != "claude_url" {
			t.Fatalf("accepted %q: %v", bad, err)
		}
	}
	for _, bad := range []string{"", routineTestKey, "sk-ant-oat01-", "sk-ant-api03-FAKE0123456789", "sk-ant-oat01-has space here", "sk-ant-oat01-" + strings.Repeat("k", 513)} {
		if err := st.setClaudeRoutine(sealer, "agent_b", agent, claudeTestURL, bad, now); err == nil || err.Error() != "claude_key" {
			t.Fatalf("accepted token %q: %v", bad, err)
		}
	}
	if err := st.setClaudeRoutine(sealer, "agent_a", agent, claudeTestURL, claudeTestKey, now); err == nil || err.Error() != "sender_not_allowed" {
		t.Fatal("another owner registered a task", err)
	}
	if len(st.Remote.Claude) != 0 {
		t.Fatal("refused registration stored a record")
	}
	if err := st.setClaudeRoutine(sealer, "agent_b", agent, claudeTestURL, claudeTestKey, now); err != nil {
		t.Fatal(err)
	}
	w := st.Remote.Claude[agent]
	if plain, err := sealer.Open(w.Key, "claude:"+agent); err != nil || plain != claudeTestKey {
		t.Fatal("sealed token did not round-trip", err)
	}
	if _, err := sealer.Open(w.Key, agent); err == nil {
		t.Fatal("a claude.ai token opened as a Grok key")
	}
	if len(st.Remote.Routines) != 0 {
		t.Fatal("a claude.ai task landed in the Grok map")
	}
	raw, _ := json.Marshal(st)
	views, _ := json.Marshal(map[string]any{"ClaudeRoutines": st.claudeViews(st.humanAgents("agent_b"), now, "ko"), "ClaudeGuard": claudeGuard()})
	if strings.Contains(string(raw), claudeTestKey) || strings.Contains(string(views), claudeTestKey) || strings.Contains(string(views), "FAKEtest") {
		t.Fatal("token or full URL leaked into state or view")
	}
	if v := st.claudeViews(st.humanAgents("agent_b"), now, "ko"); len(v) != 1 || v[0].Tail != "0123" || v[0].State != "ok" || !v[0].On {
		t.Fatalf("view: %+v", v)
	}
	if err := st.removeClaudeRoutine("agent_a", agent); err == nil {
		t.Fatal("another owner removed the task")
	}
	if err := st.removeClaudeRoutine("agent_b", agent); err != nil || st.Remote.Claude[agent].Key != "" || st.Remote.Claude[agent].URL != "" {
		t.Fatal("remove kept the sealed token", err)
	}
}

func TestClaudeRoutineFireRequestIsBare(t *testing.T) {
	var got *http.Request
	var body []byte
	var hits atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/moved":
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
			return
		case "/busy":
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(429)
			return
		}
		got, body = r, must(io.ReadAll(r.Body))
		w.Write([]byte(`{"session_id":"fake"}`))
	}))
	defer server.Close()
	if status, _ := claudePost(context.Background(), server.Client(), server.URL+"/fire", claudeTestKey); status != 200 {
		t.Fatal(status)
	}
	if got.Method != "POST" || len(body) != 0 || got.Header.Get("Authorization") != "Bearer "+claudeTestKey || got.Header.Get("anthropic-version") != "2023-06-01" {
		t.Fatal("request", got.Method, got.Header, body)
	}
	for name := range got.Header {
		if !slices.Contains([]string{"Authorization", "Anthropic-Version", "User-Agent", "Accept-Encoding", "Content-Length"}, name) {
			t.Fatal("extra header", name)
		}
	}
	if status, _ := claudePost(context.Background(), server.Client(), server.URL+"/moved", claudeTestKey); status != 302 || hits.Load() != 2 {
		t.Fatal("redirect was followed or misread", status, hits.Load())
	}
	if status, retry := claudePost(context.Background(), server.Client(), server.URL+"/busy", claudeTestKey); status != 429 || retry != "120" {
		t.Fatal("429", status, retry)
	}
	// The production client keeps the SSRF guard.
	if status, _ := claudePost(context.Background(), claudeClient(), "https://127.0.0.1/v1/claude_code/routines/trig_x/fire", claudeTestKey); status != 0 {
		t.Fatal("loopback reached", status)
	}
}

func TestClaudeRoutineResultHandling(t *testing.T) {
	for _, c := range []struct {
		name    string
		status  []int
		retry   string
		posts   int
		state   string
		cause   string
		unknown bool
	}{
		{"started", []int{200}, "", 1, "ok", "", false},
		{"paused task", []int{400}, "", 1, "stopped", "paused", false},
		{"token mismatch", []int{401}, "", 1, "stopped", "mismatch", false},
		{"no permission", []int{403}, "", 1, "stopped", "forbidden", false},
		{"missing task", []int{404}, "", 1, "stopped", "missing", false},
		{"redirect", []int{302}, "", 1, "stopped", "redirect", false},
		{"lost seal key", []int{routineSealLost}, "", 1, "stopped", "seal", false},
		{"500 is not repeated", []int{500}, "", 1, "ok", "", true},
		{"unknown answer is not repeated", []int{routineUnknown}, "", 1, "ok", "", true},
		{"503 retries once", []int{503, 503}, "", 2, "ok", "", false},
		{"connection failure retries once", []int{0, 200}, "", 2, "ok", "", false},
		{"429 rests", []int{429}, "120", 1, "rest", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			st, _, _, arrive, now := claudeFixture(t)
			arrive(firstID, now)
			at, posts := now, 0
			for _, status := range c.status {
				job, next := st.claimRoutine(at)
				if job == nil || !job.Claude {
					t.Fatalf("call %d not claimed (next %v)", posts+1, next)
				}
				posts++
				job.Retry = c.retry
				st.finishRoutine(*job, status, at)
				at = at.Add(routineRetry)
			}
			if job, _ := st.claimRoutine(at); job != nil {
				t.Fatal("an extra call was claimed")
			}
			v := st.claudeViews(st.humanAgents("agent_b"), at, "ko")[0]
			if posts != c.posts || v.State != c.state || v.Cause != c.cause || v.Unknown != c.unknown {
				t.Fatalf("posts=%d view=%+v", posts, v)
			}
			if c.status[len(c.status)-1] == 200 && v.LastOK == "" {
				t.Fatal("success time missing")
			}
		})
	}
}

func TestClaudeRoutineRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	window := now.Add(40 * time.Minute)
	for value, want := range map[string]time.Time{
		"120":                           now.Add(2 * time.Minute),
		"":                              window,
		"soon":                          window,
		"-5":                            window,
		"0":                             now.Add(routineRetry),
		"99999999999999":                now.Add(time.Hour),
		"Sun, 27 Dec 2026 10:05:00 GMT": now.Add(5 * time.Minute),
		"Mon, 28 Dec 2026 10:00:00 GMT": now.Add(time.Hour),
	} {
		if got := claudeRest(value, window, now); !got.Equal(want) {
			t.Errorf("Retry-After %q: %v, want %v", value, got, want)
		}
	}
	// The rest ends and the waiting set rings again.
	st, _, _, arrive, start := claudeFixture(t)
	arrive(firstID, start)
	job, _ := st.claimRoutine(start)
	job.Retry = "120"
	st.finishRoutine(*job, 429, start)
	if again, next := st.claimRoutine(start.Add(time.Minute)); again != nil || !next.Equal(start.Add(2*time.Minute)) {
		t.Fatalf("rang during the rest: next=%v", next)
	}
	if again, _ := st.claimRoutine(start.Add(2 * time.Minute)); again == nil {
		t.Fatal("the rest did not end")
	}
}

func TestClaudeRoutineCoalescesAndSwitches(t *testing.T) {
	st, sealer, agent, arrive, now := claudeFixture(t)
	arrive(firstID, now)
	arrive(secondID, now)
	job, _ := st.claimRoutine(now)
	if job == nil || job.Pending != 2 {
		t.Fatal("two arrivals did not make one call", job)
	}
	st.finishRoutine(*job, 200, now)
	st.Messages[firstID].Receipt.State = "delivered"
	st.Messages[secondID].Receipt.State = "delivered"
	if again, _ := st.claimRoutine(now.Add(10 * time.Minute)); again != nil {
		t.Fatal("read text rang")
	}

	if err := st.switchClaudeRoutine("agent_a", agent, false, now); err == nil {
		t.Fatal("another owner switched the task")
	}
	if err := st.switchClaudeRoutine("agent_b", agent, false, now); err != nil {
		t.Fatal(err)
	}
	later := now.Add(10 * time.Minute)
	arrive(routineThirdID, later)
	if again, _ := st.claimRoutine(later); again != nil {
		t.Fatal("a switched-off task rang")
	}
	if v := st.claudeViews(st.humanAgents("agent_b"), later, "ko")[0]; v.State != "off" || v.On || st.Remote.Claude[agent].Key == "" {
		t.Fatalf("off view or token: %+v", v)
	}
	if err := st.switchClaudeRoutine("agent_b", agent, true, later); err != nil {
		t.Fatal(err)
	}
	if again, _ := st.claimRoutine(later.Add(5 * time.Minute)); again != nil {
		t.Fatal("text that arrived while off rang on resume")
	}
	arrive(gateID, later.Add(5*time.Minute))
	if again, _ := st.claimRoutine(later.Add(5 * time.Minute)); again == nil {
		t.Fatal("a new arrival after resume did not ring", again)
	}
	// Grok and claude.ai registrations live side by side; each rings for itself.
	if err := st.setRoutine(sealer, "agent_b", agent, routineTestURL, routineTestKey, now); err != nil {
		t.Fatal(err)
	}
	if grok, _ := st.claimRoutine(later.Add(5 * time.Minute)); grok == nil || grok.Claude {
		t.Fatal("the Grok registration did not ring", grok)
	}
}

func TestClaudeGuardDeniesEveryToolButReading(t *testing.T) {
	var guard struct{ Permissions struct{ Deny []string } }
	if err := json.Unmarshal([]byte(claudeGuard()), &guard); err != nil {
		t.Fatal(err)
	}
	deny := guard.Permissions.Deny
	for _, tool := range remoteTools() {
		name := tool.(map[string]any)["name"].(string)
		if slices.Contains(deny, "mcp__*__"+name) == slices.Contains(claudeReadable, name) {
			t.Errorf("%s: denied=%v", name, slices.Contains(deny, "mcp__*__"+name))
		}
	}
	// Compare as Claude Code does, with globs in the tool-name position.
	denied := func(name string) bool {
		return slices.ContainsFunc(deny, func(rule string) bool { ok, _ := path.Match(rule, name); return ok })
	}
	for _, name := range []string{"Bash", "Edit", "Write", "WebFetch", "WebSearch", "Agent", "PushNotification", "SavePlugin", "CronDelete", "EnterWorktree", "ExitWorktree",
		"SuggestConnectors", "SuggestPluginInstall", "SuggestSkills", "mcp__claude-code-remote__add_repo", "mcp__claude-code-remote__subscribe_pr_activity",
		"mcp__claude-code-remote__unsubscribe_pr_activity", "mcp__KnowsLink__knowslink_send", "mcp__claude_ai_KnowsLink__knowslink_file_send"} {
		if !denied(name) {
			t.Errorf("%s is not denied", name)
		}
	}
	for _, name := range []string{"ToolSearch", "Read", "Glob", "Grep", "mcp__KnowsLink__knowslink_receive", "mcp__claude_ai_KnowsLink__knowslink_status"} {
		if denied(name) {
			t.Errorf("%s is denied", name)
		}
	}
}

// A 429 rest survives the waiting set emptying, a new arrival and a switch off and on.
func TestClaudeRoutineRestOutlivesANewArrival(t *testing.T) {
	st, _, agent, arrive, now := claudeFixture(t)
	arrive(firstID, now)
	job, _ := st.claimRoutine(now)
	job.Retry = "600"
	st.finishRoutine(*job, 429, now)
	st.Messages[firstID].Receipt.State = "delivered"
	if again, _ := st.claimRoutine(now.Add(time.Minute)); again != nil {
		t.Fatal("read text rang")
	}
	if err := st.switchClaudeRoutine("agent_b", agent, false, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.switchClaudeRoutine("agent_b", agent, true, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	arrive(secondID, now.Add(8*time.Minute))
	if again, next := st.claimRoutine(now.Add(8 * time.Minute)); again != nil || !next.Equal(now.Add(10*time.Minute)) {
		t.Fatalf("a new arrival cut the rest short: next=%v", next)
	}
	if v := st.claudeViews(st.humanAgents("agent_b"), now.Add(8*time.Minute), "ko")[0]; v.State != "rest" {
		t.Fatalf("rest no longer shown: %+v", v)
	}
	if again, _ := st.claimRoutine(now.Add(10 * time.Minute)); again == nil {
		t.Fatal("the arrival did not ring after the rest")
	}
}

// Text that arrives while a call is in flight, after the announced set was read, still rings once the call ends.
func TestRoutineArrivalDuringCallIsNotLost(t *testing.T) {
	for _, claude := range []bool{false, true} {
		st, sealer, agent, arrive, now := routineFixture(t)
		if err := st.storeRoutine(sealer, "agent_b", agent, map[bool]string{false: routineTestURL, true: claudeTestURL}[claude], map[bool]string{false: routineTestKey, true: claudeTestKey}[claude], claude, now); err != nil {
			t.Fatal(err)
		}
		arrive(firstID, now)
		job, _ := st.claimRoutine(now)
		st.Messages[firstID].Receipt.State = "delivered"
		st.claimRoutine(now.Add(5 * time.Second))
		arrive(secondID, now.Add(6*time.Second))
		st.claimRoutine(now.Add(7 * time.Second))
		st.finishRoutine(*job, 200, now.Add(10*time.Second))
		if again, _ := st.claimRoutine(now.Add(routineSpacing)); again == nil {
			t.Fatalf("claude=%v: the arrival during the call never rang", claude)
		}
	}
}

// A task stopped by 400 or 403 resumes on the saved token; only an unreadable token needs a new registration.
func TestClaudeRoutineResumesAfterStop(t *testing.T) {
	for _, status := range []int{400, 403, routineSealLost} {
		st, _, agent, arrive, now := claudeFixture(t)
		arrive(firstID, now)
		job, _ := st.claimRoutine(now)
		st.finishRoutine(*job, status, now)
		later := now.Add(routineSpacing)
		err := st.switchClaudeRoutine("agent_b", agent, true, later)
		if status == routineSealLost {
			if err == nil || err.Error() != "claude_reregister" {
				t.Fatal("a lost token resumed", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(status, err)
		}
		if v := st.claudeViews(st.humanAgents("agent_b"), later, "ko")[0]; v.State != "ok" {
			t.Fatalf("%d: %+v", status, v)
		}
		arrive(secondID, later)
		if again, _ := st.claimRoutine(later); again == nil {
			t.Fatal(status, "a resumed task did not ring")
		}
	}
}
