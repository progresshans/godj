package admin

import (
	"context"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/progresshans/godj/web"
	"golang.org/x/text/language"
)

type modelLink struct{ Name, Path string }

func (site *Site) loginPage(request *web.Request, username, next string, invalid bool) (web.Response, error) {
	fields := site.login.Fields()
	if len(fields) != 2 {
		return web.Response{}, &ConfigError{Path: "site.auth.login_input", Code: "invalid"}
	}
	return site.componentPage(request, func(token string, locale pageLocale) templ.Component {
		return adminLogin(locale.title(site.title), site.basePath+"/login/", token, next, fields[0].Label(), fields[0].MaxLength(), safeDisplayText(username), invalid)
	})
}

func (site *Site) componentPage(request *web.Request, build func(string, pageLocale) templ.Component) (web.Response, error) {
	token, err := site.auth.CSRFToken(request)
	if err != nil {
		return web.Response{}, err
	}
	locale := site.locale(request)
	component := build(token.Value(), locale)
	response, err := request.RenderHTMLWithin(http.StatusOK, int64(site.pageLimit), func(ctx context.Context, w io.Writer) error {
		return component.Render(context.WithValue(ctx, pageLocaleKey{}, locale), w)
	})
	if err != nil {
		return web.Response{}, err
	}
	header := response.Header()
	if locale.selection.Tag() != language.Und {
		header = locale.selection.Headers(header)
	} else {
		header.Set("Content-Language", locale.tag.String())
	}
	header.Set("Cache-Control", "no-store")
	header.Set("Referrer-Policy", "same-origin")
	header.Set("X-Content-Type-Options", "nosniff")
	setSiteFramingHeaders(header)
	response, err = response.WithHeaders(header)
	if err != nil {
		return web.Response{}, err
	}
	return token.Apply(response)
}
