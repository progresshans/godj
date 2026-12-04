package admin

import (
	"context"
	"errors"
	"reflect"
	"strconv"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/crud"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/forms"
	formmodel "github.com/progresshans/godj/forms/model"
	"github.com/progresshans/godj/orm"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/schema/ir"
)

// ModelDatabase supplies read access and owns each confirmed Admin mutation.
type ModelDatabase interface {
	db.Queryer
	db.Atomic
}

// GeneratedModels shares a project's storage and complete relation graph.
// The site's authentication and model permission checks apply to all routes.
type GeneratedModels struct {
	builder  *Builder
	project  orm.ProjectBinding
	database ModelDatabase
}

func NewGeneratedModels(builder *Builder, project orm.ProjectBinding, database ModelDatabase) (*GeneratedModels, error) {
	if builder == nil || builder.state == nil || database == nil || (reflect.ValueOf(database).Kind() == reflect.Pointer && reflect.ValueOf(database).IsNil()) {
		return nil, &ConfigError{Path: "generated", Code: "invalid"}
	}
	if _, err := project.SourceSHA256(); err != nil {
		return nil, err
	}
	return &GeneratedModels{builder, project, database}, nil
}

// RegisterGenerated installs CRUD for one ordinary model. Exposed names are
// an allowlist shared by reads and writes. The primary key is display-only.
// Relations, object scopes, files and custom audit hooks require a ModelConfig.
func RegisterGenerated[M any](models *GeneratedModels, app string, descriptor orm.ValueAssignmentDescriptor[M], exposed ...string) error {
	if models == nil {
		return &ConfigError{Path: "generated", Code: "invalid"}
	}
	manager := orm.NewManager(descriptor)
	meta, err := manager.Metadata()
	if err != nil {
		return err
	}
	identity := ir.ModelIdentity{AppLabel: app, ModelName: meta.Name}
	actual, ok := models.project.Model(identity)
	if !ok || !actual.Equal(meta) {
		return &ConfigError{Path: "generated.model", Code: "different_project_model"}
	}
	for _, relation := range models.project.ForwardRelations() {
		if relation.Source == identity || relation.Target == identity {
			return &ConfigError{Path: "generated.model", Code: "relation_policy_required"}
		}
	}
	if len(meta.ManyToMany) != 0 {
		return &ConfigError{Path: "generated.model", Code: "relation_policy_required"}
	}
	for _, f := range meta.Fields {
		if f.Kind == ir.FieldFile || f.Kind == ir.FieldImage {
			return &ConfigError{Path: "generated.model", Code: "storage_policy_required"}
		}
	}
	resource, err := crud.New(manager, crud.Config{Fields: exposed})
	if err != nil {
		return err
	}
	spec, err := formmodel.NewSpecForFields(meta, resource.Fields())
	if err != nil {
		return err
	}
	key, err := manager.PrimaryKeyField()
	if err != nil {
		return err
	}
	fields := append([]string{key.Name}, resource.Fields()...)
	projector, err := NewModelProjector(meta, descriptor.WriteFieldValue, fields...)
	if err != nil {
		return err
	}
	permissions := func(action string) auth.Permission { return auth.Permission(app + "." + action + "_" + meta.Name) }
	adapter := generatedAdapter[M]{models.database, resource}
	return RegisterModel(models.builder, ModelConfig[M]{AppLabel: app, Slug: meta.Name, Model: meta, FormFields: resource.Fields(), ListFields: fields,
		Permissions: Permissions{View: permissions("view"), Add: permissions("add"), Change: permissions("change"), Delete: permissions("delete")},
		List:        adapter.list, Get: adapter.get, Create: adapter.create, Update: adapter.update, Delete: adapter.remove,
		Snapshot: func(row M) (Object, error) {
			id, err := adapter.id(row)
			if err != nil {
				return Object{}, err
			}
			return projector.Project(row, id, meta.GoName+" "+strconv.FormatInt(id, 10))
		},
		Initial: func(row M) (map[string]forms.Value, error) {
			return formmodel.InitialValues(meta, spec, row, descriptor.WriteFieldValue)
		},
	})
}

type generatedAdapter[M any] struct {
	database ModelDatabase
	resource crud.Resource[M]
}

func (a generatedAdapter[M]) id(row M) (int64, error) {
	key, ok, err := a.resource.Manager().PrimaryKey(row)
	if err != nil {
		return 0, err
	}
	id, integer := key.Integer()
	if !ok || !integer || id <= 0 {
		return 0, &ConfigError{Path: "generated.primary_key", Code: "invalid"}
	}
	return id, nil
}
func (a generatedAdapter[M]) list(ctx context.Context, _ auth.Principal, request ListRequest) (Page[M], error) {
	page, err := a.resource.List(ctx, a.database, crud.ListOptions[M]{Offset: request.Offset, Limit: request.Limit})
	return Page[M]{Items: page.Items, Total: page.Total, Offset: page.Offset, Limit: page.Limit}, err
}
func (a generatedAdapter[M]) get(ctx context.Context, _ auth.Principal, id int64) (M, bool, error) {
	return a.resource.Get(ctx, a.database, id)
}

type generatedChange struct {
	result MutationResult
	fields []string
}

func (a generatedAdapter[M]) save(ctx context.Context, id int64, bound formmodel.BoundForm) (generatedChange, error) {
	input, err := formmodel.PrepareInput(a.resource.Manager(), bound)
	if err != nil {
		return generatedChange{}, err
	}
	change, err := db.AtomicResult(ctx, a.database, func(ctx context.Context, tx db.Session) (generatedChange, error) {
		var row crud.Mutation[M]
		var err error
		if id == 0 {
			row, err = a.resource.CreateInSession(ctx, tx, input, crud.SaveOptions[M]{})
		} else {
			row, err = a.resource.UpdateInSession(ctx, tx, id, input, crud.SaveOptions[M]{})
		}
		if err != nil {
			return generatedChange{}, err
		}
		key, err := a.id(row.Value)
		return generatedChange{MutationResult{ID: key}, row.ChangedFields}, err
	})
	return change, generatedMutationError(err)
}
func (a generatedAdapter[M]) create(ctx context.Context, _ auth.Principal, bound formmodel.BoundForm, _ InlineSubmission) (MutationResult, error) {
	changed, err := a.save(ctx, 0, bound)
	return changed.result, err
}
func (a generatedAdapter[M]) update(ctx context.Context, _ auth.Principal, mutation Mutation, bound formmodel.BoundForm, _ InlineSubmission) (MutationResult, []string, error) {
	changed, err := a.save(ctx, mutation.ID, bound)
	return changed.result, changed.fields, err
}
func (a generatedAdapter[M]) remove(ctx context.Context, _ auth.Principal, mutation Mutation) (MutationResult, error) {
	result, err := db.AtomicResult(ctx, a.database, func(ctx context.Context, tx db.Session) (MutationResult, error) {
		_, err := a.resource.DeleteInSession(ctx, tx, mutation.ID, crud.DeleteOptions[M]{Delete: func(ctx context.Context, session db.Session, row M) (int64, error) {
			return a.resource.Manager().Delete(ctx, session, &row)
		}})
		return MutationResult{ID: mutation.ID}, err
	})
	return result, generatedMutationError(err)
}
func generatedMutationError(err error) error {
	if errors.Is(err, &query.Error{Code: query.CodeCommitOutcomeUnknown}) || errors.Is(err, &query.Error{Code: query.CodeTransactionOutcomeUnknown}) {
		return NewOperationError(OperationOutcomeUnknown, err)
	}
	if err == crud.ErrNotFound {
		return ErrObjectNotFound
	}
	return err
}
