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
