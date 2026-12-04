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

type CostPreview struct {
	app  *Application
	auth *sessionauth.Runtime
}

func (a *Application) CostPreview(authentication *sessionauth.Runtime) (*CostPreview, error) {
	if a == nil || interfaceNil(a.backend) || authentication == nil {
		return nil, errors.New("helpdesk: cost preview requires application and authentication")
	}
	if !authentication.CookiesApplyTo(CostPreviewPath) || !authentication.AllowsNext(CostPreviewPath) {
		return nil, errors.New("helpdesk: cost preview requires matching cookie paths and an allowed login destination")
	}
	return &CostPreview{app: a, auth: authentication}, nil
}
func (page *CostPreview) Routes() []web.Route {
	return []web.Route{{Name: "helpdesk:cost-preview-page", Method: http.MethodGet, Path: CostPreviewPath, Handler: page.auth.Require(ViewTicket, page.get)}}
}
func (page *CostPreview) get(request *web.Request, actor auth.Principal) (web.Response, error) {
	input, diagnostics, err := page.app.queries.costPreview.Parse(request.HTTP().URL.RawQuery)
	if err != nil {
		return web.Response{}, err
	}
	if !diagnostics.Empty() {
		return ticketEditorText(http.StatusBadRequest)
	}
	result, err := page.app.readCostPreview(request.Context(), actor, input)
	if err != nil {
		return ticketEditorOperationError(err)
	}
	rows := make([]costPreviewRowView, 0, len(result.tickets.Rows))
	for _, row := range result.tickets.Rows {
		original, adjusted := "Not set", "Not set"
		if row.original != nil {
			original = row.original.String()
		}
		if value, present := row.adjusted.Get(); present {
			adjusted = value.String()
		}
		value := costPreviewRowView{
			ID:       strconv.FormatInt(row.id, 10),
			Subject:  ticketEditorDisplay(row.subject),
			Original: original,
			Adjusted: adjusted,
		}
		rows = append(rows, value)
	}
	minimum := ""
	if input.minimum != nil {
		minimum = input.minimum.String()
	}
	link := func(number int, withMinimum bool) string {
		values := url.Values{"p": {strconv.Itoa(number)}, "factor": {input.factor.String()}, "delta": {input.delta.String()}}
		if withMinimum && input.minimum != nil {
			values.Set("min_cost", minimum)
		}
		return CostPreviewPath + "?" + values.Encode()
	}
	previous, next := "", ""
	if input.page > 1 {
		previous = link(input.page-1, true)
	}
	if input.page < costPreviewMaximumPage && int64(input.page*costPreviewPageSize) < result.tickets.Total {
		next = link(input.page+1, true)
	}
	values := costPreviewView{
		Category:     ticketEditorDisplay(result.category.Name),
		Rows:         rows,
		Total:        strconv.FormatInt(result.tickets.Total, 10),
		Page:         strconv.FormatInt(int64(input.page), 10),
		Factor:       input.factor.String(),
		Delta:        input.delta.String(),
		Minimum:      minimum,
		HasMinimum:   input.minimum != nil,
		ClearMinimum: link(1, false),
		Previous:     previous,
		Next:         next,
	}
	return renderHelpdeskPage(request, standardPageBytes, costPreviewPageComponent(values))
}

type costPreviewRowView struct {
	ID       string
	Subject  string
	Original string
	Adjusted string
}

type costPreviewView struct {
	Category     string
	Rows         []costPreviewRowView
	Total        string
	Page         string
	Factor       string
	Delta        string
	Minimum      string
	HasMinimum   bool
	ClearMinimum string
	Previous     string
	Next         string
}
