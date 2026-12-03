# ADR-0043: Safe Template Runtime and Shared Model Form Validation

> 결정 이유를 보존한 기록이다. 현재 API·지원 범위는 [현행 아키텍처](../ARCHITECTURE.md)와
> [구현 현황](../status/IMPLEMENTATION_MATRIX.md)를 따른다. 옛 내부 파일 구성·단계별 검증 절차는 현재 호환 요구가 아니다.
> 당시의 전체 기록과 실행 증거는 [고정 원문](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/adr/0043-safe-template-and-model-form-validation.md)에 있다.

- 상태: Accepted
- 날짜: 2026-08-24
- 관련 work/contract: [GDJ-0043](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0043-safe-template-validation-session-auth-and-article-admin.md), WEB-021..027, FRM-001..005, Q-014, M5/M6
- 선행 결정: [ADR-0001](0001-schema-ir-as-canonical-source.md), [ADR-0002](0002-codegen-generics-runtime-metadata.md),
  [ADR-0038](0038-minimal-web-core-request-lifetime-and-representation.md)
- 대체하는 ADR: 없음

## 맥락

Current Article Web slice는 app-owned DTO를 Go `html/template`로 render합니다. 이 경계는 generated wrapper와 lazy state를
renderer에서 분리하지만 GoDj project의 reusable template language, inheritance, form validation 또는 CSRF slot은 제공하지
않습니다. Admin을 app마다 직접 작성하면 template, model metadata, validation과 HTML field order가 서로 다른 두 번째 schema
원본을 만들게 됩니다.

Django template resolver는 일부 zero-argument callable을 자동 호출합니다. Go에서 같은 behavior를 reflection으로 복제하면 public
method set, network/DB I/O와 mutation을 template text가 암묵적으로 실행할 수 있습니다. 반대로 Go `html/template`의 arbitrary
method/FuncMap 표면을 그대로 export하면 Q-014를 해결하지 못합니다.

Current Schema IR은 field declaration order, kind, nullability, max length와 typed default를 이미 정규화합니다. Generated
`ArticleCreate`/`ArticlePatch`는 type-safe하지만 private field state 때문에 generic runtime form이 reflection 없이 직접 조작할 수
없습니다. 따라서 structural validation과 typed persistence conversion의 소유권을 분리해야 합니다.

## 결정 기준

- Template text가 arbitrary Go method/function/I/O를 실행하지 않는 안전한 기본값
- Context-aware HTML escaping과 explicit, 좁은 safe-value capability
- Startup parse failure와 bounded runtime resource use
- Schema IR을 Form/Admin structural metadata의 유일한 원본으로 사용
- Stable machine error code/order와 renderer-owned human message
- Bound/unbound, cleaned/initial/changed semantics와 invalid-write I/O 0
- Generated typed Create/Patch API와 import graph 보존
- Django 6.1 semantic comparison과 intentional difference의 명시적 분류

## 고려한 선택지

### Go `html/template`와 arbitrary DTO/method를 public API로 노출

빠르지만 DTL 사용자 경험이 없고 callable/FuncMap이 project마다 달라집니다. Template에서 application method를 암묵적으로 실행할
수 있으므로 채택하지 않습니다.

### Django callable resolver를 reflection으로 복제

Reference 결과에는 가깝지만 Go method의 context/error/mutation boundary를 숨깁니다. `alters_data` 같은 Python-specific marker를 Go
method에 재설계해야 하고 새 I/O 권한 표면이 생기므로 채택하지 않습니다.

### Generated Form type와 autosave를 즉시 codegen

Static API는 강하지만 current generated ABI와 publication bundle을 넓히고 field/widget/form lifecycle을 검증하기 전에 ABI를
고정합니다. 첫 slice에는 채택하지 않습니다.

### Closed value template와 IR-derived structural form

Template resolver는 명시적 immutable value만 읽고, form은 normalized metadata로 구조를 만들며 app-owned typed closure가
generated mutation으로 변환합니다. 현재 lower-layer ABI를 바꾸지 않으므로 이 선택지를 bounded 결정으로 채택합니다.

## 결정

