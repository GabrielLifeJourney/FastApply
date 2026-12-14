// Package auth logs people in through Discord and keeps their sessions.
package auth

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lucasmarujo/FastApply/backend/internal/database/queries"
	"github.com/lucasmarujo/FastApply/backend/internal/discord"
	"github.com/lucasmarujo/FastApply/backend/internal/servidor"
)

const CallbackPath = "/v1/auth/discord/retorno"

// Provider confirms who a person is. Identify only returns a Person for members of the community.
type Provider interface {
	AuthorizeURL(state string) string
	Identify(ctx context.Context, code string) (discord.Person, error)
}

type Auth struct {
	provider Provider
	pool     *pgxpool.Pool
	queries  *queries.Queries
	portal   *url.URL
	cookies  cookieJar
	log      *slog.Logger
}

// New receives the API address as the browser sees it, and where to send people after the login.
func New(provider Provider, pool *pgxpool.Pool, publicURL, portal *url.URL, log *slog.Logger) *Auth {
	return &Auth{
		provider: provider,
		pool:     pool,
		queries:  queries.New(pool),
		portal:   portal,
		cookies:  cookieJar{secure: publicURL.Scheme == "https"},
		log:      log,
	}
}

func (a *Auth) Routes() []servidor.Route {
	return []servidor.Route{
		{Pattern: "GET /v1/auth/discord", Handler: noStore(http.HandlerFunc(a.start))},
		{Pattern: "GET " + CallbackPath, Handler: noStore(http.HandlerFunc(a.callback))},
		{Pattern: "GET /v1/conta", Handler: a.requireSession(a.account)},
	}
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
