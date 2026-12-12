package site

import (
	"context"
	"io"
	"net/http"

	"example.com/started-site/apps/site/models"
	"example.com/started-site/internal/accounts"
	"example.com/started-site/project"
	"github.com/a-h/templ"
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

func projectRoutes(runtime *accounts.Runtime, authentication *apisessionauth.Runtime, reader db.SnapshotReader) ([]web.Route, []web.Middleware, error) {
	read := func(r *web.Request, _ auth.Principal) (web.Response, error) {
		// Session access on another request can advance its idle deadline.
		// Coordinate the read with that writer and finish the snapshot before
		// rendering, including when the appointment does not exist.
		row, err := db.ReadSnapshotResult(r.Context(), reader, func(ctx context.Context, scope db.Queryer) (*models.Appointment, error) {
			value, found, err := models.AppointmentObjects.Using(scope).OrderBy(models.AppointmentFields.ID.Asc()).First(ctx)
			if err != nil || !found {
				return nil, err
			}
			return &value, nil
		})
		if err != nil {
			return web.Response{}, err
		}
		if row == nil {
			return web.NewResponse(http.StatusNotFound, nil, nil)
		}
		if r.Path() == "/api/appointment/" {
			return api.JSON(http.StatusOK, serializers.DateTime(row.StartsAt))
		}
		page := templ.ComponentFunc(func(ctx context.Context, out io.Writer) error {
			formats := i18n.FormatsFromContext(ctx)
			shown, err := formats.DisplayDateTime(row.StartsAt, i18n.LongDateTime)
			if err != nil {
				return err
			}
			return appointmentPage(row.Title, formats.DisplayLanguage(), shown).Render(ctx, out)
		})
		if r.Path() == "/account/appointment/print/" {
			languages := runtime.LocalePreferences().Languages()
			return web.HTTPHandler(languages.FormHandler(i18n.FormatOptions{}, templ.Handler(page)))(r)
		}
		return r.RenderHTML(http.StatusOK, page.Render)
	}
	authenticated, err := authentication.RequireAuthenticated(read)
	if err != nil {
		return nil, nil, err
	}
	return []web.Route{
		{Name: "site:appointment", Method: http.MethodGet, Path: "/account/appointment/", Handler: authenticated},
		{Name: "site:appointment-print", Method: http.MethodGet, Path: "/account/appointment/print/", Handler: authenticated},
		{Name: "site:appointment-api", Method: http.MethodGet, Path: "/api/appointment/", Handler: authenticated},
	}, nil, nil
}