1. `templates` package는 startup에서 `fs.FS` source를 parse하고 immutable concurrent-safe `Engine`을 게시합니다. Unknown
   grammar/filter/tag, duplicate/unclosed inheritance block, invalid name/path와 cap 초과는 structured error로 fail-closed합니다.
   여러 소스에서 같은 이름을 찾으면 선언 순서에서 처음인 파일을 선택한다. 프로젝트 부분 템플릿을 포함하는 기본 화면도 같은 선택을 사용한다.
   파일을 변경한 뒤 새 엔진을 구성하며, 부분 컴파일 결과를 요청에 노출하지 않는다. [사용 경로](../DEVELOPER_EXPERIENCE.md#프로젝트의-admin-템플릿-교체)
2. Resolver 입력은 String, Boolean, Integer, List, Object, Null과 trusted-code-only SafeHTML의 closed immutable value입니다.
   Raw `any`, reflection, generated model, `template.HTML`, caller FuncMap과 arbitrary method/function invocation은 받지 않습니다.
   Object key의 underscore/private 접근도 거부합니다. Dotted Object lookup은 공개 `Value.Member`가 제공하는 closed member
   의미일 뿐 Go struct attribute/property/method fallback이 아닙니다.
3. First language subset은 variable/dotted lookup, `if`, `for`/`empty`, `extends`/`block`, `include`, closed
   `default`/`length`/`lower`, URL reverse와 CSRF capability입니다. Autoescape가 기본이며 SafeHTML만 escape를 생략합니다.
4. Parse tree depth/node count, include/inheritance depth, loop item count, context depth와 rendered bytes에 explicit cap을 적용합니다.
   Context cancellation은 render를 중단하고 partial output을 publish하지 않습니다.
5. `validation`은 stable `Field`, `Code`, ordered `Params`와 immutable Errors를 소유합니다. Exact localized prose/HTML은 contract가
   아니며 renderer가 code를 표시 문구로 변환합니다.
6. `forms`는 immutable Spec과 Data를 bind해 Bound/Valid/Errors/Cleaned/Initial/Changed를 제공합니다. Unbound form은 validation
   error를 만들지 않고 bound-empty는 required rule을 실행합니다. Field와 cross-field validator는 DB I/O를 소유하지 않습니다.
7. `forms/model`은 normalized `ir.Model`의 declaration order, kind/Blank/nullability/default/max length를 structural field spec으로
   투영합니다. Auto primary key는 editable field가 아니고 unsupported kind/override는 startup error입니다.
   Nullable Boolean은 `NullBooleanSelect`로 투영하며 unknown/true/false를 null/참/거짓으로 구분합니다. 고정 Django 6.1의
   widget 입력처럼 `true`·`True`·`2`는 참, `false`·`False`·`3`은 거짓이고 생략·나머지 입력은 null입니다. Trim/lower를
   적용하지 않으며 중복 scalar 입력은 기존 GoDj 규칙대로 거부합니다. Required checkbox의 "참이어야 함"은 nullable
   선택에 적용하지 않습니다. 반드시 결정하게 하려면 null을 거부하는 pure validator를 명시합니다. Default는 초기값이며
   bound 입력 생략을 덮어쓰지 않습니다. Admin의 초기값·snapshot·재검증에서도 null을 false로 바꾸지 않습니다.
   독립 관찰과 실제 소비자 범위는 [GDJ-0086](../../work/0086-nullable-boolean-models.md)을 따릅니다.
   Blank와 모델 candidate 후처리는 [ADR-0080](0080-model-blank-policy-and-form-post-clean.md)이 보완합니다. Standalone
   Spec의 cleaned data와 모델 default 후보를 구분하며 Form field 오류는 후속 cross-validator의 cleaned data에서도 제외합니다.
8. Persistence는 Form core가 소유하지 않습니다. Article adapter가 typed cleaned accessor를 generated `NewArticleCreate`와
   `ArticlePatch`에 명시적으로 연결하고 Manager Create/Update를 호출합니다. Reflection, dynamic field assignment와 generic autosave는
   추가하지 않습니다.
9. WEB-022 Django attribute/dictionary precedence probe와 WEB-027 callable observation은 GoDj closed Value 결과와 실제로
   다릅니다. Oracle을 완화하지 않고 `DEV-0003`의 exact result/metric 차이만 reviewed `deviation`으로 고정합니다.
   WEB-027의 정적 검사는 요청 값·컨텍스트·렌더링 인수와 결과에서 함수, `any`, 빈 인터페이스와 reflection을 거절합니다. 엔진 생성 시 선언하는 필터와 단순 태그의 콜백 타입을 검사합니다.

## 결과

- Template와 Form/Admin은 runtime metadata를 재해석한 별도 schema가 아니라 normalized IR을 사용합니다.
- Template text의 권한이 순수 value resolution/rendering으로 제한되고 application I/O는 handler의 explicit context/error 경계에 남습니다.
- Generated ABI 변경 없이 첫 ModelForm user flow를 만들 수 있지만 app마다 typed persistence closure가 필요합니다.
- Django callable auto-call과 exact HTML/widget output은 호환되지 않을 수 있으며 decision/deviation을 명시해야 합니다.
- Full DTL/custom extension과 generated Form API는 후속 decision입니다.

## 의도적으로 결정하지 않은 것

- 사용자 정의 블록 태그, 임의 Go 함수 호출, 비동기 렌더링과 스트리밍
- Template cache invalidation/watch/reload, filesystem override precedence와 i18n
- Multipart/file upload, 임의 custom widget, FormSet, localization와 generic ModelForm autosave
- Generated Form types, Serializer public API와 API validation error format
- Full Django error messages, DOM/HTML whitespace와 widget class parity

## 등록 필터의 신뢰 경계

GDJ-0141에서 애플리케이션이 엔진 생성 시 선언한 Go 필터를 허용한다. 템플릿 파일에서 이름을 불러온 위치에 콜백을 고정하므로 다른 엔진·템플릿·렌더링 요청의 등록 상태에 의존하지 않는다. 콜백 경계로 나가는 반복문 값은 그 시점의 위치를 보존한다. 반환값은 닫힌 값 모델과 렌더링 예산으로 검증하고 HTML의 신뢰 여부는 반환 타입의 명시적 선택을 따른다. 단순 태그도 같은 결과 검증과 오류 정책을 사용한다. 인수의 선언을 엔진 생성 시 복사하고, 호출에서 지정한 값만 불변 객체로 전달한다. 요청 값의 점 조회에는 이 선언이나 콜백을 실을 수 없다. 사용자 정의 블록 태그와 로더 선택은 T1의 후속 범위다. [현행 계약](../../work/0141-template-language-and-extensions.md#애플리케이션이-등록하는-필터) · [실제 소비자](../DEVELOPER_EXPERIENCE.md#go-필터를-템플릿에서-사용)
