package model

import (
	"context"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db"
)

type sessionAccount[M any] struct {
	row        M
	id         int64
	domain     auth.CredentialDomain
	credential auth.Credential
	valid      bool
}

// The caller verified the current domain in this same snapshot or write scope.
func (store *CredentialStore[M]) accountForStamp(ctx context.Context, scope db.Queryer, namespace auth.CredentialDomain, principalID, stamp string) (sessionAccount[M], error) {
	var zero sessionAccount[M]
	binding := store.state.binding
	objects := binding.state.objects
	row, present, err := objects.Using(scope).Filter(store.state.principal.Exact(principalID)).OrderBy(store.state.key.Asc()).First(ctx)
	if err != nil || !present {
		return zero, err
	}
	key, present, err := objects.PrimaryKey(row)
	id, integer := key.Integer()
	if err != nil || !present || !integer {
		return zero, invalidAccountCredential()
	}
	permissions, err := store.state.permissions(ctx, scope, id)
	if err != nil {
		return zero, err
	}
	credential, err := binding.prepareCredentialForDomain(namespace, row, permissions)
	if err != nil {
		return zero, err
	}
	if !credential.Principal().Authenticated() || credential.Principal().ID() != principalID || !credential.MatchesSessionStamp(stamp) {
		return zero, nil
	}
	return sessionAccount[M]{row, id, namespace, credential, true}, nil
}
