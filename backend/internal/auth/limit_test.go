package auth_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/lucasmarujo/FastApply/backend/internal/auth"
)

const unknownSession = sessionsPath + "/01a275da-ccea-77a1-a09b-000000000000"

func TestAccountPastTheLimitWaitsAndOthersDoNot(t *testing.T) {
	// Four reads, because two logins from the same address already take four reads of that address.
	api := newAPI(t, auth.Limits{Reads: 4, Writes: 2})
	first, second := api.browser(t), api.browser(t)
	first.login(maria)
	second.login(joao)

	for want := 3; want >= 0; want-- {
		response := first.wantStatus(http.StatusOK, http.MethodGet, accountPath)
		if got := response.Header.Get("RateLimit-Remaining"); got != strconv.Itoa(want) {
			t.Fatalf("RateLimit-Remaining = %q, want %d", got, want)
		}
	}
	refused := first.do(http.MethodGet, accountPath)
	wantProblem(t, refused, http.StatusTooManyRequests, "muitos_pedidos")
	if wait, err := strconv.Atoi(refused.Header.Get("Retry-After")); err != nil || wait < 1 || wait > 60 {
		t.Errorf("Retry-After = %q", refused.Header.Get("Retry-After"))
	}

	second.wantStatus(http.StatusOK, http.MethodGet, accountPath)
}

func TestEndingSessionsCountsPerSessionAndLeavingIsAlwaysPossible(t *testing.T) {
	api := newAPI(t, auth.Limits{Reads: 4, Writes: 2})
	stolen, owner := api.browser(t), api.browser(t)
	stolen.login(maria)
	owner.login(maria)

	stolen.wantStatus(http.StatusNotFound, http.MethodDelete, unknownSession)
	stolen.wantStatus(http.StatusNotFound, http.MethodDelete, unknownSession)
	wantProblem(t, stolen.do(http.MethodDelete, unknownSession), http.StatusTooManyRequests, "muitos_pedidos")

	// The same account in another browser still ends sessions, and the limited one still leaves.
	owner.wantStatus(http.StatusNotFound, http.MethodDelete, unknownSession)
	stolen.wantStatus(http.StatusNoContent, http.MethodPost, logoutPath)
}

func TestUnknownCookiesAreRefusedBeforeTheDatabase(t *testing.T) {
	api := newAPI(t, auth.Limits{Reads: 4, Writes: 2})
	const loop, other = "203.0.113.7", "203.0.113.8"
	ask := func(ip string) *http.Response {
		return api.browser(t).do(http.MethodGet, accountPath, "X-Forwarded-For", ip, "Cookie", "fa_sessao=unknown")
	}
	for range 4 {
		wantProblem(t, ask(loop), http.StatusUnauthorized, "sem_sessao")
	}
	refused := ask(loop)
	wantProblem(t, refused, http.StatusTooManyRequests, "muitos_pedidos")
	if refused.Header.Get("Retry-After") == "" {
		t.Error("no Retry-After")
	}
	wantProblem(t, ask(other), http.StatusUnauthorized, "sem_sessao")
}
