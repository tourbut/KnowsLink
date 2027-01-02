// Google login verifies OIDC codes and binds one-use browser attempts to existing member sessions.
package relay

import (
	"context"
	"crypto/hmac"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const googleIssuer = "https://accounts.google.com"
const googleCookie = "__Host-kl_google"

type GoogleLogin struct {
	config   oauth2.Config
	verifier *oidc.IDTokenVerifier
	client   *http.Client
}

type googleAttempt struct {
	Nonce, Verifier, CurrentHash, Member string
	Connection                           string
	Remote                               string
	Receipt, Friends                     bool
	Back                                 string `json:",omitempty"` // the screen a re-check was asked from (returnTo)
	Created, Exp                         time.Time
}

// ConfigureGoogle leaves login disabled when all values are absent; partial or unsafe settings fail closed.
func ConfigureGoogle(ctx context.Context, clientID, secret, redirect string) (*GoogleLogin, error) {
	if clientID == "" && secret == "" && redirect == "" {
		return nil, nil
	}
	u, err := url.Parse(redirect)
	if clientID == "" || secret == "" || err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "/auth/google/callback" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("Google login requires client ID, client secret and an HTTPS /auth/google/callback redirect URL")
	}
	client := &http.Client{Timeout: 5 * time.Second}
	ctx = oidc.ClientContext(ctx, client)
	provider, err := oidc.NewProvider(ctx, googleIssuer)
	if err != nil {
		return nil, errors.New("Google discovery unavailable")
	}
	return &GoogleLogin{
		config:   oauth2.Config{ClientID: clientID, ClientSecret: secret, RedirectURL: redirect, Endpoint: provider.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "email"}},
		verifier: provider.VerifierContext(context.WithoutCancel(ctx), &oidc.Config{ClientID: clientID, SupportedSigningAlgs: []string{oidc.RS256}}),
		client:   client,
	}, nil
}

