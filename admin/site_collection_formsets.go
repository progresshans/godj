package admin

import (
	"context"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

func (site *Site) collectionFormSetPath(model registeredModel, definition CollectionFormSet) string {
	return site.modelPath(model) + "collection-set/" + definition.name + "/"
}

func (site *Site) collectionFormSetAllowed(ctx context.Context, actor auth.Principal, model registeredModel, definition CollectionFormSet) (bool, error) {
	access, err := site.collectionFormSetAccess(ctx, actor, model, definition)
	return access.visible() && access.writable(), err
}

func (site *Site) collectionFormSetAccess(ctx context.Context, actor auth.Principal, model registeredModel, definition CollectionFormSet) (CollectionSetAccess, error) {
	if allowed, err := site.modelReadAllowed(ctx, actor, model); err != nil || !allowed {
		return CollectionSetAccess{}, err
	}
	if model.readOnly {
		return CollectionSetAccess{}, nil
	}
	access := CollectionSetAccess{choices: &inlineChoiceAccess{allowed: make(map[string]bool)}}
	for _, right := range []struct {
		target     *bool
		permission auth.Permission
	}{{&access.View, definition.permissions.View}, {&access.Add, definition.permissions.Add}, {&access.Change, definition.permissions.Change}, {&access.Delete, definition.permissions.Delete}} {
		allowed, err := site.auth.Authorized(ctx, actor, right.permission)
		if err != nil {
			return CollectionSetAccess{}, err
		}
		*right.target = allowed
	}
	access.View = access.read()
	for _, permission := range definition.additional {
		allowed, err := site.auth.Authorized(ctx, actor, permission)
		if err != nil || !allowed {
			return CollectionSetAccess{}, err
		}
	}
	for _, source := range definition.choiceSources {
		allowed, err := site.auth.Authorized(ctx, actor, source.choicePermission())
		if err != nil {
			return CollectionSetAccess{}, err
		}
		if !allowed && (access.Add || access.Change) {
			return CollectionSetAccess{}, nil
		}
		access.choices.allowed[source.choiceField()] = allowed
	}
	return access, nil
}

func (site *Site) collectionFormSetGet(model registeredModel, definition CollectionFormSet) sessionauth.AuthenticatedHandler {
	return func(request *web.Request, actor auth.Principal) (web.Response, error) {
		access, err := site.collectionFormSetAccess(request.Context(), actor, model, definition)
		if err != nil {
			return operationResponse(err)
		} else if !access.visible() || !access.writable() {
			return siteForbidden()
		}
		if _, err := parseSiteQuery(request, inputRules{}); err != nil {
			return siteBadRequest()
		}
		bound, err := definition.bind(request.Context(), actor, access, nil)
		if err != nil {
			return operationResponse(err)
		}
		return site.renderCollectionFormSet(request, model, definition, bound)
	}
}

func (site *Site) collectionFormSetPost(model registeredModel, definition CollectionFormSet) web.Handler {
	return func(request *web.Request) (web.Response, error) {
		if response, rejected, err := site.admitMultipart(request, ""); rejected || err != nil {
			return response, err
		}
		return site.adminAuthorize(request, "", func(actor auth.Principal) (web.Response, error) {
			access, err := site.collectionFormSetAccess(request.Context(), actor, model, definition)
			if err != nil {
				return operationResponse(err)
			} else if !access.visible() || !access.writable() {
				return siteForbidden()
			}
			if _, err := parseSiteQuery(request, inputRules{}); err != nil {
				return siteBadRequest()
			}
			input, err := site.parseCollectionFormSet(request, definition)
			if err != nil {
				return siteFormResponse(err)
			}
			if response, rejected, err := site.verifyCSRF(request, input.values["csrfmiddlewaretoken"]); rejected || err != nil {
				return response, err
			}
			delete(input.values, "csrfmiddlewaretoken")
			data := forms.NewDataWithFiles(input.values, input.files)
			bound, err := definition.bind(request.Context(), actor, access, &data)
			if err != nil {
				return operationResponse(err)
			}
			if bound.set.Valid() {
				if result, err := bound.run(request.Context()); err == nil {
					notice := "existing"
					if len(result.writes) != 0 {
						notice = result.writes[0].Kind
						for _, write := range result.writes {
							if write.Kind != notice {
								notice = "update"
								break
							}
						}
						switch notice {
						case "create":
							notice = "added"
						case "delete":
							notice = "deleted"
						default:
							notice = "changed"
						}
					}
					return siteRedirect(site.signedNoticeLocation(model, notice, ""))
				} else {
					bound, err = bound.withRejection(request.Context(), err)
					if err != nil {
						return operationResponse(err)
					}
				}
			}
			return site.renderCollectionFormSet(request, model, definition, bound)
		})
	}
}

func (site *Site) renderCollectionFormSet(request *web.Request, model registeredModel, definition CollectionFormSet, bound collectionFormSetBound) (web.Response, error) {
	messages := site.messagesFor(request.Context())
	viewsFor := func(index int) map[string]choiceFieldView {
		views := make(map[string]choiceFieldView, len(bound.choiceViews[index]))
		for name, view := range bound.choiceViews[index] {
			if !view.Disabled {
				view.URL = site.collectionFormSetPath(model, definition) + "choices/" + name + "/"
			}
			views[name] = view
		}
		return views
	}
	rows := make([]inlineRowView, 0, bound.set.TotalForms())
	for _, row := range bound.set.Forms() {
		value := formSetRowContext(messages, row, definition.primary, bound.identities[row.Index()], definition.revision != "", bound.revisions[row.Index()], bound.access.Add && row.Index() >= bound.set.InitialForms(), viewsFor(row.Index()))
		rows = append(rows, value)
	}
	var empty []inlineRowView
	if bound.empty != nil {
		prototype := formSetRowContext(messages, *bound.empty, definition.primary, forms.Null(), definition.revision != "", 0, true, viewsFor(-1))
		empty = []inlineRowView{prototype}
	}
	failures := violationValues(messages, forms.Field{}, validation.Join(bound.set.NonFormErrors(), bound.set.Management().Errors()))
	group := inlineGroupView{
		Prefix:  definition.config.Prefix,
		Label:   definition.label,
		Total:   strconv.FormatInt(int64(bound.set.TotalForms()), 10),
		Initial: strconv.FormatInt(int64(bound.set.InitialForms()), 10),
		Rows:    rows,
		Errors:  failures,
		CanAdd:  bound.empty != nil,
		Empty:   empty,
		Minimum: strconv.FormatInt(int64(bound.policy.MinForms), 10),
		Maximum: strconv.FormatInt(int64(min(bound.policy.MaxForms, bound.policy.AbsoluteMax)), 10),
	}
	multipart := (bound.access.Add || bound.access.Change) && len(definition.files) != 0
	view := &formView{
		Title: definition.label,

		Action:       site.collectionFormSetPath(model, definition),
		SubmitLabel:  definition.label,
		ListPath:     site.modelPath(model),
		Bound:        bound.set.Bound(),
		formSections: formSections{Inlines: []inlineGroupView{group}, Multipart: multipart},
	}
	return renderSitePage(site, request, view, adminFormPage)
}
