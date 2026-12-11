package admin

import (
	"context"
	"net/url"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/web"
	"github.com/progresshans/godj/web/sessionauth"
)

func (site *Site) commandPath(model registeredModel, command registeredCommand, id int64) string {
	return site.modelPath(model) + "command/" + command.name + "/?id=" + strconv.FormatInt(id, 10)
}

func (site *Site) commandContext(ctx context.Context, model registeredModel, command registeredCommand, record registeredRecord, form forms.Form, raw url.Values, revision int64) *formView {
	commandModel := model
	commandModel.form = command.form
	locale := localeFrom(ctx)
	title := replaceText(i18n.Gettext(locale.messages, "{command}: {object}"), "{command}", command.label, "{object}", record.object.label)
	values := site.formContext(locale, commandModel, title, site.commandPath(model, command, record.object.id), command.label, form, raw)
	values.setRevision(revision)
	return values
}

func (site *Site) commandAllowed(ctx context.Context, principal auth.Principal, model registeredModel, command registeredCommand) (bool, error) {
	if allowed, err := site.modelReadAllowed(ctx, principal, model); err != nil || !allowed {
		return false, err
	}
	return site.modelWriteAllowed(ctx, model, principal, command.permissions...)
}

func (site *Site) modelCommandGet(model registeredModel, command registeredCommand) sessionauth.AuthenticatedHandler {
	return func(request *web.Request, principal auth.Principal) (web.Response, error) {
		if allowed, err := site.commandAllowed(request.Context(), principal, model, command); err != nil {
			return operationResponse(err)
		} else if !allowed {
			return siteForbidden()
		}
		query, err := parseSiteQuery(request, inputRules{"id": 1})
		if err != nil {
			return siteBadRequest()
		}
		id, err := positiveID(query, "id")
		if err != nil {
			return siteBadRequest()
		}
		record, found, err := model.get(request.Context(), principal, id)
		if err != nil {
			return operationResponse(err)
		}
		if !found {
			return siteNotFound()
		}
		requestCommand := command
		requestCommand.form = requestForm(request.Context(), command.form)
		form, err := requestCommand.form.Unbound(nil)
		if err != nil {
			return operationResponse(err)
		}
		revision, err := model.revision(record.object)
		if err != nil {
			return operationResponse(err)
		}
		values := site.commandContext(site.presentationContext(request), model, requestCommand, record, form, nil, revision)
		return renderSitePage(site, request, values, adminFormPage)
	}
}

func (site *Site) modelCommandPost(model registeredModel, command registeredCommand) web.Handler {
	commandModel := model
	commandModel.form = command.form
	return func(request *web.Request) (web.Response, error) {
		query, err := parseSiteQuery(request, inputRules{"id": 1})
		if err != nil {
			return siteBadRequest()
		}
		id, err := positiveID(query, "id")
		if err != nil {
			return siteBadRequest()
		}
		if response, rejected, err := site.admitMultipart(request, command.permissions[0], command.permissions[1:]...); rejected || err != nil {
			return response, err
		}
		input, err := site.parseModelForm(request, commandModel)
		if err != nil {
			return siteFormResponse(err)
		}
		values := input.values
		if response, rejected, err := site.verifyCSRF(request, values["csrfmiddlewaretoken"]); rejected || err != nil {
			return response, err
		}
		return site.adminAuthorize(request, command.permissions[0], func(principal auth.Principal) (web.Response, error) {
			if allowed, err := site.commandAllowed(request.Context(), principal, model, command); err != nil {
				return operationResponse(err)
			} else if !allowed {
				return siteForbidden()
			}
			mutation, err := model.submittedMutation(id, values)
			if err != nil {
				return siteBadRequest()
			}
			record, found, err := model.get(request.Context(), principal, id)
			if err != nil {
				return operationResponse(err)
			}
			if !found {
				return siteNotFound()
			}
			if err := model.checkObservedMutation(mutation, record.object); err != nil {
				return operationResponse(err)
			}
			requestCommand := command
			requestCommand.form = requestForm(request.Context(), command.form)
			form, err := requestCommand.form.Bind(request.Context(), modelData(commandModel, input), nil)
			if err != nil {
				return operationResponse(err)
			}
			if form.Valid() {
				_, saveErr := command.run(request.Context(), principal, mutation, form)
				if saveErr == nil {
					return siteRedirect(site.signedNoticeLocation(model, "changed", ""))
				}
				form, err = formWithRejection(request.Context(), form, saveErr)
				if err != nil {
					return operationResponse(err)
				}
			}
			context := site.commandContext(site.presentationContext(request), model, requestCommand, record, form, values, mutation.Revision)
			return renderSitePage(site, request, context, adminFormPage)
		})
	}
}

func (site *Site) commandLinks(ctx context.Context, principal auth.Principal, model registeredModel, id int64) ([]actionView, error) {
	links := make([]actionView, 0, len(model.commands))
	for _, command := range model.commands {
		allowed, err := site.commandAllowed(ctx, principal, model, command)
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		link := actionView{
			Label: command.label,
			Path:  site.commandPath(model, command, id),
		}
		links = append(links, link)
	}
	return links, nil
}
