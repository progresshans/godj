package model

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	accountaudit "github.com/progresshans/godj/account/audit"
	"github.com/progresshans/godj/admin"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/schema/ir"
	"github.com/progresshans/godj/sessions"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/validation"
)

// LocaleFields maps two optional text columns on the selected account model.
// An empty language follows the browser. An empty time zone follows the site.
type LocaleFields struct {
	Language, TimeZone string
	Languages          *i18n.Languages
}

type LocaleSettings struct {
	Language, TimeZone string
	Revision           int64
}

// LocalePreferences resolves its subject from a live server session. Save
// checks the session, account and revision in the same transaction as the write.
type LocalePreferences interface {
	Languages() *i18n.Languages
	Sessions() *sessions.Manager
	Read(context.Context, sessions.ID) (LocaleSettings, bool, error)
	Save(context.Context, sessions.ID, LocaleSettings) error
}

type localePreferences[M any] struct {
	store   *SessionStore[M]
	manager *sessions.Manager
	fields  LocaleFields
}

func newLocalePreferences[M any](store *SessionStore[M], manager *sessions.Manager, fields *LocaleFields) (LocalePreferences, error) {
	if fields == nil {
		return nil, nil
	}
	if fields.Languages == nil || fields.Language == fields.TimeZone {
		return nil, managementError(CodeInvalidConfig, nil)
	}
	supported := fields.Languages.Supported()
	if len(supported) == 0 {
		return nil, managementError(CodeInvalidConfig, nil)
	}
	binding := store.state.credentials.state.binding
	role := binding.state.role
	model, err := binding.state.objects.Metadata()
	if err != nil {
		return nil, err
	}
	zones, err := timezone.Names()
	if err != nil {
		return nil, err
	}
	protected := []string{role.PrincipalID, role.Login, role.Password, role.Email, role.Revision, role.CreatedAt, role.LastLogin,
		role.Active.Field, role.Staff.Field, role.Superuser.Field, role.Groups, role.Permissions}
	for name, options := range map[string][]string{fields.Language: supported, fields.TimeZone: zones} {
		field, found := namedField(model, name)
		if !found || slices.Contains(protected, name) || field.Kind != ir.FieldChar || !field.Blank || field.Nullable ||
			field.NonEditable || field.Unique || len(field.Choices) != 0 {
			return nil, managementError(CodeInvalidConfig, nil)
		}
		for _, option := range options {
			if field.MaxLength > 0 && len(option) > field.MaxLength {
				return nil, managementError(CodeInvalidConfig, nil)
			}
		}
	}
	return &localePreferences[M]{store, manager, *fields}, nil
}

func (p *localePreferences[M]) Languages() *i18n.Languages  { return p.fields.Languages }
func (p *localePreferences[M]) Sessions() *sessions.Manager { return p.manager }

func (p *localePreferences[M]) accountIn(ctx context.Context, scope db.Queryer, id sessions.ID) (sessionAccount[M], error) {
	var zero sessionAccount[M]
	domain, err := p.store.domainIn(ctx, scope)
	if err != nil {
		return zero, err
	}
	store, err := p.store.state.database.Store(domain.Identifier())
	if err != nil {
		return zero, err
	}
	record, found, err := store.LoadIn(ctx, scope, id)
	if err != nil || !found {
		return zero, err
	}
	active, err := p.manager.CheckActiveRecord(record)
	if err != nil || !active {
		return zero, err
	}
	subject, _ := record.Value(auth.SessionPrincipalIDKey)
	stamp, _ := record.Value(auth.SessionCredentialStampKey)
	if subject == "" || stamp == "" {
		return zero, nil
	}
	return p.store.state.credentials.accountForStamp(ctx, scope, domain, subject, stamp)
}

