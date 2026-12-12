# Ordinary accounts

`identity/account` provides login/logout, self-service password changes and optional email-based password reset over an explicitly configured `web/sessionauth.Runtime`.
It does not own identity storage or choose password strength policy. Article's `internal/siteapp` is the complete composition example.

1. Construct the generated project's `NewAccountRuntime` with its selected account policy and full host schema.
2. Bind its `Sessions()`, `Authenticator()`, `LoginPersistence()` and `PasswordChangePersistence()` into the Web runtime.
3. Include `AllowedNextPaths(basePath)` in the runtime's redirect allowlist and cover both HTML/API prefixes with its cookie paths.
4. Create `identityaccount.New(Config{Apps: registry, Namespace: namespace, Auth: runtime})` and install its routes and middleware together.

An Admin sharing the runtime declares the account paths in `admin.SiteConfig.AdditionalNextPaths`.
Admin staff/model admission remains independent of ordinary account access. Startup performs no account reads or password work.

## 개인 표시 설정

`godj startproject`로 만든 프로젝트는 `/account/preferences/`에서 로그인한 사용자의 언어와 시간대를 함께 저장한다. 기본 User의 `preferred_language`와 `preferred_timezone`은 마이그레이션 뒤 기존 행에서 빈 문자열이다. custom user에서는 프로젝트가 선택한 두 개의 편집 가능한 문자열 필드에 연결한다. 다음은 사용자 모델에 `ui_language`, `home_zone`을 선언한 프로젝트의 설정이다. [실행되는 custom user 예제](../../conformance/runserverproduct/testdata/starteraccount/internal/accounts/policy.go)

```go
config.Locale = &accountmodel.LocaleFields{
    Language: "ui_language",
    TimeZone: "home_zone",
    Languages: languages,
}
```

웹 런타임과 Admin의 리디렉션 허용 경로에 `basePath + "/preferences/"`를 추가한다. `runtime.LocalePreferences()`를 `identityaccount.Config.Preferences`로 전달하고 계정 라우트와 `account.Middleware()`를 설치한다. 선호값을 적용할 HTML 경로는 `account.Localize(application)`에 연결한다. startproject의 `/account/`와 `/admin/`에서 전체 조립을 볼 수 있다. 프로젝트의 HTML도 같은 요청 context에서 형식을 읽을 수 있다. [생성 앱 HTTP 구성](../../internal/projectscaffold/templates/internal/site/application.go.tmpl)

표준 `http.Handler`가 직접 쓰는 개인화 HTML 경로에는 `LocalizeHTML`을 사용한다. 다음 코드는 사용자가 저장한 언어와 시간대를 인쇄 화면에 적용한다. 저장된 시간대가 비어 있으면 사이트의 `DisplayZone`이 적용된다. 핸들러는 원래 HTTP writer로 응답하고, 첫 flush에도 선택한 언어와 `Cache-Control: no-store`가 전달된다.

```go
mux.Handle("/schedule/print/", account.LocalizeHTML(
    i18n.FormatOptions{GroupThousands: true, DisplayZone: siteZone}, printHandler,
))
```

이미 `Localize`로 감싼 생성 앱에서는 특정 표준 경로에 `Languages.FormHandler`를 장착해 같은 효과를 얻는다. 그 경로의 지원 언어 목록에서 사용자 설정을 적용할 수 있으면 우선한다. JSON 경로는 자체 응답 정책을 사용한다. [생성 앱의 예약·인쇄·API](../../conformance/runserverproduct/testdata/starteraccount/internal/site/appointments.go) · [양쪽 미들웨어 순서와 실제 flush 검사](preferences_http_test.go)

개인 설정의 읽기·쓰기는 서버 세션에서 현재 계정을 확인한다. POST는 CSRF, 세션 상태, 입력값과 계정 수정 버전을 확인하고 두 필드와 감사 기록을 한 트랜잭션에 저장한다. 같은 설정을 다시 제출하면 추가 쓰기 없이 성공한다. 오래된 폼에서 다른 설정을 제출하면 HTTP 409와 현재 값을 보여준다. 감사 이벤트에는 변경된 필드 이름이 들어간다. [저장 정책](../model/locale_preferences.go)

## 화면 언어

