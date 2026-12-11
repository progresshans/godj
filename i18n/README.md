# 요청 언어

`i18n.NewLanguages`로 앱이 제공하는 언어, 기본 언어, 선택적인 언어 쿠키 이름을 구성한다. 설정은 기동 시 검증하고 복사한다. `Select`는 언어 쿠키, 브라우저의 `Accept-Language`, 기본 언어 순서로 지원 태그를 찾는다. 계정 설정을 쓰는 경로에서는 `SelectForUser`가 앱에서 읽은 선호값을 먼저 확인한다. 이 경로의 방문자에게 저장된 설정이 없으면 선호값으로 빈 문자열을 넘긴다.

```go
languages, err := i18n.NewLanguages(i18n.Config{
    Default: "en", Supported: []string{"en", "ko"}, CookieName: "godj_language",
})
if err != nil {
    return err
}
```

GoDj 화면에서는 `languages.Select(request.HTTP())` 또는 `languages.SelectForUser(request.HTTP(), preferred)`로 선택한 `Tag()`를 뷰와 메시지 카탈로그에 전달한다. 완성한 응답에는 `response.WithHeaders(selected.Headers(response.Header()))`를 적용한다. 표준 Go 핸들러에서도 동일한 `*http.Request`로 선택할 수 있다. [내장 계정 화면](../identity/account/render.go) · [두 언어와 시간대를 동시에 사용하는 HTTP 예제](languages_test.go)

같은 가중치에서는 먼저 요청한 언어를 쓴다. 정확한 태그, 중국어 지역 태그의 간체·번체, 일반 태그와 지원 지역 변형을 순서대로 확인한다. 와일드카드에서는 기본 언어를 선택한다. 고정 Django 6.1과 같이 `q=0`도 마지막 순위로 고려하므로 `ko;q=0`만 있으면 지원 중인 한국어를 선택한다. 형식이 잘못된 목록은 기본 언어를 쓴다. 여러 헤더 줄을 합쳐 500바이트를 넘으면 그 안에 끝난 항목까지만 읽는다. [Django 관측 원본](testdata/django61-language.json)

