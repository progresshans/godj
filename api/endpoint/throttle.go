package endpoint

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

// Throttled charges the supplied account quota after authentication, CSRF and
// permission checks, before reading application input. Reuse one quota for
// alternative methods, routes or versions that perform the same work.
func (admission Admission) Throttled(check api.AccountThrottle) Admission {
	if admission.err != nil {
		return admission
	}
	if check == nil || admission.throttle != nil || (admission.kind != permissionPolicy && admission.kind != principalOnly) {
		admission.err = configError("account_throttle", "one quota and authenticated admission are required", nil)
		return admission
	}
	admission.throttle = check
	return admission
}

func retrySeconds(wait time.Duration) int64 {
	return 1 + int64((wait-1)/time.Second)
}

func throttleResponseDeclaration() (openapi.Response, error) {
	body, err := openapi.Ref(openapi.ErrorSchemaName)
	if err != nil {
		return openapi.Response{}, err
	}
	delay, err := openapi.IntegerRange(1, retrySeconds(time.Duration(math.MaxInt64)))
	if err != nil {
		return openapi.Response{}, err
	}
	return openapi.Response{
		Status: http.StatusTooManyRequests, Description: "The authenticated account has reached this operation's shared request limit.",
		ContentType: api.JSONContentType, Schema: body,
		Headers: []openapi.Header{
			{Name: "Retry-After", Description: "Seconds until another request can be admitted, rounded up.", Required: true, Schema: delay},
			{Name: "Cache-Control", Description: "The account-specific rejection uses no-store.", Required: true, Schema: openapi.String()},
		},
	}, nil
}

func chargeAccount(check api.AccountThrottle, next api.AuthenticatedHandler) api.AuthenticatedHandler {
	return func(request *web.Request, actor auth.Principal) (web.Response, error) {
		if request == nil || request.HTTP() == nil || !actor.Authenticated() {
			return web.Response{}, configError("account_throttle", "the authentication adapter must supply an active principal and request", nil)
		}
		ctx := request.Context()
		if err := ctx.Err(); err != nil {
			return web.Response{}, err
		}
		wait, err := check(ctx, actor)
		if err != nil || ctx.Err() != nil {
			return web.Response{}, errors.Join(err, ctx.Err())
		}
		if wait == 0 {
			return next(request, actor)
		}
		if wait < 0 {
			return web.Response{}, responseError("account throttle returned a negative retry duration", nil)
		}
		response, err := api.ErrorResponse(http.StatusTooManyRequests, api.CodeThrottled, validation.NewErrors())
		if err != nil {
			return web.Response{}, err
		}
		header := response.Header()
		header.Set("Retry-After", strconv.FormatInt(retrySeconds(wait), 10))
		header.Set("Cache-Control", "no-store")
		return response.WithHeaders(header)
	}
}
