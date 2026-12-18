package auth

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/lucasmarujo/FastApply/backend/internal/database/queries"
	"github.com/lucasmarujo/FastApply/backend/internal/problem"
)

// requestWindow is the period each limit counts over.
const requestWindow = time.Minute

// Limits says how many requests per minute each account, or each origin without a session, may make.
type Limits struct {
	// Reads counts GET and HEAD.
	Reads int
	// Writes counts every other method.
	Writes int
}

// DefaultLimits leave room for a person clicking fast, not for a loop gone wrong.
var DefaultLimits = Limits{Reads: 120, Writes: 30}

// requests counts requests per key in fixed one-minute windows, in the memory of this process.
type requests struct {
	now func() time.Time

	mu        sync.Mutex
	windows   map[string]*window
	nextSweep time.Time
}

type window struct {
	start time.Time
	count int
}

// verdict is what the limit says about one request.
type verdict struct {
	allowed   bool
	limit     int
	remaining int
	reset     time.Duration
}

func newRequests(now func() time.Time) *requests {
	return &requests{now: now, windows: map[string]*window{}}
}

// take counts one request for key and says whether it fits in the limit.
func (q *requests) take(key string, limit int) verdict {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	q.sweep(now)
	found := q.windows[key]
	if found == nil || now.Sub(found.start) >= requestWindow {
		found = &window{start: now}
		q.windows[key] = found
	}
	reset := found.start.Add(requestWindow).Sub(now)
	if found.count >= limit {
		return verdict{limit: limit, reset: reset}
	}
	found.count++
	return verdict{allowed: true, limit: limit, remaining: limit - found.count, reset: reset}
}

// peek says what take would, without counting anything.
func (q *requests) peek(key string, limit int) verdict {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	found := q.windows[key]
	if found == nil || now.Sub(found.start) >= requestWindow {
		return verdict{allowed: true, limit: limit, remaining: limit, reset: requestWindow}
	}
	return verdict{
		allowed:   found.count < limit,
		limit:     limit,
		remaining: max(0, limit-found.count),
		reset:     found.start.Add(requestWindow).Sub(now),
	}
}

// sweep keeps the map from growing forever.
func (q *requests) sweep(now time.Time) {
	if now.Before(q.nextSweep) {
		return
	}
	q.nextSweep = now.Add(requestWindow)
	for key, found := range q.windows {
		if now.Sub(found.start) >= requestWindow {
			delete(q.windows, key)
		}
	}
}

func isRead(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}

// limitRequests counts the request under who, split into reads and writes, and refuses it past the limit.
func (a *Auth) limitRequests(w http.ResponseWriter, r *http.Request, who string) bool {
	kind, limit := ":escrita", a.limits.Writes
	if isRead(r) {
		kind, limit = ":leitura", a.limits.Reads
	}
	return answerLimit(w, a.requests.take(who+kind, limit))
}

// answerLimit tells the caller how much is left, and refuses the request when nothing is.
func answerLimit(w http.ResponseWriter, v verdict) bool {
	seconds := strconv.Itoa(int(math.Ceil(v.reset.Seconds())))
	w.Header().Set("RateLimit-Limit", strconv.Itoa(v.limit))
	w.Header().Set("RateLimit-Remaining", strconv.Itoa(v.remaining))
	w.Header().Set("RateLimit-Reset", seconds)
	if v.allowed {
		return true
	}
	w.Header().Set("Retry-After", seconds)
	problem.Write(w, http.StatusTooManyRequests, problem.TooManyRequests, "Muitos pedidos seguidos. Espere um pouco e tente de novo.")
	return false
}

// limitAccount is the limit of almost every route: what the whole account asks for.
func (a *Auth) limitAccount(w http.ResponseWriter, r *http.Request, session queries.FindSessionRow) bool {
	return a.limitRequests(w, r, "conta:"+session.AccountID)
}

// limitEnding counts per session, so that neither a loop in the account nor a stolen cookie
// in another browser keeps the person from ending sessions.
func (a *Auth) limitEnding(w http.ResponseWriter, r *http.Request, session queries.FindSessionRow) bool {
	return a.limitRequests(w, r, "encerrar:"+session.SessionID)
}

// noLimit is for leaving: the session ends with it, so nobody can repeat the request.
func noLimit(http.ResponseWriter, *http.Request, queries.FindSessionRow) bool {
	return true
}

func (a *Auth) unknownSessionKey(r *http.Request) string {
	return "desconhecida:" + a.origin(r).String()
}

// mayLookUpSession refuses, before the database, an origin that keeps sending cookies of sessions that do not exist.
// Only those count, so people sharing an address do not use up each other's limit by working normally.
func (a *Auth) mayLookUpSession(w http.ResponseWriter, r *http.Request) bool {
	v := a.requests.peek(a.unknownSessionKey(r), a.limits.Reads)
	return v.allowed || answerLimit(w, v)
}

func (a *Auth) countUnknownSession(r *http.Request) {
	a.requests.take(a.unknownSessionKey(r), a.limits.Reads)
}

// limitOrigin limits a route without a session by where the request comes from.
func (a *Auth) limitOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.limitRequests(w, r, "origem:"+a.origin(r).String()) {
			next.ServeHTTP(w, r)
		}
	})
}