func googleAttemptCookie(w http.ResponseWriter, value string, maxAge int) {
	// Only this temporary cookie is Lax so Google's top-level GET can return. Session cookie stays Strict.
	http.SetCookie(w, &http.Cookie{Name: googleCookie, Value: value, Path: "/", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func (s *Service) googleFailure(w http.ResponseWriter, status int, problem string) {
	render(w, status, "start", s.startView(problem))
}

// googleStopped is googleFailure for a login that belongs to an attempt: a remote connection request outlives a cancelled
// or failed login, so the page leads back to its consent screen instead of dropping the person on the landing page.
// A failed re-check leads back to the screen that asked for it: the person is still signed in there.
func (s *Service) googleStopped(w http.ResponseWriter, a *googleAttempt, status int, problem string) {
	if a != nil && a.Back != "" && a.Connection == "" && a.Remote == "" {
		if status != 403 { // 403 names the account to use instead
			problem = "로그인을 다시 확인하지 못했습니다. 바뀐 것은 없습니다. 다시 확인하거나 하던 화면으로 돌아가세요."
		}
		render(w, status, "refusal", map[string]any{"Title": "Google 로그인", "Problem": problem, "Back": a.Back, "Next": a.Back, "Return": true, "Reauth": true})
		return
	}
	if a == nil || a.Remote == "" {
		s.googleFailure(w, status, problem)
		return
	}
	render(w, status, "refusal", map[string]any{"Title": "Google 로그인", "Problem": problem, "Consent": "/remote/consent/" + a.Remote, "Back": "/", "Here": "/remote/consent/" + a.Remote})
}

func (s *Service) googleStart(w http.ResponseWriter, r *http.Request, reauth bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		s.googleFailure(w, 422, "로그인 요청을 읽지 못해 로그인을 시작하지 못했습니다. 화면을 다시 연 뒤 다시 시작하세요.")
		return
	}
	if s.Google == nil {
		s.googleFailure(w, 503, "Google 로그인이 아직 설정되지 않았습니다. 잠시 뒤 다시 시도하세요.")
		return
	}
	state := randomToken()
	signedOut := false // the re-check's own sign-in is gone, not a connection
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, _, sessionErr := s.memberHit(w, st, r, now)
		if reauth && (sessionErr != nil || st.Members[id].Issuer != googleIssuer) {
			signedOut = true
			return nil, fault("invalid_auth")
		}
		a := &googleAttempt{Nonce: randomToken(), Verifier: oauth2.GenerateVerifier(), CurrentHash: hashToken(readCookie(r, sessionCookie)), Created: now, Exp: now.Add(codeTTL)}
		a.Receipt, a.Friends = readReceiptDraft(r, now).Member != "", nameNext(r) == "friends"
		if reauth {
			a.Member, a.Back = id, returnTo(r)
		}
		if connection := r.FormValue("connection"); connection != "" {
			c := st.Connections[connection]
			if c == nil || !c.Device || !now.Before(c.Exp) || (c.State != "requested" && c.State != "prepared") {
				return nil, fault("invalid_auth")
			}
			if c.Owner != "" {
				if sessionErr != nil || st.Members[id].Owner != c.Owner || st.Members[id].Issuer != googleIssuer {
					return nil, fault("invalid_auth")
				}
				a.Member = id
			}
			a.Connection = connection
		}
		if remote := r.FormValue("remote"); remote != "" {
			pending := st.remote().Attempts[remote]
			if pending == nil || !now.Before(pending.Exp) {
				return nil, fault("remote_expired")
			}
			if a.Connection != "" {
				return nil, fault("invalid_auth")
			}
			if pending.Owner != "" {
				if sessionErr != nil || st.Members[id].Owner != pending.Owner || st.Members[id].Issuer != googleIssuer {
					return nil, fault("remote_account")
				}
				a.Member = id
			}
			a.Remote = remote
		}
		if st.GoogleAttempts == nil {
			st.GoogleAttempts = map[string]*googleAttempt{}
		}
		delete(st.GoogleAttempts, hashToken(readCookie(r, googleCookie)))
		st.GoogleAttempts[hashToken(state)] = a
		return a, nil
	})
	if err != nil {
		s.googleStartFailed(w, r, signedOut, err)
		return
	}
	a := value.(*googleAttempt)
	googleAttemptCookie(w, state, int(codeTTL/time.Second))
	// An explicit account selection/consent plus a fresh nonce-bound ID token re-verifies identity, not the Google password.
	redirect := s.Google.config.AuthCodeURL(state, oidc.Nonce(a.Nonce), oauth2.S256ChallengeOption(a.Verifier), oauth2.SetAuthURLParam("prompt", "select_account consent"))
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

// googleStartFailed says why the login did not start and what to do next. An expired, used, missing or another
// account's device connection is one invalid_auth with one text, so the page never tells them apart. The request
// budget is spent and refused with its retry time in boundedHTTP before googleStart runs.
func (s *Service) googleStartFailed(w http.ResponseWriter, r *http.Request, signedOut bool, err error) {
	status, remote := statusFor(err), r.FormValue("remote")
	switch {
	case err.Error() == "remote_expired" || err.Error() == "remote_account":
		consentRefused(w, remote, 401, err)
	case err.Error() == "invalid_auth" && signedOut:
		s.googleFailure(w, status, "로그인이 끝났거나 Google 계정 로그인이 아니어서 다시 확인하지 못했습니다. 바뀐 것은 없습니다. 다시 로그인하세요.")
	case err.Error() == "invalid_auth":
		s.googleFailure(w, status, "이 기기 연결은 기한이 지났거나 이미 쓰였거나 지금 로그인과 맞지 않아 로그인을 시작하지 못했습니다. 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.")
	case status == 503 && r.FormValue("connection") != "":
		s.googleFailure(w, status, connectUnavailable)
	case status == 503:
		s.googleStopped(w, &googleAttempt{Remote: remote}, status, "지금 서버가 응답하지 못해 로그인을 시작하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시도하세요.")
	default:
		s.googleFailure(w, status, "로그인을 시작하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시작하세요.")
	}
}

func (st *State) consumeGoogleAttempt(state, cookie string, now time.Time) (*googleAttempt, error) {
	if len(state) != 43 || !hmac.Equal([]byte(state), []byte(cookie)) {
		return nil, fault("invalid_auth")
	}
	a := st.GoogleAttempts[hashToken(state)]
	delete(st.GoogleAttempts, hashToken(state))
	if a == nil || !now.Before(a.Exp) {
		return nil, fault("invalid_auth")
	}
	return a, nil
}

func (g *GoogleLogin) verify(ctx context.Context, raw string, a *googleAttempt) (subject, email string, err error) {
	token, err := g.verifier.Verify(ctx, raw)
	if err != nil {
		return "", "", fault("invalid_auth")
	}
	var claims struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	now := time.Now()
	if token.Claims(&claims) != nil || !claims.Verified || token.Subject == "" || len(token.Subject) > 255 || token.Nonce != a.Nonce ||
		token.IssuedAt.Before(a.Created.Add(-time.Minute)) || token.IssuedAt.After(now.Add(time.Minute)) || !now.Before(token.IssuedAt.Add(reauthWindow)) {
		return "", "", fault("invalid_auth")
	}
	email, valid := NormalizeEmail(claims.Email)
	if !valid {
		return "", "", fault("invalid_auth")
	}
	return token.Subject, email, nil
}

func (s *Service) googleCallback(w http.ResponseWriter, r *http.Request) {
	if s.Google == nil {
		s.googleFailure(w, 503, "Google 로그인이 아직 설정되지 않았습니다. 잠시 뒤 다시 시도하세요.")
		return
	}
	ended := false // the remote connection request this login was for is gone
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		// Return refusal as a value so consumption commits even for expiry/cancellation.
		a, _ := st.consumeGoogleAttempt(r.URL.Query().Get("state"), readCookie(r, googleCookie), now)
		if a != nil && a.Remote != "" {
			pending := st.remote().Attempts[a.Remote]
			ended = pending == nil || !now.Before(pending.Exp)
		}
		return a, nil
	})
	googleAttemptCookie(w, "", -1)
	if err != nil {
		s.googleFailure(w, 503, "지금 서버가 응답하지 못해 로그인을 처리할 수 없습니다. 잠시 뒤 다시 시작하세요. 앱을 연결하던 중이었다면 앱이 보여 준 연결 링크를 다시 여세요.")
		return
	}
	a := value.(*googleAttempt)
	if ended {
		consentRefused(w, a.Remote, 401, fault("remote_expired"))
		return
	}
	if a == nil || r.URL.Query().Get("error") != "" || r.URL.Query().Get("code") == "" {
		s.googleStopped(w, a, 401, "Google 로그인이 취소되었거나 요청이 만료되었습니다. 로그인되지 않았습니다. 다시 시작하세요.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
	defer cancel()
	ctx = oidc.ClientContext(ctx, s.Google.client)
	exchanged, err := s.Google.config.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(a.Verifier))
	if err != nil {
		s.googleStopped(w, a, 401, "Google 인증에 실패했습니다. 다시 시작하세요.")
		return
	}
	raw, _ := exchanged.Extra("id_token").(string)
	subject, email, err := s.Google.verify(ctx, raw, a)
	if err != nil {
		s.googleStopped(w, a, 401, "Google 신원을 확인하지 못했습니다. 다시 시작하세요.")
		return
	}
	value, err = s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		return st.finishGoogleLogin(a, subject, email, now), nil
	})
	if err != nil {
		problem := "로그인을 완료하지 못했습니다. 다시 시작하세요."
		if a.Connection != "" || a.Remote != "" {
			problem = connectUnavailable
		}
		s.googleStopped(w, a, 503, problem)
		return
	}
	result := value.(verifyResult)
	if problem, retry := connectFailure(a, result.Problem); problem != "" {
		view := map[string]any{"Title": "Google 로그인", "Problem": problem, "Back": "/", "Here": "/"}
		if retry {
			view["Retry"] = a.Connection
		}
		render(w, 403, "refusal", view)
		return
	}
	if a.Remote != "" && result.Problem == "expired" { // it ended while Google answered
		consentRefused(w, a.Remote, 403, fault("remote_expired"))
		return
	}
	if result.Problem != "" {
		s.googleStopped(w, a, 403, signInRefusal(a, result))
		return
	}
	setCookie(w, sessionCookie, result.Session, int(sessionAbsolute/time.Second))
	// This page goes on by itself: a navigation it starts is same-site and sends the Strict session, which a redirect
	// chain from Google may not. The button stays for a browser that does not refresh.
	next := "/home"
	if a.Friends {
		next = "/home/friends"
	}
	if a.Receipt {
		next = "/home/receipts"
	}
	notice := "신원을 확인했습니다. 계속해서 연결을 확인하세요."
	if a.Back != "" {
		next, notice = a.Back, "신원을 확인했습니다. 하던 화면으로 돌아갑니다."
	}
	if a.Connection != "" {
		next = "/connect/" + a.Connection
	}
	if a.Remote != "" {
		next = "/remote/consent/" + a.Remote
	}
	render(w, 200, "google-complete", map[string]any{"Title": "Google 로그인 확인 완료", "Notice": notice, "Next": next, "Refresh": next, "Return": a.Back != ""})
}

