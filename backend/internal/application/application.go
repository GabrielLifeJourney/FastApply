// Package application stores each person's job applications.
package application

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lucasmarujo/FastApply/backend/internal/database/queries"
	"github.com/lucasmarujo/FastApply/backend/internal/problem"
	"github.com/lucasmarujo/FastApply/backend/internal/servidor"
)

const path = "/v1/applications"

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// refusal is an answer for the person, and not a failure of the API.
type refusal struct {
	status int
	code   problem.Code
	detail string
}

func (r refusal) Error() string { return r.detail }

var (
	errNotFound      = refusal{http.StatusNotFound, problem.NotFound, "Esta candidatura não existe."}
	errStageNotFound = refusal{http.StatusNotFound, problem.NotFound, "Esta mudança de etapa não existe."}
	errKeyReused     = refusal{http.StatusConflict, problem.Conflict, "Este código de envio já foi usado em outra candidatura."}
	errStale         = refusal{http.StatusConflict, problem.Conflict, "Esta candidatura mudou depois que você abriu. Recarregue para ver como ela está."}
	errFirstStage    = refusal{http.StatusConflict, problem.Conflict, "A primeira etapa não pode ser desfeita."}
	errNotLastStage  = refusal{http.StatusConflict, problem.Conflict, "Só a última mudança de etapa pode ser desfeita."}
)

// Guard only lets a request through with a live session, and says whose it is.
type Guard func(next func(w http.ResponseWriter, r *http.Request, accountID string)) http.Handler

type Applications struct {
	pool    *pgxpool.Pool
	queries *queries.Queries
	guard   Guard
	log     *slog.Logger
}

func New(pool *pgxpool.Pool, guard Guard, log *slog.Logger) *Applications {
	return &Applications{pool: pool, queries: queries.New(pool), guard: guard, log: log}
}

func (a *Applications) Routes() []servidor.Route {
	return []servidor.Route{
		{Pattern: "GET " + path, Handler: a.guard(a.list)},
		{Pattern: "POST " + path, Handler: a.guard(a.create)},
		{Pattern: "GET " + path + "/{id}", Handler: a.guard(a.show)},
		{Pattern: "PATCH " + path + "/{id}/stage", Handler: a.guard(a.changeStage)},
		{Pattern: "DELETE " + path + "/{id}/stages/{em}", Handler: a.guard(a.undoStage)},
		{Pattern: "PATCH " + path + "/{id}/notes", Handler: a.guard(a.writeNotes)},
		{Pattern: "PATCH " + path + "/{id}/archive", Handler: a.guard(a.archive)},
	}
}

type response struct {
	ID       string  `json:"id"`
	Company  string  `json:"empresa"`
	Role     string  `json:"cargo"`
	Platform string  `json:"plataforma"`
	Stage    string  `json:"etapa"`
	History  []stage `json:"historico"`
	Notes    string  `json:"notas"`
	Archived bool    `json:"arquivada"`
	SentAt   int64   `json:"enviadaEm"`
	// UpdatedAt also tells a stale screen from a current one.
	UpdatedAt int64 `json:"atualizadaEm"`

	// Nothing fills these in yet: they wait for the robot.
	Fit      *int     `json:"aderencia"`
	Salary   *string  `json:"salario"`
	Keywords []string `json:"palavras"`
	ByRobot  bool     `json:"peloRobo"`
}

type stage struct {
	Name string `json:"etapa"`
	At   int64  `json:"em"`
}

func toResponse(row queries.FindApplicationRow) response {
	history := make([]stage, len(row.Stages))
	for i := range history {
		history[i] = stage{row.Stages[i], row.Entered[i].UnixMilli()}
	}
	return response{
		ID:        row.ID,
		Company:   row.Company,
		Role:      row.Role,
		Platform:  row.Platform,
		Stage:     history[len(history)-1].Name,
		History:   history,
		Notes:     row.Notes,
		Archived:  row.Archived,
		SentAt:    row.SentAt.UnixMilli(),
		UpdatedAt: row.UpdatedAt.UnixMilli(),
		Keywords:  []string{},
	}
}

type page struct {
	Items      []response `json:"dados"`
	Number     int        `json:"pagina"`
	Limit      int        `json:"limite"`
	Count      int        `json:"quantidade"`
	Total      int64      `json:"total"`
	TotalPages int64      `json:"totalPaginas"`
}

