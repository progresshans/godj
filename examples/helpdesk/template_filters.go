package helpdesk

import (
	"context"
	"embed"
	"errors"

	"github.com/progresshans/godj/templates"
)

//go:embed editor_templates/*.html
var pageTemplates embed.FS

// Each page compiles the same template directory with its own render limits.
func newPageTemplates(limits templates.Limits) (*templates.Engine, error) {
	tickets := templates.Library{
		Name: "helpdesk.tickets",
		Filters: []templates.Filter{
			{Name: "open_percent", Apply: openPercentFilter},
			{Name: "ticket_priority", Apply: ticketPriorityFilter},
		},
	}
	return templates.New(pageTemplates, templates.Config{
		Root: "editor_templates", Limits: limits, Libraries: []templates.Library{tickets},
	})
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
