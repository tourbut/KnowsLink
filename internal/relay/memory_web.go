// The owner's memory screen: what their agents keep, how much of the limit it uses, and deletion (SAR-MEMORY-001-WEB).
// The owner comes only from the browser session; a request names at most an agent or a memory ID under that owner.
package relay

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// memoryScope is one agent (or the user memories, without an agent) with what it keeps.
type memoryScope struct {
	humanAgent
	Items int64
	Size  string
}

type memoryRow struct {
	ID, Text, When, Size string
	Unreadable           bool
}

// memoryOwner is what the screen needs from the relay state. Memory work follows in its own transaction, so it never
// holds the relay row lock.
type memoryOwner struct {
	owner  string
	named  bool
	recent bool // re-checked within reauthWindow
	agents []humanAgent
	now    time.Time
}

func (s *Service) memorySession(w http.ResponseWriter, r *http.Request) (memoryOwner, error) {
	v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, session, err := s.memberHit(w, st, r, now)
		if err != nil {
			return nil, err
		}
		m := st.Members[id]
		o := memoryOwner{owner: m.Owner, named: m.Name != "", recent: now.Sub(session.Verified) < reauthWindow, now: now}
		for id, a := range st.Agents {
			if a.Owner == m.Owner {
				o.agents = append(o.agents, humanAgentView(id, a))
			}
		}
		return o, nil
	})
	if err != nil {
		return memoryOwner{}, err
	}
	return v.(memoryOwner), nil
}

// memoryRefused answers a failure: the sign-in page for an ended session, else the refusal page back to the screen.
func memoryRefused(w http.ResponseWriter, r *http.Request, err error) {
	problem := safeProblem(err)
	switch err.Error() {
	case "invalid_auth":
		expired(w, r)
		return
	case "unavailable", "abnormal_clock":
		problem = "일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."
	case "memory_not_found":
		problem = "이미 지웠거나 찾을 수 없는 메모리입니다."
	}
	screen := "/home/memory"
	if agent := r.PostFormValue("agent"); agent != "" {
		screen += "?agent=" + agent
	}
	refusedAt(w, "내 메모리", refusal{statusFor(err), problem, err.Error() == "reauth_required", false}, "/home/memory", screen)
}

func sizeText(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return strings.Replace(fmt.Sprintf("%.1f KB", float64(n)/(1<<10)), ".0 ", " ", 1)
	}
	return strings.Replace(fmt.Sprintf("%.1f MB", float64(n)/(1<<20)), ".0 ", " ", 1)
}

