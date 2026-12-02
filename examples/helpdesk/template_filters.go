package helpdesk

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"strconv"
	"sync"

	"github.com/progresshans/godj/templates"
)

//go:embed editor_templates/*.html
var pageTemplateFiles embed.FS

// Page construction can run concurrently. Each application retains only the
// successfully compiled templates for its two render profiles.
type pageEngines struct {
	standard pageEngine
	editor   pageEngine
}

type pageEngine struct {
	source   fs.FS
	limits   templates.Limits
	mu       sync.Mutex
	compiled *templates.Engine
}

func newPageEngines(source fs.FS) *pageEngines {
	return &pageEngines{
		standard: pageEngine{source: source},
		editor: pageEngine{source: source, limits: templates.Limits{
			MaxLoopItems: 20_000, MaxOutputBytes: TicketEditorMaxResponseBytes,
		}},
	}
}

func (p *pageEngine) load() (*templates.Engine, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.compiled != nil {
		return p.compiled, nil
	}
	tickets := templates.Library{
		Name: "helpdesk.tickets",
		Filters: []templates.Filter{
			{Name: "open_percent", Apply: openPercentFilter},
			{Name: "ticket_priority", Apply: ticketPriorityFilter},
		},
		Tags: []templates.SimpleTag{{
			Name: "ticket_summary_url",
			Parameters: []templates.TagParameter{
				{Name: "page"}, {Name: "min_open", KeywordOnly: true}, {Name: "min_open_basis_points", KeywordOnly: true},
			},
			Apply: ticketSummaryURL,
		}},
	}
	engine, err := templates.New(p.source, templates.Config{
		Root: "editor_templates", Limits: p.limits, Libraries: []templates.Library{tickets},
	})
	if err != nil {
		return nil, err
	}
	p.compiled = engine
	return engine, nil
}

func openPercentFilter(_ context.Context, value templates.Value, _ ...templates.Value) (templates.Value, error) {
	points, ok := value.AsInteger()
	if !ok || points < 0 || points > 10000 {
		return templates.Value{}, errors.New("expected basis points between 0 and 10000")
	}
	return templates.String(ticketSummaryOpenRateLabel(points)), nil
}

func ticketPriorityFilter(_ context.Context, value templates.Value, _ ...templates.Value) (templates.Value, error) {
	if value.IsNull() {
		return templates.String(ticketSummaryPriorityLabel(nil)), nil
	}
	priority, ok := value.AsInteger()
	if !ok {
		return templates.Value{}, errors.New("expected an integer or null priority")
	}
	return templates.String(ticketSummaryPriorityLabel(&priority)), nil
}

func ticketSummaryURL(_ context.Context, args templates.Value) (templates.Value, error) {
	page, _ := args.Member("page")
	if page.IsNull() {
		return templates.Null(), nil
	}
	number, validPage := page.AsInteger()
	openValue, _ := args.Member("min_open")
	minOpen, validOpen := openValue.AsInteger()
	rateValue, _ := args.Member("min_open_basis_points")
	minRate, validRate := rateValue.AsInteger()
	if !validPage || number < 1 || number > ticketSummaryMaximumPage || !validOpen || minOpen < 0 || !validRate || minRate < 0 || minRate > 10000 {
		return templates.Value{}, errors.New("invalid ticket summary pagination arguments")
	}
	link := TicketSummaryPath + "?p=" + strconv.FormatInt(number, 10) + "&min_open=" + strconv.FormatInt(minOpen, 10) + "&min_open_basis_points=" + strconv.FormatInt(minRate, 10)
	return templates.String(link), nil
}