// connectFailure names why a Google login for a client connection failed (W-02) and whether choosing another account
// can help. It never says which account started the connection or whether one exists.
func connectFailure(a *googleAttempt, problem string) (string, bool) {
	if a.Connection == "" {
		return "", false
	}
	switch problem {
	case "invalid_auth":
		return "이 연결은 다른 Google 계정으로 시작됐습니다. 처음 고른 Google 계정으로 다시 선택하세요.", true
	case "capacity":
		return "이 Google 계정은 아직 KnowsLink 회원이 아니며 지금은 새 가입을 받지 않습니다. 이미 쓰고 있는 Google 계정으로 다시 선택하세요.", true
	case "expired":
		return "로그인 시간이 지났습니다. 시작한 앱에서 연결 링크를 다시 여세요.", false
	}
	return "", false
}

// signInRefusals says, for each way a login can come back (web sign-in, re-check with or without a screen to return to,
// remote or device connection) and each refusal it can meet there, that cause alone and a next step the page
// googleStopped draws for it can take. Each text
// speaks of the person's own account and session only: the other-account text reads the same for a member and a
// stranger, and none names another member, an e-mail, the seats left or an internal name. Values connectFailure or
// consentRefused answer first are not here.
var signInRefusals = map[string]string{
	"web expired":           "Google이 답하는 사이에 로그인 시간이 지나 로그인되지 않았습니다. 다시 시작하세요.",
	"web capacity":          "이 Google 계정은 아직 KnowsLink 회원이 아니며 지금은 새 가입을 받지 않아 로그인되지 않았습니다. 이미 쓰고 있는 Google 계정으로 다시 로그인하세요.",
	"web inactive":          "이 Google 계정은 KnowsLink 사용이 중지되어 로그인되지 않았습니다. 다른 Google 계정으로 다시 로그인하세요.",
	"reauth expired":        "Google이 답하는 사이에 확인 시간이 지나 로그인을 다시 확인하지 못했습니다. 바뀐 것은 없습니다. 다시 확인하세요.",
	"reauth other":          "고른 Google 계정이 지금 로그인한 계정과 달라 로그인을 다시 확인하지 못했습니다. 바뀐 것은 없습니다. 다시 확인하면서 지금 로그인한 Google 계정을 고르세요.",
	"reauth ended":          "Google이 답하는 사이에 이 브라우저의 로그인이 끝나 다시 확인하지 못했습니다. 바뀐 것은 없습니다. 하던 화면으로 돌아가 다시 로그인하세요.",
	"reauth inactive":       "이 계정은 KnowsLink 사용이 중지되어 로그인을 다시 확인하지 못했습니다. 하던 화면으로 돌아가 다른 Google 계정으로 로그인하세요.",
	"recheck expired":       "Google이 답하는 사이에 확인 시간이 지나 로그인을 다시 확인하지 못했습니다. 바뀐 것은 없습니다. Google로 다시 로그인하세요.",
	"recheck other":         "고른 Google 계정이 지금 로그인한 계정과 달라 로그인을 다시 확인하지 못했습니다. 지금 로그인은 그대로입니다. 다시 확인하려면 Google로 다시 로그인하면서 지금 로그인한 Google 계정을 고르세요.",
	"recheck ended":         "Google이 답하는 사이에 이 브라우저의 로그인이 끝나 다시 확인하지 못했습니다. 바뀐 것은 없습니다. Google로 다시 로그인하세요.",
	"recheck inactive":      "이 계정은 KnowsLink 사용이 중지되어 로그인을 다시 확인하지 못했습니다. 다른 Google 계정으로 로그인하세요.",
	"remote invalid_auth":   "이 연결은 다른 Google 계정으로 시작되어 이어 가지 못했습니다. 연결 화면을 다시 열고 처음 고른 Google 계정을 고르세요.",
	"remote capacity":       "이 Google 계정은 아직 KnowsLink 회원이 아니며 지금은 새 가입을 받지 않아 연결을 이어 가지 못했습니다. 연결 화면을 다시 열고 이미 쓰고 있는 Google 계정을 고르세요.",
	"remote inactive":       "이 Google 계정은 KnowsLink 사용이 중지되어 연결을 이어 가지 못했습니다. 연결 화면을 다시 열고 다른 Google 계정을 고르세요.",
	"remote ended":          "Google이 답하는 사이에 이 브라우저의 로그인이 끝나 연결을 이어 가지 못했습니다. 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.",
	"remote inactive_bound": signInStoppedBound,
	"device inactive":       "이 Google 계정은 KnowsLink 사용이 중지되어 연결을 이어 가지 못했습니다. 앱이 보여 준 연결 링크를 다시 열고 다른 Google 계정을 고르세요.",
	"device ended":          "Google이 답하는 사이에 이 브라우저의 로그인이 끝나 연결을 이어 가지 못했습니다. 같은 Google 계정으로 다시 로그인한 뒤 앱이 보여 준 연결 링크를 다시 여세요.",
	"device inactive_bound": signInStoppedBound,
}

