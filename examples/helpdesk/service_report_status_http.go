package helpdesk

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

type ServiceReportStatus struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) ServiceReportStatus(authentication *sessionauth.Runtime) (*ServiceReportStatus, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: report status requires application and authentication")
	}
	if !authentication.CookiesApplyTo(ServiceReportStatusPath) || !authentication.AllowsNext(ServiceReportStatusPath) {
		return nil, errors.New("helpdesk: report status requires matching cookie paths and an allowed login destination")
	}
	return &ServiceReportStatus{app: a, auth: authentication}, nil
}

func (page *ServiceReportStatus) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:service-report-status-page", Method: http.MethodGet, Path: ServiceReportStatusPath,
		Handler: page.auth.Require(ViewServiceReport, page.get)}}
}

func (page *ServiceReportStatus) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	allowed, err := page.auth.Authorized(request.Context(), actor, ViewTicket)
	if err != nil {
		return web.Response{}, err
	}
	if !allowed {
		return ticketEditorText(http.StatusForbidden)
	}
	input, diagnostics, err := page.app.queries.reportStatus.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() {
		return ticketEditorText(http.StatusBadRequest)
	}
	result, err := page.app.readServiceReportStatus(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	rows := make([]serviceReportStatusRowView, 0, len(result.reports.Rows))
	for _, row := range result.reports.Rows {
		matched, _ := row.matched.Get()
		value := serviceReportStatusRowView{
			ID:           strconv.FormatInt(row.id, 10),
			Ticket:       strconv.FormatInt(row.ticketID, 10),
			Summary:      row.summary,
			Completed:    row.completed,
			TicketClosed: *row.ticketClosed,
			Matched:      matched,
		}
		rows = append(rows, value)
	}
	previous, next := "", ""
	link := func(number int) string {
		return ServiceReportStatusPath + "?p=" + strconv.Itoa(number) + "&comparison=" + input.comparison
	}
	if input.page > 1 {
		previous = link(input.page - 1)
	}
	if input.page < serviceReportStatusMaximumPage && int64(input.page*serviceReportStatusPageSize) < result.reports.Total {
		next = link(input.page + 1)
	}
	values := serviceReportStatusView{
		Category:            ticketEditorDisplay(result.category.Name),
		Rows:                rows,
		Total:               strconv.FormatInt(result.reports.Total, 10),
		Page:                strconv.FormatInt(int64(input.page), 10),
		ComparisonAll:       input.comparison == "all",
		ComparisonSame:      input.comparison == "same",
		ComparisonDifferent: input.comparison == "different",
		Previous:            previous,
		Next:                next,
	}
	return renderHelpdeskPage(request, standardPageBytes, serviceReportStatusPageComponent(values))
}

type serviceReportStatusRowView struct {
	ID           string
	Ticket       string
	Summary      string
	Completed    bool
	TicketClosed bool
	Matched      bool
}

type serviceReportStatusView struct {
	Category            string
	Rows                []serviceReportStatusRowView
	Total               string
	Page                string
	ComparisonAll       bool
	ComparisonSame      bool
	ComparisonDifferent bool
	Previous            string
	Next                string
}
