package auth

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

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
	v := a.requests.take(who+kind, limit)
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

// limitOrigin limits a route without a session by where the request comes from.
func (a *Auth) limitOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.limitRequests(w, r, "origem:"+a.origin(r).String()) {
			next.ServeHTTP(w, r)
		}
	})
}