const (
	// signInStoppedBound: the account this connection is bound to was stopped while Google answered; only a new one helps.
	signInStoppedBound = "이 계정은 KnowsLink 사용이 중지되어 연결을 이어 가지 못했습니다. 다른 Google 계정으로 쓰려면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."
	// signInRefused answers a refusal no row names, without guessing its cause.
	signInRefused = "Google 로그인을 마치지 못했습니다. 바뀐 것은 없습니다. 처음부터 다시 시작하세요."
)

// signInRefusal picks the signInRefusals row for the attempt's way and the refusal finishGoogleLogin returned.
func signInRefusal(a *googleAttempt, r verifyResult) string {
	way := "web"
	switch {
	case a.Remote != "":
		way = "remote"
	case a.Connection != "":
		way = "device"
	case a.Member != "" && a.Back != "":
		way = "reauth"
	case a.Member != "": // a re-check sent without next lands on the start page, which offers only a new sign-in
		way = "recheck"
	}
	problem := r.Problem
	switch {
	case problem == "identity_mismatch" && r.Ended:
		problem = "ended"
	case problem == "identity_mismatch":
		problem = "other"
	case problem == "inactive" && a.Member != "" && (a.Remote != "" || a.Connection != ""):
		problem = "inactive_bound"
	}
	if text, ok := signInRefusals[way+" "+problem]; ok {
		return text
	}
	return signInRefused
}