`Headers`는 기존 헤더를 복사해 `Content-Language`와 `Vary: Accept-Language`를 설정한다. 기존 응답 언어와 다른 Vary 항목, `Vary: *`를 보존한다. 언어 쿠키를 설정한 사이트는 쿠키 없는 첫 방문도 `Vary: Cookie`를 보낸다. `SelectForUser`는 익명 방문자와 선호값 없는 사용자에게도 `no-store`를 적용해 이 응답이 다음 사용자의 언어 선택을 가로막지 않게 한다. 사용자 시간대는 앱이 따로 선택해 모델 폼에 적용한다. [시간대 폼](../forms/model/README.md#사용자-시간대로-날짜와-시간-입력)

## 계정에 저장한 언어와 시간대

새 프로젝트에서는 로그인한 사용자가 `/account/password/`의 **Language and time zone** 링크에서 두 설정을 바꿀 수 있다. 저장한 언어가 우선하며, 빈 값이면 언어 쿠키·브라우저·프로젝트 기본값 순서로 선택한다. 시간대에는 고정 IANA 목록의 이름을 쓴다. 빈 값이면 프로젝트가 정한 표시 시간대와 폼의 기존 입력 시간대를 따른다. [생성 프로젝트의 정책](../internal/projectscaffold/templates/internal/accounts/policy.go.tmpl) · [계정 설정 조립](../identity/account/README.md#개인-표시-설정)

같은 일정 `2026-12-11T15:04:05.123456Z`를 영어·뉴욕 계정은 12월 11일 오전 10시 4분, 한국어·서울 계정은 12월 12일 오전 12시 4분으로 읽는다. typed 화면에서 `i18n.FormatsFromContext(r.Context()).DisplayDateTime(...)`으로 표시하고, 편집할 때는 `spec.ForRequest(r.Context())`로 만든 폼에 바인딩한다. Admin은 같은 요청의 설정을 쓴다. 다른 탭에서 해석 설정을 바꾼 후 이미 열린 Admin 편집 폼을 제출하면 HTTP 409로 새로고침을 안내한다. JSON 시각은 UTC와 마이크로초를 유지한다. [일정 모델과 뷰](../conformance/runserverproduct/testdata/starteraccount/internal/site/appointments.go) · [Django 관측값](testdata/django61-account-preferences.json)

## 프로젝트 번역 카탈로그

앱은 번역할 원문을 Go나 `.templ`에서 표시한다. `Gettext`는 단수, `Pgettext`는 문맥이 있는 단수, `Ngettext`와 `Npgettext`는 수량에 따른 복수 문구를 선택한다. 문맥은 같은 원문을 쓰는 버튼과 상태를 구별할 때 쓴다. 아래 코드는 실제 도서관 예제에서 사용하는 호출이다. [Go 화면 데이터](../examples/localized/main.go) · [templ 원본](../examples/localized/desk.templ)

```go
locale := languages.Select(request.HTTP())
messages := catalog.For(locale.Tag())
action := i18n.Pgettext(messages, "catalog action", "Open")
books := i18n.Ngettext(messages, "book", "books", count)
```

`godj makemessages --project DIR --domain library`가 `DIR/locale/library.pot`를 만든다. `--locale pl`을 주면 같은 소스를 읽어 `locale/pl/LC_MESSAGES/library.po`를 초기화하거나 기존 번역·번역자 주석에 병합한다. 번역을 편집한 뒤 `godj compilemessages --project DIR --domain library --locale pl`로 MO를 만든다. 두 명령의 `--check`는 현재 파일과 비교하고 오래되거나 없으면 실패한다. 개발 환경에는 Go와 GNU gettext의 `msginit`, `msgmerge`, `msgfmt`가 필요하다. [독립 앱 실행 예제](../examples/localized/README.md) · [GNU gettext 도구](https://www.gnu.org/software/gettext/manual/gettext.html)

기본 도메인은 `messages`, 기본 소스 위치는 현재 디렉터리다. `--project`에는 앱 디렉터리나 `godj.toml` 경로를 준다. 한 앱 트리의 호출을 지정한 도메인으로 추출하므로 독립 번역을 소유하는 앱은 각 앱 디렉터리에서 실행한다. 추출기는 Go import와 별칭을 확인하고 `.templ`은 작성한 원본에서 읽는다. 원문·문맥·복수 원문은 문자열 리터럴 또는 그 연결로 작성한다. 바로 앞 줄의 `// Translators:` 주석과 원본 파일의 줄 번호가 번역자에게 전달된다. 테스트·생성 Go, `testdata`, 숨김 디렉터리, `vendor`, `node_modules`, 중첩 Go 모듈은 해당 트리의 추출 대상에서 제외한다.

앱 기동 시 `languages.LoadCatalog(ctx, localeFS, "library")`를 호출한다. `localeFS`의 루트는 `locale/`이며 `fs.Sub`로 `embed.FS`를 연결할 수 있다. 경로에는 `fr_CA`처럼 지역·문자 하위 태그를 밑줄로 연결한다. 파일을 여는 중의 오류, 잘리거나 언어가 잘못된 파일은 구성 오류로 돌려준다. 성공한 카탈로그는 읽기 전용이며, 요청마다 디스크에 접근하지 않는다. 파일을 바이너리에 포함하면 배포 환경에서 gettext나 Python을 설치할 필요가 없다.

요청 언어의 파일과 상위 언어 파일, 프로젝트 기본 언어와 그 상위 파일 순서로 메시지를 찾는다. 각 파일은 자신의 `Plural-Forms`를 사용한다. `Npgettext`에서 해당 문맥이 모두 빠지면 Django처럼 문맥 없는 복수 번역도 찾는다. `Pgettext`에서 문맥이 빠지면 원문을 표시한다. 마지막에는 수량 1에서 단수 원문, 그 밖에는 복수 원문을 반환한다. `%`는 원문 그대로 전달하며 숫자·날짜 표시와 HTML 이스케이프는 호출 지점에서 담당한다. [Django 실제 관측](../examples/localized/testdata/django61-catalog.json)

지원 파일은 UTF-8 GNU MO revision 0이다. 카탈로그 한 파일은 16 MiB, 항목은 65,536개, 복수 형태는 64개, 복수 수식은 1,000바이트까지 읽는다. 카탈로그에 선언한 정수 비교·논리·산술·조건 수식을 정확한 정수로 평가한다. 정의할 수 없는 결과나 범위 밖의 번역 슬롯은 다음 카탈로그로 넘긴다. [고정 Django 전체 언어의 복수 규칙 관측](../internal/gettextcatalog/testdata/django61-plurals.json)

## 폼의 지역별 숫자와 날짜

요청에서 고른 언어와 표시 시간대를 모델 폼에 전달한다. `GroupThousands`의 기본값은 false다. true이면 입력과 표시가 같은 천 단위 구분 규칙을 사용한다.

```go
selection := languages.Select(request)
formats := i18n.FormatsFor(selection.Tag(), i18n.FormatOptions{GroupThousands: true})
spec, err := base.WithFormats(formats).InTimeZone(userZone)
if err != nil {
	return err
}
bound, err := formmodel.BindInstance(ctx, manager, spec, data, &row, formmodel.PostClean{})
```

프랑스어 폼에서 `1 234,50`과 `11/12/2026`은 금액 `1234.50`과 2026년 12월 11일이다. 프랑스어 캐나다의 기본 날짜 입력은 `2026-12-11`이다. 템플릿은 각 필드의 `InputText(initial)`로 편집할 값을 얻는다. 잘못된 제출은 사용자가 쓴 문자를 다시 표시한다. 선택값과 숨겨진 관계 키는 정규 문자열로 전달한다.

Admin에 적용할 때는 표준 HTTP 핸들러를 장착한다. 이 핸들러는 `Content-Language`와 `Vary`를 설정한다. 모델 편집과 최종 쓰기 직전 재검증, 액션 폼과 formset은 같은 요청의 형식을 사용한다.

```go
mux := http.NewServeMux()
mux.Handle("/admin/", languages.FormHandler(i18n.FormatOptions{GroupThousands: true}, app))
mux.Handle("/", app)
```

브라우저가 프랑스어를 요청해도 특정 경로가 한국어 독자를 위한 응답을 반환할 수 있다. 그 화면이 `Content-Language: ko`를 지정하면 GoDj는 미들웨어의 임시 기본값을 교체한다. 응답이 여러 독자 언어를 명시했으면 모두 보낸다. `Vary`는 언어와 쿠키 외에 사이트가 지정한 항목도 포함한다. [실제 HTTP 예제](../web/http_handler_test.go) · [HTTP의 Content-Language](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.5)

숫자·날짜·시간 형식은 고정 Django 6.1의 언어와 지역 설정에서 생성한다. 지역별 항목이 없으면 상위 언어, 등록된 언어가 없으면 Django 전역 형식을 사용한다. 언어별 날짜와 시간의 입력 순서를 따르고 C locale의 월·요일 이름을 해석한다. 입력 위젯은 초와 마이크로초를 복원할 수 있는 형식을 선택한다. 시계가 반복되는 시간대에서는 ISO 오프셋으로 두 순간을 구별한다. Admin 읽기 화면의 기본 시간대는 UTC다. JSON API와 DB는 정규 숫자·날짜·UTC 순간을 사용한다. [지원 형식의 출처](../NOTICE.md#form-locale-data) · [실제 브라우저 제출](../examples/helpdesk/testdata/browser/localized_form_probe.js)

## 읽기 화면의 날짜와 시간

독자가 보는 날짜는 `DisplayDate`의 `LongDate`, `ShortDate`, `YearMonth`, `MonthDay` 중에서 고른다. `DisplayTime`은 시간대가 없는 시계값에 적용한다. 폴란드어의 2026년 12월 11일은 `11 grudnia 2026`이고, 같은 날의 연월 표시는 `Grudzień 2026`이다.

```go
zone, err := timezone.Parse("America/New_York")
if err != nil {
    return err
}
formats := i18n.FormatsFor(selection.Tag(), i18n.FormatOptions{DisplayZone: zone})
due, err := formats.DisplayDateTime(deadline, i18n.LongDateTime)
if err != nil {
    return err
}
```

`DisplayDateTime`은 순간을 지정한 IANA 시간대로 옮긴 뒤 해당 언어의 긴 형식 또는 `ShortDateTime`으로 표시한다. `due.Text`는 독자가 읽을 문자열, `due.Zone`과 `due.Offset`은 적용한 지역과 UTC 오프셋이다. `due.HTMLDateTime`은 HTML의 밀리초 정밀도에 맞고 `due.UTC`는 모델의 마이크로초를 보존한다. 도서관 예제는 두 값을 각각 `<time datetime>`과 `data-value`에 넣는다. [실행 가능한 도서관 창구](../examples/localized/README.md) · [HTML 시간 속성](https://html.spec.whatwg.org/multipage/common-microsyntaxes.html#times)

Admin의 `FormHandler`에 같은 `DisplayZone`을 넘기면 목록과 조회 권한으로 연 상세 화면에 적용된다. 폼 입력 시간대는 모델 폼의 `InTimeZone`으로 지정한다. UTC 연도 1~9999에 들어가는 값이 지역 시간에서 이 경계를 넘으면 공개 표시 API는 `ErrDisplayRange`를 반환하고 Admin은 저장된 UTC를 명시해 보여준다. [Admin 조회 검사](../admin/calendar_display_test.go) · [Django의 지역 형식](https://docs.djangoproject.com/en/6.1/topics/i18n/formatting/)

## 폼 검증 오류 표시

앱을 시작할 때 `forms.LoadErrorCatalog(ctx, languages, projectLocales)`로 검증 문구를 읽는다. `projectLocales`에는 프로젝트의 `locale/`를 루트로 하는 `fs.FS`를 준다. 번역을 추가하지 않는 앱은 `nil`을 쓴다. 같은 카탈로그를 `admin.SiteConfig.ValidationMessages`에도 전달할 수 있다. 일반 폼은 요청에서 고른 언어와 실제 위반을 함께 표시한다.

```go
messages := validationCatalog.For(languages.Select(request.HTTP()).Tag())
for _, violation := range bound.Errors().All() {
    shown := spec.ErrorMessage(messages, violation)
    // shown.Text와 shown.Language를 화면에, violation.Code()를 오류 식별자에 사용한다.
}
```

예를 들어 프랑스어에서 같은 `invalid` 코드라도 Decimal 필드는 `Saisissez un nombre.`, Date 필드는 `Saisissez une date valide.`를 돌려준다. 필드별로 `forms.WithErrorMessage("required", func(m i18n.Messages) i18n.Translation { return i18n.Translate(m, "Enter the number of books.") })`를 지정할 수 있다. 프로젝트의 원문으로 대체된 경우 `Language`는 `language.Und`이며 앱에서 원문 언어를 지정할 수 있다.

프로젝트 번역은 `fr_CA/LC_MESSAGES/validation.po`처럼 언어별로 작성해 `godj compilemessages --project DIR --domain validation --locale fr-CA`로 컴파일한다. 기본 오류의 원문과 복수 매개변수는 [검증 문구 목록](../forms/locale/validation.pot)에서 찾을 수 있다. 캐나다 프랑스어를 요청하면 그 지역의 프로젝트 번역, 내장 번역 순서로 확인하고 프랑스어와 앱 기본 언어에서도 같은 순서를 적용한다. 정수 한도·자릿수·폼 개수는 해당 메시지에 지정된 이름으로만 표시한다. 비밀번호나 임의의 진단 매개변수는 문장에 넣지 않는다. [독립 앱의 필드 정의](../examples/localized/main.go) · [Django 비교 검사](../forms/messages_test.go)

## Admin 화면의 언어

내장 Admin은 로그인·목록·추가·편집·조회·삭제·이력 화면과 검색·인라인의 브라우저 안내를 영어, 한국어, 프랑스어, 폴란드어로 제공한다. 기본 사이트는 `godj_language` 쿠키, `Accept-Language`, 영어 순서로 언어를 선택한다. 이미 `Languages.FormHandler`나 `i18n.WithFormats`로 요청의 언어와 형식을 설정한 경우에는 그 언어를 사용한다. 기동 시 읽은 카탈로그를 요청 간에 공유하며 활성 언어는 요청마다 선택한다.

프로젝트는 `admin.SiteConfig.Languages`에 언어 정책을, `LocaleFS`에 프로젝트의 `locale/` 파일시스템을 넘길 수 있다. 같은 지역에서는 프로젝트 번역을 먼저 확인한 뒤 내장 번역, 상위 언어, 프로젝트 기본 언어를 차례로 확인한다. 예를 들어 `fr_CA/LC_MESSAGES/admin.po`에서 `Save`를 `Enregistrer la fiche`로 지정하면 다른 버튼은 내장 프랑스어를 쓴다. `godj compilemessages --project DIR --domain admin --locale fr-CA`로 컴파일한다. 모델·필드·업무 액션에 프로젝트가 붙인 이름과 실제 레코드 값은 프로젝트가 소유한다. 자체 templ 컴포넌트는 `i18n.Gettext(admin.InterfaceMessages(ctx), "Code is normalized when saved.")`처럼 같은 요청의 번역을 사용할 수 있다. [독립적인 프로젝트 번역](../admin/testdata/browser/locale/fr_CA/LC_MESSAGES/admin.po) · [기본 문구와 이름 있는 매개변수](../admin/locale/admin.pot)

```go
locales, err := fs.Sub(embedded, "locale")
if err != nil {
    return err
}
config.Languages = languages
config.LocaleFS = locales
site, err := admin.NewSite(config)
```

문서의 `lang`는 실제 Admin 카탈로그의 언어다. 요청 언어용 카탈로그가 없으면 대체 언어를 표시한다. 폼 오류와 달력 값은 각자의 카탈로그와 표시 형식을 따른다. 숫자·날짜 입력 형식과 사용자 시간대도 바꾸려면 [폼의 지역별 형식](#폼의-지역별-숫자와-날짜)을 구성한다. Admin의 언어 선택은 API의 키·값, 폼 제출 이름, 저장값, 권한 판정에 쓰는 식별자를 바꾸지 않는다. [브라우저에서 검색·행 추가·언어 전환](../admin/testdata/browser/interface_probe.js)
