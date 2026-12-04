package helpdesk

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/progresshans/godj/web"
)

const standardPageBytes = 1 << 20

func renderHelpdeskPage(request *web.Request, limit int64, page templ.Component) (web.Response, error) {
	response, err := request.RenderHTMLWithin(http.StatusOK, limit, page.Render)
	if err != nil {
		return web.Response{}, err
	}
	return response.WithHeaders(ticketEditorHeaders("text/html; charset=utf-8"))
}
