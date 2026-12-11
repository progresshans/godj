package helpdesk

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
)

func TestHelpdeskPageComponents(t *testing.T) {
	t.Run("request_values", func(t *testing.T) {
		var wait sync.WaitGroup
		for i := range 12 {
			wait.Go(func() {
				var output strings.Builder
				token := fmt.Sprintf("token-%d-end", i)
				row := ticketEditRow{Subject: "<" + token + ">"}
				err := ticketEditorPageComponent(ticketEditView{Token: token, Rows: []ticketEditRow{row}}).Render(t.Context(), &output)
				if err != nil || !strings.Contains(output.String(), `name="csrfmiddlewaretoken" value="`+token+`"`) || !strings.Contains(output.String(), "&lt;"+token+"&gt;") {
					t.Errorf("render lost request %d token or escaped subject: %v", i, err)
				}
			})
		}
		wait.Wait()
	})
	t.Run("response_limits", func(t *testing.T) {
		conf, err := settings.New(settings.Definition{ProjectName: "test", InstalledApps: InstalledApps()})
		if err != nil {
			t.Fatal(err)
		}
		component := ticketSummaryPageComponent(ticketSummaryView{Category: strings.Repeat("x", standardPageBytes)})
		var routes []web.Route
		for name, limit := range map[string]int64{"summary": standardPageBytes, "editor": TicketEditorMaxResponseBytes} {
			routes = append(routes, web.Route{Name: "helpdesk:" + name, Method: http.MethodGet, Path: "/" + name + "/", Handler: func(req *web.Request) (web.Response, error) { return renderHelpdeskPage(req, limit, component) }})
		}
		app, err := web.NewApplication(web.Config{Settings: conf, Routes: routes, MaxResponseBytes: TicketEditorMaxResponseBytes})
		if err != nil {
			t.Fatal(err)
		}
		for name, status := range map[string]int{"summary": 500, "editor": 200} {
			res := httptest.NewRecorder()
			app.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/"+name+"/", nil))
			if res.Code != status || (res.Body.Len() > standardPageBytes) != (status == 200) {
				t.Errorf("%s returned %d and %d bytes", name, res.Code, res.Body.Len())
			}
		}
	})
	t.Run("cancelled_render", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		var output strings.Builder
		if err := ticketEditorPageComponent(ticketEditView{}).Render(ctx, &output); !errors.Is(err, context.Canceled) || output.Len() != 0 {
			t.Errorf("cancelled page wrote %d bytes: %v", output.Len(), err)
		}
	})
}