내장 계정 화면은 영어와 한국어를 제공한다. 기본 언어는 영어다. `godj_language=ko` 쿠키를 설정하거나 브라우저에서 한국어를 우선하면 로그인·비밀번호 변경·재설정 화면의 문구, 등록된 모델 필드 라벨과 입력 오류를 한국어로 표시한다. 앱이 정의한 라벨에 번역이 없으면 원문을 표시한다. 언어 선택은 HTML 응답에 적용되며 폼 필드 이름과 JSON API 오류 코드는 공통 계약을 사용한다. [요청 언어 API](../../i18n/README.md)

번역은 [GNU PO 파일](locale/ko/LC_MESSAGES/account.po)에서 편집한다. Go와 GNU gettext 도구가 있는 개발 환경에서 저장소 루트의 `go generate ./identity/account`를 실행하고 생성한 MO 파일을 함께 커밋한다. 서버의 표준 Go 빌드에 컴파일된 카탈로그가 들어간다. [프로젝트 공통 카탈로그 컴파일·검사](../../i18n/README.md#프로젝트-번역-카탈로그)

For explicit composition, construct the project's `NewAccountSessionStore`, create its session manager and obtain the verifier through `store.Authenticator(ctx, hasher)`. Bind `store.LoginPersistence(manager)` and `store.PasswordChangePersistence(manager, verifier, typedConfig)` into the same Web runtime. The password policy receives the actual selected model type. The historical `systemstate.Runtime` does not provide self-service password change or reset; existing data enters the selected runtime through the explicit account handoff.

The login form requires the exact authenticator's `auth.LoginInputProvider` metadata. Generated bindings supply the selected login field's label and character limit, and the explicit `AccountRole.LoginFormNormalization` policy (`exact` or `unicode16_nfkc`). The default User uses the same generated login declaration. Missing metadata is a startup error. The form keeps the `username` wire name, trims Unicode 16 whitespace, applies the declared form policy and preserves password whitespace. Form normalization, stored login normalization and authentication lookup normalization are independent declarations; model creation validators and choices do not become login rules. Unbounded Text fields use the common 1,024-character form envelope, with the authentication byte limit enforced separately.

| Route | Behavior |
|---|---|
| GET/POST `/account/login/` | CSRF-protected ordinary login, bounded local `next` |
| POST `/account/logout/` | CSRF-protected durable logout |
| GET/POST `/account/password/` | Old password, new password and confirmation Form |
| GET `/account/password/done/` | Authenticated completion page |
| GET `/api/account/csrf/` | Authenticated 204 and masked CSRF response header |
| POST `/api/account/password/` | Session/CSRF JSON command with `old_password` and `new_password` |
| GET `/api/account/openapi.json` | Authenticated OpenAPI for the actual JSON operations |

The command requires no staff role or model permission. It accepts no target ID or revision. A confirmed change atomically updates the current user's password/revision, rotates the current session, revokes that user's other sessions and records a value-free audit. The current payload and absolute session lifetime are retained; `last_login` is unchanged.

Password inputs preserve whitespace and never reappear in HTML. Failed preflight checks do not refresh or delete session rows. JSON success is 204 with a replacement session cookie; retain the existing CSRF cookie. Form success redirects to the completion page. A 503 `outcome_unknown` means the commit result is uncertain: reconcile account state before submitting another change. The command never automatically retries an uncertain write.

Forms accept URL-encoded UTF-8 input, JSON commands accept `application/json`. The body limit is 64 KiB, individual input limit 4096 bytes, and query parameters are only accepted as a single login GET `next`. Duplicate password Form values produce errors; duplicate/unknown JSON members are rejected. JSON string-limit failures are 400, body-limit failures 413.

## Optional password reset

Call the selected runtime's `PasswordResetter(identitymodel.RuntimeResetConfig{Keys: keys})` to share its session owner, verifier, password policy and byte limit. Pass the resulting owner as `sessionauth.Config.PasswordResetPersistence` and as the source of `identity.NewPasswordResetMailer`, with an explicit `mail.Sender`, From address and trusted origin. Pass the mailer and a mandatory private `ReportError` callback as `Config.PasswordReset`. The mailer's `ConfirmPath` must equal the account `BasePath` plus `/reset`. Install the account middleware as well as its routes so routing, negotiation and execution failures receive the reset privacy headers.

For explicit composition, call `project.NewAccountPasswordResetter(store, manager, verifier, identitymodel.PasswordResetConfig[YourModel]{Keys: keys, ValidatePassword: policy})`. Use the existing selected session store and its verifier, and share the creation/change password policy and byte limit explicitly. Separately constructed resetters have different in-process authorities even when their signing keys match. The explicit account Email role enables mail lookup; without it, privileged `IssueToken` and proof completion remain available but mailer construction is rejected. The account's selected password policy receives the actual typed profile with its encoded password field blank.

This owner signs the current durable account domain, key, credential, email and full LastLogin precision. It rechecks them at completion, preserves current unrelated profile/session values, updates only Password/Revision, revokes every target login session and writes a domain audit in one transaction. It never logs the target in. A self-authenticated browser is cleared; anonymous and other-account browsers rotate with proof removed. Configure token keys independently of CSRF/session keys and retain explicit fallback keys when rotating them. Rebuilding the owner does not invalidate a valid stored proof; changing the selected model/domain does.

Article's `siteapp.Config.WithPasswordReset` composes these owners together. It applies the global `WithPasswordValidators` policy plus any reset-specific validators. Sender, keys, origin and reporting are explicit; startup does not send mail. Omitting the reset configuration keeps the original route set and authenticated schema access.

| Additional route | Behavior |
|---|---|
| GET/POST `/account/reset/` | Email Form and CSRF-protected submission |
| GET `/account/reset/sent/` | Uniform request acknowledgement |
| GET `/account/reset/complete/` | Completion page and login link |
| GET/POST `/account/reset/<str:uid>/<str:token>/` | Exchange the email token for a server-side proof, then confirm the new password at `set-password` |
| GET `/api/account/reset/` | Anonymous 204 with a paired CSRF cookie and masked header |
| POST `/api/account/reset/` | JSON email request, requiring the CSRF pair and same-origin admission |
| GET `/api/account/reset/<str:uid>/` | Check the current session-bound proof and obtain a masked CSRF token |
| POST `/api/account/reset/<str:uid>/` | JSON completion with only `new_password` |

When reset is enabled, `/api/account/openapi.json` is accessible before login and also issues the anonymous CSRF pair. Existing password-change operations still require an authenticated session. `CSRFOnly` never resolves a login principal. Proof operations additionally declare `SessionCookieRequired` so generated clients send the opaque proof cookie; the reset handler validates it.

Every valid email submission receives the same Form redirect or JSON 204, including unknown, inactive or unusable accounts and delivery/infrastructure failures. This acknowledgement is not delivery confirmation or a constant-time guarantee. Private failures go to the configured reporter; sender and reporter panics cannot expose account eligibility. No automatic delivery retry occurs.

Follow the email URL in a cookie-retaining browser/client. It rotates or creates an opaque session and immediately redirects to a token-free `set-password` URL. The UID is canonical unpadded base64url for the principal ID. A raw-token POST also only establishes proof, after CSRF checks. JSON completion never accepts a raw token. Missing, expired, malformed, wrong-target or consumed proof gives an invalid-link page or JSON 403 `invalid_reset_link`. All reset responses use `Cache-Control: no-store` and `Referrer-Policy: no-referrer`.

Form confirmation applies required/mismatch/password-policy ordering without redisplaying passwords; the JSON command does not accept a confirmation field. Final proof, session and credential checks precede an atomic password/revision change, target-session revocation, proof cleanup and audit. No automatic login occurs and `last_login` stays unchanged. An existing target login session is cleared; anonymous or other-user sessions rotate with their latest non-proof payload and original absolute lifetime. Completion preserves its independent CSRF cookie. Safe API requests that omit that cookie may receive a new pair, which the client must retain before its next command.

A completion 503 `outcome_unknown` publishes no replacement session cookie and must not be automatically retried. The two-DB tests own actual rollback/unknown effects; the independent generated client additionally verifies the typed response and single-request behavior.

[ADR-0076](../../docs/adr/0076-credential-snapshots-and-session-binding.md) records the pinned Django comparison and intentional atomicity differences. [Validation evidence](../../docs/status/TEST_EVIDENCE.md) separates local, generated-client and Hosted verification. Other authentication providers and the complete UserCreationForm contract remain separate lifecycle work.

## 계정 화면

로그인·비밀번호 변경·재설정은 [타입이 있는 계정 화면](account.templ)을 사용한다. 폼은 비밀 입력을 다시 표시하지 않으며, 렌더링을 마친 뒤에 보안 헤더와 현재 세션의 CSRF 쿠키를 전송한다. 앱 사용자는 체크인한 Go 소스로 빌드한다. 이 저장소에서 화면을 수정하면 `make templ-generate`와 `make templ-check`를 실행한다. 둘 다 go.mod에 고정한 templ 도구를 사용한다.
