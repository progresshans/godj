package helpdesk

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

type LabelUsage struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) LabelUsage(authentication *sessionauth.Runtime) (*LabelUsage, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: label usage requires application and authentication")
	}
	if !authentication.CookiesApplyTo(LabelUsagePath) || !authentication.AllowsNext(LabelUsagePath) {
		return nil, errors.New("helpdesk: label usage requires matching cookie paths and an allowed login destination")
	}
	return &LabelUsage{app: a, auth: authentication}, nil
}
func (page *LabelUsage) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:label-usage-page", Method: http.MethodGet, Path: LabelUsagePath, Handler: page.auth.Require(ViewLabel, page.get)}}
}
func (page *LabelUsage) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	allowed, err := page.auth.Authorized(request.Context(), actor, ViewTicket)
	if err != nil {
		return web.Response{}, err
	}
	if !allowed {
		return ticketEditorText(http.StatusForbidden)
	}
	input, diagnostics, err := page.app.queries.labelUsage.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() {
		return ticketEditorText(http.StatusBadRequest)
	}
	result, err := page.app.readLabelUsage(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	rows := make([]labelUsageRowView, 0, len(result.labels.Rows))
	for _, row := range result.labels.Rows {
		cost, adjusted, effort, elapsed, adjustedElapsed := "Not set", "Not set", "Not set", "Not set", "Not set"
		if value, present := row.cost.Get(); present {
			cost = value.String()
		}
		if value, present := row.adjusted.Get(); present {
			adjusted = value.String()
		}
		if value, present := row.effort.Get(); present {
			effort = strconv.FormatFloat(value, 'g', -1, 64)
		}
		if value, present := row.elapsed.Get(); present {
			elapsed = value.String()
		}
		if value, present := row.adjustedElapsed.Get(); present {
			adjustedElapsed = value.String()
		}
		value := labelUsageRowView{
			ID:              strconv.FormatInt(row.id, 10),
			Name:            row.name,
			Total:           strconv.FormatInt(row.total, 10),
			Open:            strconv.FormatInt(row.open, 10),
			Closed:          strconv.FormatInt(row.total-row.open, 10),
			Cost:            cost,
			Adjusted:        adjusted,
			Effort:          effort,
			Elapsed:         elapsed,
			AdjustedElapsed: adjustedElapsed,
		}
		rows = append(rows, value)
	}
	previous, next := "", ""
	link := func(number int) string {
		return LabelUsagePath + "?p=" + strconv.Itoa(number) + "&usage=" + input.usage + "&factor=" + url.QueryEscape(input.factor.String()) + "&delta=" + url.QueryEscape(input.delta.String()) + "&elapsed_factor=" + url.QueryEscape(input.elapsedFactor.String()) + "&elapsed_divisor=" + url.QueryEscape(input.elapsedDivisor.String())
	}
	if result.hasPreviousPage() {
		previous = link(input.page - 1)
	}
	if result.hasNextPage() {
		next = link(input.page + 1)
	}
	values := labelUsageView{
		Category:       ticketEditorDisplay(result.category.Name),
		Rows:           rows,
		Total:          strconv.FormatInt(result.labels.Total, 10),
		Page:           strconv.FormatInt(int64(input.page), 10),
		UsageAll:       input.usage == "all",
		UsageUsed:      input.usage == "used",
		UsageUnused:    input.usage == "unused",
		Previous:       previous,
		Next:           next,
		Factor:         input.factor.String(),
		Delta:          input.delta.String(),
		ElapsedFactor:  input.elapsedFactor.String(),
		ElapsedDivisor: input.elapsedDivisor.String(),
	}
	return renderHelpdeskPage(request, standardPageBytes, labelUsagePageComponent(values))
}

type labelUsageRowView struct {
	ID              string
	Name            string
	Total           string
	Open            string
	Closed          string
	Cost            string
	Adjusted        string
	Effort          string
	Elapsed         string
	AdjustedElapsed string
}

type labelUsageView struct {
	Category       string
	Rows           []labelUsageRowView
	Total          string
	Page           string
	UsageAll       bool
	UsageUsed      bool
	UsageUnused    bool
	Previous       string
	Next           string
	Factor         string
	Delta          string
	ElapsedFactor  string
	ElapsedDivisor string
}