// finishGoogleLogin binds a verified identity before browser consent; a different account cannot replace that binding.
func (st *State) finishGoogleLogin(a *googleAttempt, subject, email string, now time.Time) verifyResult {
	if !now.Before(a.Exp) {
		return verifyResult{Problem: "expired"}
	}
	if a.Connection != "" {
		c := st.Connections[a.Connection]
		if c == nil || !c.Device || !now.Before(c.Exp) || (c.State != "requested" && c.State != "prepared") {
			return verifyResult{Problem: "expired"}
		}
		// A competing account cannot bind an already claimed browser request or gain a session through it.
		if c.Owner != "" {
			m := st.Members[st.Identities[googleIssuer+"|"+subject]]
			if m == nil || m.Owner != c.Owner {
				return verifyResult{Problem: "invalid_auth"}
			}
		}
	}
	if a.Remote != "" {
		pending := st.remote().Attempts[a.Remote]
		if pending == nil || !now.Before(pending.Exp) {
			return verifyResult{Problem: "expired"}
		}
		if pending.Owner != "" {
			m := st.Members[st.Identities[googleIssuer+"|"+subject]]
			if m == nil || m.Owner != pending.Owner {
				return verifyResult{Problem: "invalid_auth"}
			}
		}
	}
	result := st.signIn(googleIssuer, subject, email, a.CurrentHash, a.Member, now)
	if result.Problem == "" {
		owner := st.Members[st.Identities[googleIssuer+"|"+subject]].Owner
		if a.Connection != "" {
			c := st.Connections[a.Connection]
			c.Owner, c.State = owner, "prepared"
		}
		if a.Remote != "" {
			st.remote().Attempts[a.Remote].Owner = owner
		}
	}
	return result
}