func (s *Service) memoryScreen(w http.ResponseWriter, r *http.Request) {
	o, err := s.memorySession(w, r)
	if err != nil {
		memoryRefused(w, r, err)
		return
	}
	if !o.named {
		http.Redirect(w, r, "/home/name", 303)
		return
	}
	usage, err := s.storageUsage(r.Context(), o.owner)
	if err != nil {
		memoryRefused(w, r, err)
		return
	}
	var items, bytes int64
	var files, fileBytes int64
	user, kept := memoryScope{Size: sizeText(0)}, map[string]Usage{}
	for _, u := range usage {
		if u.Kind == "file" {
			files, fileBytes = files+u.Items, fileBytes+u.Bytes
		}
		if u.Kind != "memory" {
			continue
		}
		items, bytes = items+u.Items, bytes+u.Bytes
		if u.Agent == "" {
			user.Items, user.Size = u.Items, sizeText(u.Bytes)
			continue
		}
		kept[u.Agent] = u
		// A revoked agent leaves the relay state after a day, but its memories stay until the owner deletes them.
		if !slices.ContainsFunc(o.agents, func(a humanAgent) bool { return a.ID == u.Agent }) {
			o.agents = append(o.agents, humanAgent{ID: u.Agent, Status: "철회", Short: shortID(u.Agent)})
		}
	}
	slices.SortFunc(o.agents, func(a, b humanAgent) int { return strings.Compare(a.ID, b.ID) })
	q, lang := r.URL.Query(), responseLang(w)
	agent := q.Get("agent")
	var selected *memoryScope
	live, gone := []memoryScope{}, []memoryScope{}
	for _, a := range distinguish(o.agents) {
		scope := memoryScope{a, kept[a.ID].Items, sizeText(kept[a.ID].Bytes)}
		switch {
		case a.Status != "철회":
			live = append(live, scope)
		case scope.Items > 0:
			gone = append(gone, scope)
		default:
			continue
		}
		if a.ID == agent {
			selected = &scope
		}
	}
	if agent != "" && selected == nil { // unknown, another owner's, or a revoked agent with nothing left
		to := "/home/memory"
		if n := q.Get("n"); n != "" {
			to += "?n=" + url.QueryEscape(n)
		}
		http.Redirect(w, r, to, 303)
		return
	}
	query, cursor := strings.TrimSpace(q.Get("q")), q.Get("cursor")
	if !uuidPattern.MatchString(cursor) {
		cursor = ""
	}
	v := map[string]any{"Title": "내 메모리", "Section": "memory", "Recent": o.recent, "Attempt": randomToken(),
		"Items": items, "MaxItems": s.Memory.OwnerItems, "Bytes": bytes, "MaxBytes": s.Memory.OwnerBytes, "Size": sizeText(bytes), "MaxSize": sizeText(s.Memory.OwnerBytes),
		"User": user, "Agents": live, "Gone": gone, "Scope": agent, "ScopeAgent": selected, "Query": query, "Cursor": cursor}
	if s.Files.Dir != "" {
		v["FilesOn"], v["Files"], v["MaxFiles"], v["FilesSize"] = true, files, ownerFileLimit, sizeText(fileBytes)
		v["FileMax"], v["FileMinutes"] = sizeText(s.Files.ItemBytes), int(math.Ceil(s.Files.TTL.Minutes()))
	}
	if q.Get("n") == "deleted" {
		v["Notice"] = "메모리를 지웠습니다."
	}
	page, err := s.memoryOwnerPage(r.Context(), o.owner, agent, query, cursor)
	switch {
	case errors.Is(err, errStorageOff):
		v["Off"] = true
	case errors.Is(err, errSealedUnreadable):
		v["Problem"] = "지금은 메모리를 열 수 없습니다. 잠시 뒤 다시 시도하세요."
	case err != nil:
		memoryRefused(w, r, err)
		return
	}
	rows := []memoryRow{}
	for _, m := range page.Memories {
		rows = append(rows, memoryRow{m.ID, m.Text, humanClock(m.Updated, o.now, lang), sizeText(m.Bytes), m.Unreadable})
	}
	v["Memories"], v["Next"] = rows, page.Next
	render(w, 200, "human-memory", v)
}

// memoryAction deletes one memory, or with all every memory of one agent. Deletion cannot be undone, so like revoking
// an agent it needs the 5-minute re-check.
func (s *Service) memoryAction(all bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		parseErr := r.ParseForm()
		o, err := s.memorySession(w, r)
		agent, id := r.PostFormValue("agent"), r.PostFormValue("id")
		switch {
		case err != nil:
		case !o.recent:
			err = fault("reauth_required")
		case parseErr != nil || agent == "" && all || agent != "" && !agentPattern.MatchString(agent) || !all && !uuidPattern.MatchString(id):
			err = fault("invalid_schema")
		case all:
			err = s.memoryClear(r.Context(), o.owner, agent)
		default:
			err = s.memoryDelete(r.Context(), o.owner, agent, id)
		}
		if err != nil {
			memoryRefused(w, r, err)
			return
		}
		to := url.Values{"n": {"deleted"}}
		if agent != "" {
			to.Set("agent", agent)
		}
		http.Redirect(w, r, "/home/memory?"+to.Encode(), 303)
	}
}

