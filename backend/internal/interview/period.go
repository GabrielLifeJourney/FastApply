package interview

import (
	"net/http"
	"time"

	"github.com/lucasmarujo/FastApply/backend/internal/database/queries"
	"github.com/lucasmarujo/FastApply/backend/internal/problem"
	"github.com/lucasmarujo/FastApply/backend/internal/request"
)

const (
	defaultLimit = 100
	longestDays  = 366
)

func (i *Interviews) inPeriod(w http.ResponseWriter, r *http.Request, accountID string) {
	query, ok := request.ParseQuery(w, r)
	if !ok {
		return
	}
	since, sinceOK := query.Millis("de")
	until, untilOK := query.Millis("ate")
	if sinceOK && untilOK {
		switch length := time.Duration(until-since) * time.Millisecond; {
		case length <= 0:
			query.Wrong = append(query.Wrong, problem.Field{Name: "ate", Message: "Use um instante depois de de."})
		case length > longestDays*24*time.Hour:
			query.Wrong = append(query.Wrong, problem.Field{Name: "ate", Message: "O período vai até 366 dias."})
		}
	}
	includeCancelled := query.Bool("incluirCanceladas")
	page := query.Number("pagina", 1, request.MaxPage)
	limit := query.Number("limite", defaultLimit, request.MaxLimit)
	if len(query.Wrong) > 0 {
		request.Refuse(w, query.Wrong...)
		return
	}

	ctx := r.Context()
	earliest := time.UnixMilli(since).Add(-maxMinutes * time.Minute)
	total, err := i.queries.CountInterviewsInPeriod(ctx, queries.CountInterviewsInPeriodParams{
		AccountID:        accountID,
		Until:            time.UnixMilli(until),
		EarliestStart:    earliest,
		Since:            time.UnixMilli(since),
		IncludeCancelled: includeCancelled,
	})
	if err != nil {
		i.fail(w, r, err)
		return
	}
	rows, err := i.queries.ListInterviewsInPeriod(ctx, queries.ListInterviewsInPeriodParams{
		AccountID:        accountID,
		Until:            time.UnixMilli(until),
		EarliestStart:    earliest,
		Since:            time.UnixMilli(since),
		IncludeCancelled: includeCancelled,
		Skipped:          int32((page - 1) * limit),
		PageSize:         int32(limit),
	})
	if err != nil {
		i.fail(w, r, err)
		return
	}
	items := make([]response, len(rows))
	for n, row := range rows {
		items[n] = toResponse(queries.FindInterviewRow(row))
	}
	request.WriteJSON(w, http.StatusOK, request.NewPage(items, page, limit, total))
}
