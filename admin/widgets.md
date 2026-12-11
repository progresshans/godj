# Admin 위젯

모델 폼의 필드가 표시할 입력 컨트롤은 `formmodel.WithWidgetControl("asset_code")`로 선택한다. 일반 폼에서는 `forms.WithWidgetControl`을 쓴다. 사이트를 만들 때 같은 이름과 기본 위젯 종류, 렌더 함수를 등록한다.

```go
admin.WidgetConfig{Entries: []admin.WidgetControl{
    {Name: "asset_code", Widget: forms.TextInput, Render: assetCode},
}}
```

`assetCode(f admin.FieldView)`는 `templ.Component`를 반환한다. 컴포넌트는 개별 요청의 필드 이름, 값, 접근성 ID, 입력 가능 여부와 오류를 받는다. 표준 마크업을 재사용하려면 컴포넌트 안에서 `@admin.DefaultControl(f)`를 호출한다. 사이트는 라벨, 오류 메시지, 관계 검색, 파일 재선택 및 clear 처리를 담당한다. 필드의 검증·정규화·저장 경로는 모델 폼의 선언을 따른다. 비밀번호와 숨김 컨트롤의 교체는 등록 시 거부한다. [실행 가능한 입력 컴포넌트](../codegen/consumertest/testdata/admincollection/widgets.templ) · [실제 소비자 등록](../codegen/consumertest/testdata/admincollection/runtime_test.go)

홈 화면의 제목은 `SiteConfig.Title`로 지정한다. 제목 마크업을 교체할 때는 `SiteConfig.Heading`에 컴포넌트 함수를 전달한다. [Article의 제목 컴포넌트](../examples/article/internal/siteapp/heading.templ)