func (p *localePreferences[M]) settings(account M) (LocaleSettings, error) {
	binding := p.store.state.credentials.state.binding
	values, err := binding.state.objects.ModelValues(account)
	if err != nil {
		return LocaleSettings{}, err
	}
	lang, l := values[p.fields.Language].String()
	zone, z := values[p.fields.TimeZone].String()
	rev, r := values[binding.state.role.Revision].Integer()
	if !l || !z || !r || rev < 1 {
		return LocaleSettings{}, invalidAccountCredential()
	}
	return LocaleSettings{Language: lang, TimeZone: zone, Revision: rev}, nil
}

func (p *localePreferences[M]) Read(ctx context.Context, id sessions.ID) (LocaleSettings, bool, error) {
	if err := p.store.valid(ctx); err != nil {
		return LocaleSettings{}, false, err
	}
	if !id.Valid() {
		return LocaleSettings{}, false, nil
	}
	settings, err := db.ReadSnapshotResult(ctx, p.store.state.backend, func(work context.Context, reader db.Queryer) (LocaleSettings, error) {
		account, err := p.accountIn(work, reader, id)
		if err != nil || !account.valid {
			return LocaleSettings{}, err
		}
		return p.settings(account.row)
	})
	return settings, err == nil && settings.Revision != 0, err
}

func (p *localePreferences[M]) Save(ctx context.Context, id sessions.ID, requested LocaleSettings) error {
	if err := p.store.valid(ctx); err != nil {
		return err
	}
	if !id.Valid() {
		return managementError(CodePermission, nil)
	}
	if requested.Revision < 1 {
		return managementError(CodeInvalidInput, nil)
	}
	_, err := managementWrite(ctx, p.store.state.backend, func(work context.Context, scope db.Session) (struct{}, error) {
		var done struct{}
		account, err := p.accountIn(work, scope, id)
		if err != nil {
			return done, err
		}
		if !account.valid {
			return done, managementError(CodePermission, nil)
		}
		before, err := p.settings(account.row)
		if err != nil {
			return done, err
		}
		var failures validation.Errors
		if requested.Language != "" {
			if tag, ok := p.fields.Languages.SupportedTag(requested.Language); ok {
				requested.Language = tag.String()
			} else {
				failures = failures.Append(validation.NewErrors(validation.New("language", "unsupported_language")))
			}
		}
		if requested.TimeZone != "" {
			if _, err := timezone.Parse(requested.TimeZone); errors.Is(err, timezone.ErrInvalid) {
				failures = failures.Append(validation.NewErrors(validation.New("timezone", "invalid_timezone")))
			} else if err != nil {
				return done, err
			}
		}
		if !failures.Empty() {
			return done, validation.Reject(failures, nil)
		}
		values := make(map[string]query.Value, 3)
		var changes []string
		if before.Language != requested.Language {
			values[p.fields.Language] = query.String(requested.Language)
			changes = append(changes, p.fields.Language)
		}
		if before.TimeZone != requested.TimeZone {
			values[p.fields.TimeZone] = query.String(requested.TimeZone)
			changes = append(changes, p.fields.TimeZone)
		}
		if len(changes) == 0 {
			return done, nil
		}
		if requested.Revision != before.Revision {
			return done, managementError(CodeConflict, nil)
		}
		if before.Revision == math.MaxInt64 {
			return done, invalidAccountCredential()
		}
		binding := p.store.state.credentials.state.binding
		role, objects := binding.state.role, binding.state.objects
		values[role.Revision] = query.Integer(before.Revision + 1)
		updated, err := objects.ApplyValues(account.row, values)
		if err != nil {
			return done, err
		}
		if err := objects.Save(work, scope, &updated, orm.UpdateFieldNames[M](append(slices.Clone(changes), role.Revision)...)); err != nil {
			return done, err
		}
		event, err := accountaudit.Prepare(account.credential.Principal(), role.Model.AppLabel+"."+role.Model.ModelName, account.id, admin.ActionChange, changes, time.Now())
		if err != nil {
			return done, err
		}
		_, err = accountaudit.AppendIn(work, scope, event)
		return done, err
	})
	return err
}
