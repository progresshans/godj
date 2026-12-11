package site

import (
	"net/http"

	"example.com/started-site/apps/site/models"
	"example.com/started-site/internal/accounts"
	"example.com/started-site/project"
	"github.com/progresshans/godj/admin"
	"github.com/progresshans/godj/api"
	apisessionauth "github.com/progresshans/godj/api/sessionauth"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/serializers"
	"github.com/progresshans/godj/web"
)

func registerProjectModels(builder *admin.Builder, _ *accounts.Runtime, backend admin.ModelDatabase) error {
	binding, err := project.Bind()
	if err != nil {
		return err
	}
	registry, err := admin.NewGeneratedModels(builder, binding, backend)
	if err != nil {
		return err
	}
	return admin.RegisterGenerated(registry, "site", models.AppointmentDescriptor{}, "title", "starts_at")
}

func projectRoutes(_ *accounts.Runtime, authentication *apisessionauth.Runtime, reader db.Queryer) ([]web.Route, []web.Middleware, error) {
	read := func(r *web.Request, _ auth.Principal) (web.Response, error) {
		row, found, err := models.AppointmentObjects.Using(reader).OrderBy(models.AppointmentFields.ID.Asc()).First(r.Context())
		if err != nil {
			return web.Response{}, err
		}
		if !found {
			return web.NewResponse(http.StatusNotFound, nil, nil)
		}
		if r.Path() == "/api/appointment/" {
			return api.JSON(http.StatusOK, serializers.DateTime(row.StartsAt))
		}
		formats := i18n.FormatsFromContext(r.Context())
		shown, err := formats.DisplayDateTime(row.StartsAt, i18n.LongDateTime)
		if err != nil {
			return web.Response{}, err
		}
		return r.RenderHTML(http.StatusOK, appointmentPage(row.Title, formats.DisplayLanguage(), shown).Render)
	}
	authenticated, err := authentication.RequireAuthenticated(read)
	if err != nil {
		return nil, nil, err
	}
	return []web.Route{
		{Name: "site:appointment", Method: http.MethodGet, Path: "/account/appointment/", Handler: authenticated},
		{Name: "site:appointment-api", Method: http.MethodGet, Path: "/api/appointment/", Handler: authenticated},
	}, nil, nil
}
