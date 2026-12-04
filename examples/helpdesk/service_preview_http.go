package helpdesk

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

type ServicePreview struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) ServicePreview(authentication *sessionauth.Runtime) (*ServicePreview, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: service preview requires application and authentication")
	}
	if !authentication.CookiesApplyTo(ServicePreviewPath) || !authentication.AllowsNext(ServicePreviewPath) {
		return nil, errors.New("helpdesk: service preview requires matching cookie paths and an allowed login destination")
	}
	return &ServicePreview{app: a, auth: authentication}, nil
}
func (page *ServicePreview) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:service-preview-page", Method: http.MethodGet, Path: ServicePreviewPath, Handler: page.auth.Require(ViewTicket, page.get)}}
}
func (page *ServicePreview) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	input, diagnostics, err := page.app.queries.servicePreview.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() {
		return ticketEditorText(http.StatusBadRequest)
	}
	result, err := page.app.readServicePreview(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	rows := make([]servicePreviewRowView, 0, len(result.tickets.Rows))
	for _, row := range result.tickets.Rows {
		day, wall, elapsed, due, start, adjusted, finish, slack := "Not set", "Not set", "Not set", "Not set", "Not set", "Not set", "Not set", "Not set"
		if row.day != nil {
			day = row.day.String()
		}
		if row.clock != nil {
			wall = row.clock.String()
		}
		if row.elapsed != nil {
			elapsed = row.elapsed.String()
		}
		if row.due != nil {
			due = temporal.Format(*row.due)
		}
		if value, ok := row.start.Get(); ok {
			start = temporal.Format(value)
		}
		if value, ok := row.adjusted.Get(); ok {
			adjusted = temporal.Format(value)
		}
		if value, ok := row.finish.Get(); ok {
			finish = temporal.Format(value)
		}
		if value, ok := row.slack.Get(); ok {
			slack = value.String()
		}
		dueDate, dueClock, _ := strings.Cut(due, "T")
		startDate, startClock, _ := strings.Cut(start, "T")
		adjustedDate, adjustedClock, _ := strings.Cut(adjusted, "T")
		finishDate, finishClock, _ := strings.Cut(finish, "T")
		value := servicePreviewRowView{
			ID:            strconv.FormatInt(row.id, 10),
			Subject:       ticketEditorDisplay(row.subject),
			Day:           day,
			Clock:         wall,
			Elapsed:       elapsed,
			Due:           due,
			Start:         start,
			Adjusted:      adjusted,
			Finish:        finish,
			Slack:         slack,
			DueDate:       dueDate,
			DueClock:      dueClock,
			StartDate:     startDate,
			StartClock:    startClock,
			AdjustedDate:  adjustedDate,
			AdjustedClock: adjustedClock,
			FinishDate:    finishDate,
			FinishClock:   finishClock,
		}
		rows = append(rows, value)
	}
	minimum := ""
	if input.minimum != nil {
		minimum = temporal.Format(*input.minimum)
	}
	link := func(number int, withMinimum bool) string {
		values := url.Values{"p": {strconv.Itoa(number)}, "shift": {input.shift.String()}}
		if withMinimum && input.minimum != nil {
			values.Set("min_start", minimum)
		}
		return ServicePreviewPath + "?" + values.Encode()
	}
	previous, next := "", ""
	if input.page > 1 {
		previous = link(input.page-1, true)
	}
	if input.page < servicePreviewMaximumPage && int64(input.page*servicePreviewPageSize) < result.tickets.Total {
		next = link(input.page+1, true)
	}
	values := servicePreviewView{
		Category:     ticketEditorDisplay(result.category.Name),
		Rows:         rows,
		Total:        strconv.FormatInt(result.tickets.Total, 10),
		Page:         strconv.FormatInt(int64(input.page), 10),
		Shift:        input.shift.String(),
		Minimum:      minimum,
		HasMinimum:   input.minimum != nil,
		ClearMinimum: link(1, false),
		Previous:     previous,
		Next:         next,
	}
	return renderHelpdeskPage(request, standardPageBytes, servicePreviewPageComponent(values))
}

type servicePreviewRowView struct {
	ID            string
	Subject       string
	Day           string
	Clock         string
	Elapsed       string
	Due           string
	Start         string
	Adjusted      string
	Finish        string
	Slack         string
	DueDate       string
	DueClock      string
	StartDate     string
	StartClock    string
	AdjustedDate  string
	AdjustedClock string
	FinishDate    string
	FinishClock   string
}

type servicePreviewView struct {
	Category     string
	Rows         []servicePreviewRowView
	Total        string
	Page         string
	Shift        string
	Minimum      string
	HasMinimum   bool
	ClearMinimum string
	Previous     string
	Next         string
}