const memoryTemplates = `
{{define "memory-scope"}}<li class="row"><a href="/home/memory?agent={{.ID}}">{{template "human-agent-label" .}}</a> <span class="muted">{{.Items}}개 · {{.Size}}</span></li>{{end}}
{{define "human-memory"}}{{template "human-head" .}}<div class="shell">{{template "human-nav" .}}<main id="main" class="workspace"><h1>내 메모리</h1>{{template "human-alerts" .}}
{{if .Off}}<p class="note" role="status">이 서버에서는 지금 메모리를 쓸 수 없습니다.</p>{{else}}<p>메모리는 내 에이전트가 저장한 글입니다. 내가 지울 때까지 보관합니다.</p><p class="muted">서버에 암호화해 저장하지만 열쇠도 서버에 있어 운영자가 기술적으로 열 수 있습니다. 비밀번호나 키는 저장하지 마세요.</p><p class="links"><a href="/privacy">개인정보처리방침</a></p>
<p>메모리 {{.Items}} / {{.MaxItems}}개 · {{.Size}} / {{.MaxSize}}</p>{{if .FilesOn}}<p>기다리는 파일 {{.Files}} / {{.MaxFiles}}개 · {{.FilesSize}}</p><p class="muted">내 에이전트가 보냈고 받는 쪽이 아직 받았다고 확인하지 않은 파일입니다. 확인하지 않으면 최대 {{.FileMinutes}}분 뒤 지웁니다. 파일 하나는 {{.FileMax}}까지 보낼 수 있습니다.</p>{{end}}{{if not .Recent}}<p class="note">메모리를 지우려면 5분 안에 로그인을 다시 확인하세요. 보기는 재확인이 필요 없습니다.</p><form method="post" action="/auth/reauth"><input type="hidden" name="next" value="/home/memory{{if .Scope}}?agent={{.Scope}}{{end}}"><button aria-label="로그인 다시 확인 (메모리 지우기 전)">로그인 다시 확인</button></form>{{end}}
<section aria-labelledby="scopes-h"><h2 id="scopes-h">볼 메모리</h2><h3>유저 메모리</h3><p class="muted">내 모든 에이전트가 함께 씁니다.</p><ul class="rows"><li class="row"><a href="/home/memory">유저 메모리</a> {{with .User}}<span class="muted">{{.Items}}개 · {{.Size}}</span>{{end}}</li></ul>
{{if .Agents}}<h3>에이전트별 메모리</h3><p class="muted">그 에이전트만 씁니다.</p><ul class="rows">{{range .Agents}}{{template "memory-scope" .}}{{end}}</ul>{{end}}
{{if .Gone}}<h3>철회된 에이전트</h3><p class="muted">철회해도 메모리는 지울 때까지 남고 사용량에 들어갑니다.</p><ul class="rows">{{range .Gone}}{{template "memory-scope" .}}{{end}}</ul>{{end}}</section>
<section aria-labelledby="list-h"><h2 id="list-h">{{with .ScopeAgent}}{{template "human-agent-label" .}}{{else}}유저 메모리{{end}}</h2>
<form method="get" action="/home/memory"><input type="hidden" name="agent" value="{{.Scope}}"><label for="q">본문에서 찾기</label><input id="q" name="q" value="{{.Query}}"><button>찾기</button></form>
{{if .Memories}}<ul class="rows">{{range .Memories}}<li class="row"><p class="muted">마지막 수정 {{.When}} · {{.Size}}</p>{{if .Unreadable}}<p><strong>열 수 없는 메모리</strong> <code>{{.ID}}</code></p><p class="muted">서버가 이 메모리를 열지 못했습니다. 잠시 뒤에도 같으면 지울 수 있습니다.</p>{{else}}<p class="message-text">{{.Text}}</p>{{end}}
{{if $.Recent}}<details><summary aria-label="이 메모리 지우기: 마지막 수정 {{.When}} · {{.Size}}">지우기</summary><p>지우면 되돌릴 수 없고 에이전트도 더 볼 수 없습니다.</p><form method="post" action="/home/memory/delete"><input type="hidden" name="agent" value="{{$.Scope}}"><input type="hidden" name="id" value="{{.ID}}"><button class="danger-button">이 메모리 지우기</button></form></details>{{end}}</li>{{end}}</ul>
{{else if not .Problem}}<p>{{if .Query}}찾는 글이 들어 있는 메모리가 없습니다{{else}}저장한 메모리가 없습니다{{end}}</p><p class="muted">{{if .Query}}더 짧은 낱말로 다시 찾거나, 위에서 다른 메모리를 골라 찾아보세요.{{else}}연결한 에이전트에게 “이 내용을 KnowsLink 메모리에 저장해 줘”라고 부탁하면 여기에 보입니다.{{end}}</p>{{if .Query}}<p class="links"><a href="/home/memory{{if .Scope}}?agent={{.Scope}}{{end}}">모두 보기</a></p>{{else if not .Agents}}<p class="links"><a href="/home/agents">에이전트 추가</a></p>{{end}}{{end}}
<p class="links">{{if .Cursor}}<a href="/home/memory?agent={{.Scope}}&amp;q={{.Query}}">처음으로</a> {{end}}{{if .Next}}<a href="/home/memory?agent={{.Scope}}&amp;q={{.Query}}&amp;cursor={{.Next}}">다음 쪽</a>{{end}}</p>
{{if and .Recent .ScopeAgent}}{{if .ScopeAgent.Items}}<details><summary>이 에이전트의 메모리 모두 지우기</summary><p>지우면 되돌릴 수 없고 에이전트도 더 볼 수 없습니다.</p><form method="post" action="/home/memory/clear"><input type="hidden" name="agent" value="{{.Scope}}"><button class="danger-button">이 에이전트의 메모리 모두 지우기</button></form></details>{{end}}{{end}}</section>{{end}}</main></div></html>{{end}}
`
