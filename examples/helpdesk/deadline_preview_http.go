package helpdesk

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

type DeadlinePreview struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) DeadlinePreview(authentication *sessionauth.Runtime) (*DeadlinePreview, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: deadline preview requires application and authentication")
	}
	if !authentication.CookiesApplyTo(DeadlinePreviewPath) || !authentication.AllowsNext(DeadlinePreviewPath) {
		return nil, errors.New("helpdesk: deadline preview requires matching cookie paths and an allowed login destination")
	}
	return &DeadlinePreview{app: a, auth: authentication}, nil
}

func (page *DeadlinePreview) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:deadline-preview-page", Method: http.MethodGet, Path: DeadlinePreviewPath, Handler: page.auth.Require(ViewTicket, page.get)}}
}

func (page *DeadlinePreview) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	// The entry page asks for an explicit reference time. It performs no model
	// lookup or temporal query until the submitted parameters are valid.
	if request.HTTP().URL.RawQuery == "" {
		return page.render(request, nil)
	}
	input, diagnostics, err := page.app.queries.deadlinePreview.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() {
		return ticketEditorText(http.StatusBadRequest)
	}
	result, err := page.app.readDeadlinePreview(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	return page.render(request, &result)
}

func (page *DeadlinePreview) render(request *web.Request, result *deadlinePreviewPage) (web.Response, error) {
	var rows []deadlinePreviewRowView
	category, asOf, minimum, previous, next, clear := "", "", "", "", "", ""
	input := deadlinePreviewQuery{page: 1}
	total := int64(0)
	if result != nil {
		input = result.query
		category, asOf, total = ticketEditorDisplay(result.category.Name), temporal.Format(input.asOf), result.tickets.Total
		if input.minimum != nil {
			minimum = input.minimum.String()
		}
		for _, row := range result.tickets.Rows {
			original, adjusted, remaining := "Not set", "Not set", "Not set"
			if row.original != nil {
				original = temporal.Format(*row.original)
			}
			if value, present := row.adjusted.Get(); present {
				adjusted = temporal.Format(value)
			}
			if value, present := row.remaining.Get(); present {
				remaining = value.String()
			}
			value := deadlinePreviewRowView{
				ID:        strconv.FormatInt(row.id, 10),
				Subject:   ticketEditorDisplay(row.subject),
				Original:  original,
				Adjusted:  adjusted,
				Remaining: remaining,
			}
			rows = append(rows, value)
		}
		link := func(number int, withMinimum bool) string {
			values := url.Values{"p": {strconv.Itoa(number)}, "as_of": {asOf}, "shift": {input.shift.String()}}
			if withMinimum && input.minimum != nil {
				values.Set("min_remaining", minimum)
			}
			return DeadlinePreviewPath + "?" + values.Encode()
		}
		clear = link(1, false)
		if input.page > 1 {
			previous = link(input.page-1, true)
		}
		if input.page < deadlinePreviewMaximumPage && int64(input.page*deadlinePreviewPageSize) < total {
			next = link(input.page+1, true)
		}
	}
	values := deadlinePreviewView{
		HasPreview:   result != nil,
		Category:     category,
		Rows:         rows,
		AsOf:         asOf,
		Shift:        input.shift.String(),
		Minimum:      minimum,
		HasMinimum:   input.minimum != nil,
		ClearMinimum: clear,
		Total:        strconv.FormatInt(total, 10),
		Page:         strconv.FormatInt(int64(input.page), 10),
		Previous:     previous,
		Next:         next,
	}
	return renderHelpdeskPage(request, standardPageBytes, deadlinePreviewPageComponent(values))
}

type deadlinePreviewRowView struct {
	ID        string
	Subject   string
	Original  string
	Adjusted  string
	Remaining string
}

type deadlinePreviewView struct {
	HasPreview   bool
	Category     string
	Rows         []deadlinePreviewRowView
	AsOf         string
	Shift        string
	Minimum      string
	HasMinimum   bool
	ClearMinimum string
	Total        string
	Page         string
	Previous     string
	Next         string
}
