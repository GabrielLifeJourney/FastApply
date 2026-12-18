package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/lucasmarujo/FastApply/backend/api/apitest"
)

func newClockedRequests() (*requests, *clock) {
	c := &clock{time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)}
	return newRequests(func() time.Time { return c.now }), c
}

func takeTimes(q *requests, key string, limit, times int) (last verdict) {
	for range times {
		last = q.take(key, limit)
	}
	return last
}

func TestRequestsFitTheLimitThenWaitForTheNextMinute(t *testing.T) {
	q, clock := newClockedRequests()
	last := takeTimes(q, "conta:a:leitura", 3, 3)
	if !last.allowed || last.remaining != 0 || last.limit != 3 {
		t.Fatalf("third request = %+v", last)
	}

	clock.advance(20 * time.Second)
	refused := q.take("conta:a:leitura", 3)
	if refused.allowed || refused.reset != 40*time.Second {
		t.Fatalf("fourth request = %+v", refused)
	}

	clock.advance(40*time.Second - time.Nanosecond)
	if q.take("conta:a:leitura", 3).allowed {
		t.Error("released before the minute ended")
	}
	clock.advance(time.Nanosecond)
	if v := q.take("conta:a:leitura", 3); !v.allowed || v.remaining != 2 {
		t.Errorf("after the minute = %+v", v)
	}
}

func TestEachKeyHasItsOwnCount(t *testing.T) {
	q, _ := newClockedRequests()
	takeTimes(q, "conta:a:escrita", 2, 5)
	for _, key := range []string{"conta:a:leitura", "conta:b:escrita"} {
		if !q.take(key, 2).allowed {
			t.Errorf("%s is limited by another key", key)
		}
	}
}

func TestPeekDoesNotCount(t *testing.T) {
	q, clock := newClockedRequests()
	for range 5 {
		if v := q.peek("a", 2); !v.allowed || v.remaining != 2 {
			t.Fatalf("peek = %+v", v)
		}
	}
	takeTimes(q, "a", 2, 2)
	if v := q.peek("a", 2); v.allowed || v.reset != time.Minute {
		t.Errorf("full window = %+v", v)
	}
	clock.advance(time.Minute)
	if !q.peek("a", 2).allowed {
		t.Error("still refused after the minute")
	}
}

func TestOldWindowsAreForgotten(t *testing.T) {
	q, clock := newClockedRequests()
	for i := range 1000 {
		q.take("origem:"+strconv.Itoa(i), 10)
	}
	clock.advance(2 * time.Minute)
	q.take("origem:new", 10)
	if len(q.windows) != 1 {
		t.Errorf("%d windows kept, want 1", len(q.windows))
	}
}

func TestLimitedRouteAnswersWithTheContractHeaders(t *testing.T) {
	q, _ := newClockedRequests()
	a := &Auth{requests: q, limits: Limits{Reads: 2, Writes: 1}}
	served := 0
	handler := a.limitOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served++
		w.WriteHeader(http.StatusNoContent)
	}))
	call := func(method, ip string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/v1/auth/discord", nil)
		r.RemoteAddr = ip + ":4000"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}

	if w := call(http.MethodGet, "203.0.113.1"); w.Code != http.StatusNoContent || w.Header().Get("RateLimit-Remaining") != "1" || w.Header().Get("RateLimit-Limit") != "2" {
		t.Fatalf("first read = %d %v", w.Code, w.Header())
	}
	call(http.MethodGet, "203.0.113.1")
	refused := call(http.MethodGet, "203.0.113.1")
	if refused.Code != http.StatusTooManyRequests || refused.Header().Get("Retry-After") != "60" {
		t.Fatalf("third read = %d %v", refused.Code, refused.Header())
	}
	var body struct {
		Codigo string `json:"codigo"`
	}
	if err := json.Unmarshal(refused.Body.Bytes(), &body); err != nil || body.Codigo != "muitos_pedidos" {
		t.Errorf("body = %s", refused.Body)
	}
	if served != 2 {
		t.Errorf("handler ran %d times, want 2", served)
	}

	if w := call(http.MethodPost, "203.0.113.1"); w.Code != http.StatusNoContent {
		t.Errorf("a write is limited by the reads: %d", w.Code)
	}
	if w := call(http.MethodGet, "203.0.113.2"); w.Code != http.StatusNoContent {
		t.Errorf("another address is limited: %d", w.Code)
	}
}

func TestContractDocumentsTheNewCode(t *testing.T) {
	spec := apitest.Load(t)
	if spec.Components.Responses["MuitosPedidos"] == nil {
		t.Fatal("the contract has no MuitosPedidos answer")
	}
}