func (a *Applications) list(w http.ResponseWriter, r *http.Request, accountID string) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		refuseRequest(w)
		return
	}
	f, wrong := readFilter(query)
	if len(wrong) > 0 {
		refuseRequest(w, wrong...)
		return
	}
	total, err := a.queries.CountApplications(r.Context(), queries.CountApplicationsParams{
		AccountID:       accountID,
		IncludeArchived: f.includeArchived,
		Platform:        f.platform,
		Search:          f.search,
		Stage:           f.stage,
	})
	if err != nil {
		a.fail(w, r, err)
		return
	}
	rows, err := a.queries.ListApplications(r.Context(), queries.ListApplicationsParams{
		AccountID:       accountID,
		IncludeArchived: f.includeArchived,
		Platform:        f.platform,
		Search:          f.search,
		Stage:           f.stage,
		Skipped:         int32((f.page - 1) * f.limit),
		PageSize:        int32(f.limit),
	})
	if err != nil {
		a.fail(w, r, err)
		return
	}
	items := make([]response, len(rows))
	for i, row := range rows {
		items[i] = toResponse(queries.FindApplicationRow(row))
	}
	writeJSON(w, http.StatusOK, page{
		Items:      items,
		Number:     f.page,
		Limit:      f.limit,
		Count:      len(items),
		Total:      total,
		TotalPages: (total + int64(f.limit) - 1) / int64(f.limit),
	})
}

func (a *Applications) show(w http.ResponseWriter, r *http.Request, accountID string) {
	row, err := find(r.Context(), a.queries, r.PathValue("id"), accountID)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toResponse(row))
}

// find gives the same answer for an unknown, malformed or someone else's id.
func find(ctx context.Context, q *queries.Queries, id, accountID string) (queries.FindApplicationRow, error) {
	if !uuidPattern.MatchString(id) {
		return queries.FindApplicationRow{}, errNotFound
	}
	row, err := q.FindApplication(ctx, queries.FindApplicationParams{ID: id, AccountID: accountID})
	if errors.Is(err, pgx.ErrNoRows) {
		return row, errNotFound
	}
	return row, err
}

func (a *Applications) create(w http.ResponseWriter, r *http.Request, accountID string) {
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	key := r.Header.Get(keyHeader)
	if !keyPattern.MatchString(key) {
		refuseRequest(w, problem.Field{Name: keyHeader, Message: "Envie um código único por envio, de 1 a 200 caracteres, sem espaço nem acento."})
		return
	}
	input, wrong := readNew(body)
	if len(wrong) > 0 {
		refuseFields(w, wrong)
		return
	}
	row, created, err := a.save(r.Context(), accountID, key, input)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, toResponse(row))
}

// save returns the application that already has this key, if there is one, instead of creating another.
func (a *Applications) save(ctx context.Context, accountID, key string, input newApplication) (row queries.FindApplicationRow, created bool, err error) {
	err = pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := a.queries.WithTx(tx)
		sentAt := now()
		id, err := q.CreateApplication(ctx, queries.CreateApplicationParams{
			AccountID:      accountID,
			IdempotencyKey: key,
			Company:        input.company,
			Role:           input.role,
			Platform:       input.platform,
			SearchText:     searchable(input.company + " " + input.role),
			SentAt:         sentAt,
		})
		switch {
		case err == nil:
			created = true
			err = q.AddStage(ctx, queries.AddStageParams{ApplicationID: id, Position: 1, Stage: firstStage, EnteredAt: sentAt})
		case errors.Is(err, pgx.ErrNoRows):
			id, err = q.FindApplicationByKey(ctx, queries.FindApplicationByKeyParams{AccountID: accountID, IdempotencyKey: key})
		}
		if err != nil {
			return err
		}
		if row, err = find(ctx, q, id, accountID); err != nil {
			return err
		}
		if (newApplication{row.Company, row.Role, row.Platform}) != input {
			return errKeyReused
		}
		return nil
	})
	return row, created, err
}

// now has the precision of the dates in the contract, so what the client sends back matches what is stored.
func now() time.Time {
	return time.Now().Truncate(time.Millisecond)
}

func (a *Applications) fail(w http.ResponseWriter, r *http.Request, err error) {
	if refused, ok := errors.AsType[refusal](err); ok {
		problem.Write(w, refused.status, refused.code, refused.detail)
		return
	}
	a.log.ErrorContext(r.Context(), "o pedido falhou", "erro", err.Error())
	problem.Write(w, http.StatusInternalServerError, problem.Internal, "Algo deu errado. Tente de novo em instantes.")
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
