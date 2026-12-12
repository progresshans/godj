package helpdesk

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/progresshans/godj/auth"

	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

// TicketSummary owns a read-only HTML page over its application's category.
// Construction performs no I/O and requires no write permission or audit sink.
type TicketSummary struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) TicketSummary(authentication *sessionauth.Runtime) (*TicketSummary, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: ticket summary requires application and authentication")
	}
	if !authentication.CookiesApplyTo(TicketSummaryPath) || !authentication.AllowsNext(TicketSummaryPath) {
		return nil, errors.New("helpdesk: ticket summary requires matching cookie paths and an allowed login destination")
	}
	return &TicketSummary{app: a, auth: authentication}, nil
}

func (summary *TicketSummary) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:ticket-summary-page", Method: http.MethodGet, Path: TicketSummaryPath, Handler: summary.auth.Require(ViewTicket, summary.get)}}
}

func (summary *TicketSummary) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	input, diagnostics, err := summary.app.queries.summary.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() {
		return ticketEditorText(http.StatusBadRequest)
	}
	page, err := summary.app.readTicketSummary(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	view := ticketSummaryView{
		Category: ticketEditorDisplay(page.category.Name), Page: strconv.Itoa(input.page),
		TotalGroups: strconv.FormatInt(page.groups.Total, 10), MinOpen: strconv.FormatInt(input.minimumOpen, 10),
		MinOpenBasisPoints: strconv.FormatInt(input.minimumOpenBasisPoints, 10),
	}
	for _, row := range page.groups.Rows {
		item := ticketSummaryRowView{
			Priority: ticketSummaryPriorityLabel(row.priority), RaiseTo: ticketSummaryPriorityLabel(&row.raiseTo),
			WouldChange: row.priority == nil || *row.priority != row.raiseTo,
			Total:       strconv.FormatInt(row.total, 10), Open: strconv.FormatInt(row.open, 10), Closed: strconv.FormatInt(row.closed, 10),
			OpenBasisPoints: strconv.FormatInt(row.openBasisPoints, 10), OpenRate: ticketSummaryOpenRateLabel(row.openBasisPoints),
			Cost: "Not set", Effort: "Not set", Elapsed: "Not set",
		}
		if row.openBasisPoints < 0 || row.openBasisPoints > 10000 {
			return web.Response{}, errors.New("helpdesk: invalid summary open rate")
		}
		if value, ok := row.cost.Get(); ok {
			item.Cost = value.String()
		}
		if value, ok := row.effort.Get(); ok {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return web.Response{}, errors.New("helpdesk: summary effort is not finite")
			}
			item.Effort = strconv.FormatFloat(value, 'g', -1, 64)
		}
		if value, ok := row.elapsed.Get(); ok {
			item.Elapsed = value.String()
		}
		view.Rows = append(view.Rows, item)
	}
	pageURL := func(number int) string {
		return TicketSummaryPath + "?p=" + strconv.Itoa(number) + "&min_open=" + view.MinOpen + "&min_open_basis_points=" + view.MinOpenBasisPoints
	}
	if input.page > 1 {
		view.Previous = pageURL(input.page - 1)
	}
	if input.page < ticketSummaryMaximumPage && int64(input.page*ticketSummaryPageSize) < page.groups.Total {
		view.Next = pageURL(input.page + 1)
	}
	return renderHelpdeskPage(request, standardPageBytes, ticketSummaryPageComponent(view))
}

type ticketSummaryView struct {
	Category, Page, TotalGroups, MinOpen, MinOpenBasisPoints, Previous, Next string
	Rows                                                                     []ticketSummaryRowView
}

type ticketSummaryRowView struct {
	Priority, RaiseTo, Total, Open, Closed, OpenBasisPoints, OpenRate, Cost, Effort, Elapsed string
	WouldChange                                                                              bool
}
