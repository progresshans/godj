package helpdesk

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

type DeadlineCalendar struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) DeadlineCalendar(authentication *sessionauth.Runtime) (*DeadlineCalendar, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: deadline calendar requires application and authentication")
	}
	if !authentication.CookiesApplyTo(DeadlineCalendarPath) || !authentication.AllowsNext(DeadlineCalendarPath) {
		return nil, errors.New("helpdesk: deadline calendar requires matching cookie paths and an allowed login destination")
	}
	return &DeadlineCalendar{app: a, auth: authentication}, nil
}

func (page *DeadlineCalendar) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:deadline-calendar-page", Method: http.MethodGet, Path: DeadlineCalendarPath, Handler: page.auth.Require(ViewTicket, page.get)}}
}

func (page *DeadlineCalendar) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	if request.HTTP().URL.RawQuery == "" {
		return page.render(request, nil)
	}
	input, diagnostics, err := page.app.queries.deadlineCalendar.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() || !input.validRange() {
		return ticketEditorText(http.StatusBadRequest)
	}
	result, err := page.app.readDeadlineCalendar(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	return page.render(request, &result)
}

func (page *DeadlineCalendar) render(request *web.Request, result *deadlineCalendarPage) (web.Response, error) {
	var rows []deadlineCalendarRowView
	category, asOf, from, until, previous, next, clear := "", "", "", "", "", "", ""
	input := deadlineCalendarQuery{page: 1, period: "day", zone: timezone.UTC()}
	total := int64(0)
	if result != nil {
		input = result.query
		category, asOf, total = ticketEditorDisplay(result.category.Name), temporal.Format(input.asOf), result.groups.Total
		if input.from != nil {
			from = input.from.String()
		}
		if input.until != nil {
			until = input.until.String()
		}
		for _, row := range result.groups.Rows {
			key, date, first, last := "unset", "Not set", "Not set", "Not set"
			if value, present := row.start.Get(); present {
				key, date = value.String(), value.String()
			}
			if value, present := row.first.Get(); present {
				first = temporal.Format(value)
			}
			if value, present := row.last.Get(); present {
				last = temporal.Format(value)
			}
			value := deadlineCalendarRowView{
				Key:     key,
				Start:   date,
				Total:   strconv.FormatInt(row.total, 10),
				Open:    strconv.FormatInt(row.open, 10),
				Overdue: strconv.FormatInt(row.overdue, 10),
				First:   first,
				Last:    last,
			}
			rows = append(rows, value)
		}
		link := func(number int, withRange bool) string {
			values := url.Values{"p": {strconv.Itoa(number)}, "as_of": {asOf}, "period": {input.period}, "time_zone": {input.zone.Name()}}
			if withRange && input.from != nil {
				values.Set("from_date", from)
			}
			if withRange && input.until != nil {
				values.Set("until_date", until)
			}
			return DeadlineCalendarPath + "?" + values.Encode()
		}
		clear = link(1, false)
		if input.page > 1 {
			previous = link(input.page-1, true)
		}
		if input.page < deadlineCalendarMaximumPage && int64(input.page*deadlineCalendarPageSize) < total {
			next = link(input.page+1, true)
		}
	}
	periods := make([]deadlineCalendarOptionView, 0, 5)
	labels := map[string]string{"day": "Day", "week": "Week (Monday)", "month": "Month", "quarter": "Quarter", "year": "Year"}
	for _, period := range deadlineCalendarPeriods() {
		option := deadlineCalendarOptionView{
			Value:    period,
			Label:    labels[period],
			Selected: input.period == period,
		}
		periods = append(periods, option)
	}
	values := deadlineCalendarView{
		HasCalendar:     result != nil,
		Category:        category,
		Rows:            rows,
		AsOf:            asOf,
		From:            from,
		Until:           until,
		Period:          input.period,
		Periods:         periods,
		TimeZone:        input.zone.Name(),
		ZoneNameMaximum: strconv.FormatInt(timezone.MaximumNameBytes, 10),
		HasFrom:         input.from != nil,
		HasUntil:        input.until != nil,
		HasRange:        input.from != nil || input.until != nil,
		ClearRange:      clear,
		Total:           strconv.FormatInt(total, 10),
		Page:            strconv.FormatInt(int64(input.page), 10),
		Previous:        previous,
		Next:            next,
	}
	return renderHelpdeskPage(request, standardPageBytes, deadlineCalendarPageComponent(values))
}

type deadlineCalendarRowView struct {
	Key     string
	Start   string
	Total   string
	Open    string
	Overdue string
	First   string
	Last    string
}

type deadlineCalendarOptionView struct {
	Value    string
	Label    string
	Selected bool
}

type deadlineCalendarView struct {
	HasCalendar     bool
	Category        string
	Rows            []deadlineCalendarRowView
	AsOf            string
	From            string
	Until           string
	Period          string
	Periods         []deadlineCalendarOptionView
	TimeZone        string
	ZoneNameMaximum string
	HasFrom         bool
	HasUntil        bool
	HasRange        bool
	ClearRange      string
	Total           string
	Page            string
	Previous        string
	Next            string
}
