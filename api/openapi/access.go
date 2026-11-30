package openapi

import (
	"slices"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/auth"
)

// OperationAccess describes the model permissions checked before the published
// operation runs. Object scope and application-specific proofs stay with the
// actual HTTP handler. Policy returns detached permission lists.
type OperationAccess struct {
	Name              string
	RequiresPrincipal bool
	Policy            api.PermissionPolicy
}

// OperationAccess returns the same validated declarations used by the schema.
// A presentation can decide which request forms to offer to its current actor.
func (d Document) OperationAccess() []OperationAccess { return slices.Clone(d.access) }

func prepareOperationAccess(operation Operation) (OperationAccess, error) {
	access := OperationAccess{Name: operation.Route.Name, RequiresPrincipal: !operation.CSRFOnly}
	if operation.AuthenticatedOnly || operation.CSRFOnly {
		if operation.AuthenticatedOnly && operation.CSRFOnly || operation.Permission != "" ||
			len(operation.AdditionalPermissions) != 0 || len(operation.AlternativePermissions) != 0 {
			return OperationAccess{}, documentError("operation.permission", "principal-only or CSRF-only admission cannot be combined with other admission requirements")
		}
		return access, nil
	}
	if len(operation.AdditionalPermissions) >= auth.MaximumPermissions ||
		len(operation.AlternativePermissions) >= auth.MaximumPermissions-len(operation.AdditionalPermissions) {
		return OperationAccess{}, documentError("operation.permission", "permission policy exceeds the supported bound")
	}
	required := append([]auth.Permission{operation.Permission}, operation.AdditionalPermissions...)
	var alternatives []auth.Permission
	if len(operation.AlternativePermissions) != 0 {
		required = operation.AdditionalPermissions
		alternatives = append([]auth.Permission{operation.Permission}, operation.AlternativePermissions...)
	}
	policy, err := api.NewPermissionPolicy(required, alternatives)
	if err != nil {
		return OperationAccess{}, documentError("operation.permission", "explicit canonical distinct permissions are required")
	}
	access.Policy = policy
	return access, nil
}
