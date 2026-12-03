# GDJ-0141 템플릿 언어와 확장

[T1](../docs/EXECUTION_PLAN.md#모델-성장과-사용자-표현)은 F1의 모델 폼에 이어, 안전한 값으로 실제 앱 화면을 구성하는 템플릿 언어와 Go 확장 경계를 다룬다. 현재 엔진은 파일시스템에서 소스를 읽고 상속·포함 그래프를 구성한 뒤 여러 요청에서 공유한다. 한 요청의 값, 출력 한도와 취소는 렌더링 호출이 소유한다. [기존 안전 경계](../docs/adr/0043-safe-template-and-model-form-validation.md) · [공개 엔진](../templates/engine.go)

## T1 수용 항목

아래 이름은 Django 6.1의 기본 라이브러리에서 관측했다. 표는 기능별로 확인할 공개 동작을 정한다. 이번 반복문 변경의 구현과 실행 근거는 [목록과 중첩 범위](#목록과-중첩-범위)에 있다. 다른 문법은 구현 위치·실제 소비자·검증 커밋을 연결할 때까지 열린다.

| 요구 | 대상 | 공개 경로에서 대조할 동작 |
|---|---|---|
| T1-01 분기·반복·지역 값 | 태그 `if`, `for`, `with`, `firstof`, `regroup` | Helpdesk 폼과 집계에서 빈 목록, 중첩된 반복, 대체값, 정렬된 연속 그룹, 별칭이 보이는 범위를 확인한다. |
| T1-02 렌더링별 상태 | 태그 `cycle`, `resetcycle`, `ifchanged` | 같은 템플릿의 반복·중첩·포함에서 순환 위치와 이전 값을 비교한다. 같은 엔진에 동시 요청을 보내 각 요청의 첫 행을 확인한다. |
| T1-03 상속·부분 렌더링 | 태그 `extends`, `block`, `include`, `partialdef`, `partial` | Article의 기본 화면을 덮어쓰고 부모 내용과 부분 템플릿을 렌더링한다. 이름 선택, 입력 격리, 누락·순환의 원본 위치를 확인한다. |
| T1-04 원문·진단 출력 | 태그 `comment`, `verbatim`, `templatetag`, `spaceless`, `lorem`, `debug` | 공개 렌더러로 구분 문자와 주석, 태그 사이 공백, 예시 텍스트의 길이·형식, 디버그 출력에 노출되는 값을 확인한다. |
| T1-05 블록 출력과 신뢰 | 태그 `autoescape`, `filter` | 중첩된 블록 안팎에서 일반 문자열과 신뢰한 HTML을 함께 렌더링하고 브라우저가 해석한 텍스트와 요소를 비교한다. |
| T1-06 요청 기능 | 태그 `url`, `csrf_token`, `csp_nonce_attr`, `querystring` | 실제 요청의 경로 인수, 다중 쿼리 값과 제거, CSRF 토큰, 문서별 nonce를 확인한다. 요청 기능을 제공하지 않은 경우의 결과도 비교한다. T1과 C2가 연결을 맡는다. |
| T1-07 시간과 비율 | 태그 `now`, `widthratio` | 고정 시각을 다른 시간대로 표시하고 비율·반올림·0 분모의 표시와 대입을 비교한다. 시간대·표시 규칙은 L1과 검증한다. |
| T1-08 Go 라이브러리 | 태그 `load` 및 필터·단순 태그·블록 태그 등록 | 외부 앱이 이름을 등록하고 파일별로 선택한다. 인수, 본문과 대입, 호출 오류, 반환값의 신뢰·수명과 동시 렌더링을 확인한다. |
| T1-09 결측값과 컬렉션 | 필터 `default`, `default_if_none`, `dictsort`, `dictsortreversed`, `first`, `join`, `last`, `length`, `make_list`, `random`, `slice` | 집계와 목록 화면에서 결측·null·빈 값·0, 정렬과 유니코드 순회를 비교한다. 무작위 선택은 빈 입력과 결과가 원래 목록에 속하는지 확인한다. |
| T1-10 텍스트 변환 | 필터 `addslashes`, `capfirst`, `cut`, `lower`, `phone2numeric`, `slugify`, `title`, `upper`, `wordcount` | 유니코드, 빈 문자열, 따옴표가 있는 모델 값을 페이지에 표시하고 변환된 문자와 HTML 이스케이프를 대조한다. |
| T1-11 텍스트 배치·축약 | 필터 `center`, `linenumbers`, `ljust`, `pprint`, `rjust`, `stringformat`, `truncatechars`, `truncatewords`, `wordwrap` | 여러 줄의 본문에 폭·길이·서식 인수를 적용하고 공백, 경계 길이, 잘못된 형식과 출력 한도를 대조한다. |
| T1-12 HTML·스크립트 값 | 필터 `escape`, `escapejs`, `escapeseq`, `force_escape`, `json_script`, `safe`, `safeseq` | 값의 출처와 출력 문맥을 구분해 DOM의 텍스트·요소·JSON 값을 확인한다. 재결합과 중첩 출력에서 이스케이프가 적용되는 횟수도 비교한다. |
| T1-13 HTML 구조와 URL | 필터 `iriencode`, `linebreaks`, `linebreaksbr`, `striptags`, `truncatechars_html`, `truncatewords_html`, `unordered_list`, `urlencode`, `urlize`, `urlizetrunc` | 줄·목록과 링크가 들어간 본문을 렌더링해 HTML 구조, 보이는 원문, 링크 대상과 URL 인코딩을 비교한다. |
| T1-14 산술과 숫자 형식 | 필터 `add`, `divisibleby`, `filesizeformat`, `floatformat`, `get_digit` | 모델 수치와 숫자 문자열의 연산·형 변환, 부호·자리수·반올림과 잘못된 입력을 비교한다. 지역화된 숫자 형식은 L1과 검증한다. |
| T1-15 날짜와 언어별 표시 | 필터 `date`, `pluralize`, `time`, `timesince`, `timeuntil`, `yesno` | 같은 모델 값을 둘 이상의 지원 locale·시간대에서 렌더링하고 경계 시각, 단·복수, 참·거짓·null을 비교한다. L1이 언어·시간대 자료를 제공한다. |
| T1-16 소스·캐시 수명 | 파일시스템 소스 선택과 앱별 컴파일 결과 | 프로젝트·앱·기본 소스가 같은 이름을 제공할 때 선택한 파일을 확인한다. 동시 첫 사용, 컴파일 실패 뒤 재시도와 직전 정상 엔진의 렌더링을 확인한다. |
| T1-17 오류·실행 한도 | 공개 엔진의 생성과 렌더링 | 이름·행·열, 큰 입력의 취소와 출력·깊이·순회 한도, 실패 시 부분 출력, 동시 호출의 값과 요청 기능을 확인한다. |

독립 비교는 [Django 등록 관측](../conformance/runners/django/template_language_inventory.py)과 고정한 실제 렌더링을 사용한다. 앱은 [공개 엔진](../templates/engine.go)으로 구성하고, DB에서 읽은 값이나 브라우저의 해석이 결과를 바꾸는 항목은 해당 앱에서도 확인한다.

## 언어 목록과 검증 책임

Django 6.1의 기본 엔진은 태그 28개와 필터 57개를 등록한다. 등록 이름 전체와 각 라이브러리 소스의 SHA-256을 고정했다. 같은 이름의 세부 문법과 입력 타입은 별도로 대조한다. [전체 등록 목록](../templates/testdata/django61-builtins.json) · [기준 관찰기](../conformance/runners/django/template_language_inventory.py) · [Django 기본 태그와 필터](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/)

| Django 라이브러리 | GoDj의 현재 공개 동작 | 후속 소유자와 검증 |
|---|---|---|
| `defaulttags`의 태그 25개 | `if`의 경로·부정, `for`의 단일 목록과 빈 분기, `with`의 지역 이름, `url`의 인수 없는 이름 역변환, `csrf_token`의 요청별 토큰을 렌더링한다. `load`는 등록한 라이브러리의 태그와 필터를 각 파일에 연결한다. `firstof`는 첫 참값을 출력하거나 렌더링된 텍스트를 지역 이름에 저장한다. | 나머지 18개 이름과 기존 태그의 더 넓은 문법은 T1에서 결정한다. `cycle`·`ifchanged`의 렌더링별 상태를 실제 화면에 대조한다. `now`의 시간대는 L1과, `querystring`·`csp_nonce_attr`의 요청 값은 웹 계층과 함께 다룬다. |
| `loader_tags`의 태그 3개 | `block`, `extends`, `include`가 컴파일한 템플릿을 연결한다. 포함 대상은 정적인 이름이며, 명명한 인수와 `only`로 값을 제한할 수 있다. | 프로젝트·앱·기본 소스 순서와 파일별 선택, 교차 include/상속과 캐시 수명을 검증한다. 같은 이름의 하위 소스를 부모로 고르는 상속과 부모 블록 호출이 남아 있다. |
| `defaultfilters`의 필터 57개 | `default`와 `default_if_none`은 리터럴과 변수 대체값을 받는다. `length`는 컨테이너·문자열 길이를, `lower`는 소문자 변환을, `join`은 목록·문자열·객체 키의 결합을 제공한다. | 나머지 52개 이름과 기존 필터의 추가 문법은 T1에서 다룬다. 날짜·시간·숫자·복수 표시의 locale 조합은 L1과 함께 검증한다. |

`safe`·`safeseq`·`autoescape`와 Go 확장점에는 신뢰된 값의 출처와 렌더링 경계를 먼저 정한다. 추가 지원이나 명시적 호환성 차이를 결정할 때 해당 이름·공개 사용 경로·근거를 남긴다. 별도 로드하는 번역·시간대 라이브러리는 L1, 캐시는 K1, 정적 자원은 프로젝트와 배포 계층에 연결해 별도 목록으로 추적한다.

## 목록과 중첩 범위

반복문과 바인딩은 따옴표로 감싼 필터 인수를 하나의 값으로 읽는다. 태그 이름 뒤에도 인수 사이와 같은 공백 규칙을 적용한다. [공개 렌더러와 Django의 대조](../docs/status/TEST_EVIDENCE.md#t1-반복문-필터-인수의-따옴표와-공백)

`with`와 부분 템플릿의 명명 인수는 모두 호출한 쪽의 컨텍스트에서 평가한다. `only`는 새 값 범위를 만든다. Django 6.1의 `csrf_token` 태그는 이 범위에 토큰 값을 넘긴 경우 숨은 입력을 출력한다. GoDj에서 토큰을 제공할 권한은 `Engine.Render`에 넘긴 요청별 `Capabilities.CSRF`에 있다. 신뢰된 부분 템플릿도 이 기능을 공유하며, 같은 이름의 문자열만 넘기면 태그가 `csrf_capability_missing` 오류를 반환한다. 인용한 HTML 리터럴은 이스케이프하고, null은 빈 출력으로 렌더링하며, `endwith`에 추가 인수를 쓰면 해당 위치에서 진단한다. [고정 Django 관찰](../templates/testdata/bindings-django61.json) · [GoDj 검증](../templates/bindings_test.go)

첫 소비자는 여러 티켓 폼을 한 화면에서 편집하는 Helpdesk다. 현재 페이지의 폼과 빈 추가 행을 포함해 각 필드셋에 순번과 총수를 표시한다. 템플릿 엔진이 정순·역순 순회, 처음·마지막 행, 남은 개수, 부모 반복문과 빈 분기의 범위를 제공한다. 고정 Django의 실제 렌더링, Go의 공개 렌더러, SQLite·PostgreSQL을 사용하는 HTTP 폼을 대조했다. [개발자 사용법](../docs/DEVELOPER_EXPERIENCE.md#템플릿에서-목록의-위치-표시) · [로컬 검증](../docs/status/TEST_EVIDENCE.md#t1-반복문의-위치와-중첩-범위)

입력 검증은 실패한 값의 경로를 반환하면서 큰 목록과 문자열 안에서 요청 취소를 처리한다. 1,000행과 출력 한도를 넘는 입력에서 실제 렌더링 비용을 각각 측정했다. [취소와 비용 검증](../docs/status/TEST_EVIDENCE.md#t1-렌더링-입력-검증의-비용과-취소)

기존 Helpdesk Chromium 작업은 인증된 같은 세션으로 티켓 편집 폼에 잘못된 UUID를 제출한다. 입력 오류의 행, 필드셋의 접근 가능한 이름과 폼 ID를 다시 표시된 HTML에서 확인하고 서버 종료 후 SQLite 행과 대조한다. [브라우저 검사](../examples/helpdesk/testdata/browser/ticket_editor_errors_probe.js) · [실행과 DB 대조](../scripts/ci/helpdesk_browser.py)

## 결측값과 대체값

Helpdesk 집계는 DB의 null을 템플릿까지 전달한다. 일반 출력에서 찾을 수 없는 값은 빈칸으로 렌더링한다. `with`로 이 값을 저장하면 정의된 빈 값으로 남는다. `if`·`for`가 직접 찾지 못한 입력은 필터에 null로 전달한다. 고정 Django는 선택되지 않을 대체 인수도 먼저 평가한다. 인수 경로를 찾지 못하면 출력과 반복문에서 오류를 반환하고 조건식은 부정을 포함해 거짓이 된다. GoDj는 출력 도중 발생한 오류에 템플릿 이름과 위치를 남기고 부분 본문을 폐기한다. [개발자 사용 경로](../docs/DEVELOPER_EXPERIENCE.md#집계-값이-없을-때-표시할-문구) · [Django와 실제 공개 렌더링 비교](../templates/default_values_test.go)

## 목록의 결합과 HTML

Admin은 변경된 필드 이름을 목록으로 전달한다. `join`은 목록 순서와 문자열의 유니코드 코드 포인트를 따른다. GoDj 객체는 키를 사전순으로 제공한다. 목록 안의 null은 Django와 같이 `None`으로, null 자체를 렌더링하면 GoDj의 기존 표시인 빈칸으로 나타난다. 중첩된 목록·객체의 암시적 문자열 변환은 위치를 포함한 오류를 반환한다. [실제 앱 사용법](../docs/DEVELOPER_EXPERIENCE.md#변경-이력의-필드-목록-표시)

문자열과 결합 결과의 `lower`는 프로젝트가 고정한 Unicode 16 기본 소문자 규칙을 사용한다. U+0130은 두 코드 포인트로 확장된다. U+03A3은 앞뒤 원문의 대소문자 및 결합 기호에 따라 변환한다. 출력 한도는 변환 후의 바이트에 적용하고 `length`는 결과의 코드 포인트를 센다. [공유 구현과 유니코드 원본](../internal/unicode16/NOTICE.md) · [Django 렌더링과 출력 한도 검증](../docs/status/TEST_EVIDENCE.md#t1-유니코드-소문자와-템플릿-출력)

인용한 구분자는 일반 텍스트다. Django와 Go의 따옴표 이스케이프는 같은 글자를 표시하는 서로 다른 HTML 엔티티를 사용한다. 일반 텍스트만 결합한 결과는 `lower`를 거쳐도 한 번 이스케이프된다. 명시적으로 신뢰한 HTML을 소문자로 바꾸면 기존 GoDj 규칙에 따라 결과를 일반 텍스트로 렌더링한다. [고정 Django 관찰](../templates/testdata/join-django61.json) · [공개 렌더러 비교](../templates/join_test.go) · [두 DB와 자원 한도 검증](../docs/status/TEST_EVIDENCE.md#t1-admin-변경-이력의-필드-목록)

## 애플리케이션이 등록하는 필터

엔진 생성 시 이름이 있는 Go 라이브러리와 필터를 등록한다. 라이브러리 이름에는 점으로 구분한 공개 식별자를 쓸 수 있다. `{% load first second %}`는 순서대로 라이브러리를 불러오고 `{% load name from library %}`는 지정한 이름을 불러온다. 같은 파일에서 나중에 불러온 동명 필터는 그 다음 식부터 사용된다. 부분 템플릿과 부모·자식 템플릿은 각각 자신의 소스에서 필터를 불러온다. 등록이 잘못되거나 파일을 컴파일하지 못하면 호출자는 먼저 생성한 엔진으로 계속 렌더링할 수 있다. [Django 6.1의 등록과 사용](https://docs.djangoproject.com/en/6.1/howto/custom-template-tags/) · [고정 렌더링 관찰](../templates/testdata/libraries-django61.json)

공개 콜백이 받는 입력·인수와 반환값은 닫힌 `templates.Value`다. 순회 중인 카운터를 보관해도 그 시점의 자식·부모 위치를 읽는다. 일반 텍스트와 신뢰한 HTML의 구분은 값이 소유한다. 인용한 템플릿 인수는 일반 텍스트다. 콜백 오류·panic·유효하지 않은 결과는 부분 HTML을 폐기하고 템플릿과 위치를 알려 준다. 반환된 오류의 원인은 `errors.Is`와 `errors.As`로 확인할 수 있고 공개 메시지는 콜백의 오류 본문을 숨긴다. [확장 API](../templates/library.go) · [범위·실패·동시 요청 검사](../templates/library_test.go)

`MaxLibraryEntries`는 등록한 라이브러리·필터·태그와 태그의 선언 인수 수를 합산해 제한한다. 각 파일이 불러오는 필터는 기존 파싱 예산을 사용한다. 렌더링 한 번에 필터가 반환하는 문자열과 객체 키의 총 바이트는 `join`의 중간 HTML과 함께 `MaxOutputBytes` 안에 있어야 한다. 반환한 컨테이너의 원소 수 합은 `MaxLoopItems`, 깊이는 `MaxContextDepth`를 따른다. 결과를 순회하는 반복문도 기존의 렌더링별 순회 한도를 적용한다. 콜백 내부의 외부 작업과 할당은 등록한 애플리케이션이 소유한다. [Helpdesk의 사용 예](../docs/DEVELOPER_EXPERIENCE.md#go-필터를-템플릿에서-사용) · [Python·Go·DB·브라우저 검증](../docs/status/TEST_EVIDENCE.md#t1-등록-필터와-helpdesk-집계-표시)

WEB-027은 템플릿 값의 점 조회로 앱 함수를 호출할 수 없는 계약이다. 엔진 생성 시 `Library.Filters`의 `Filter.Apply`와 `Library.Tags`의 `SimpleTag.Apply`에서 고정 함수 타입을 등록한다. 컴파일된 엔진이 이 콜백을 보관한다. 필터 선언을 값이나 요청 인수에 다시 넣거나 다른 함수를 옆 필드에 추가하면 정적 검사가 거절한다. [검사와 반례](../conformance/runners/godj/template_registry_contract_test.go) · [필수 실행 목록](../scripts/ci/relation-required.txt)

## 내장 화면의 컴파일 결과와 소유권

Helpdesk는 관계 모델·권한·폼·템플릿을 함께 검증하는 예제 앱이다. 아래 화면은 이 앱이 실행 파일에 포함한 템플릿을 사용한다. 새 프로젝트에는 기본 앱 `site`가 등록된다. [예제 앱의 구성](../examples/helpdesk/README.md) · [초기 앱 선언](../internal/projectscaffold/templates/modeldef/apps.go.tmpl)

Helpdesk의 애플리케이션 인스턴스가 일반 화면과 편집기의 성공한 컴파일 결과를 각각 보관한다. 첫 페이지를 구성하기 전까지 파일을 읽지 않는다. 같은 프로필의 동시 첫 사용은 한 번 컴파일하고, 실패하면 다음 구성에서 다시 읽는다. 요청 값과 CSRF·URL 기능은 렌더링마다 전달한다. 다른 앱이나 프로필이 요청 상태를 공유하지 않는다. 실제 서버의 여덟 페이지 조립과 SQLite·PostgreSQL·Chromium에서 이를 확인했다. [개발자 사용 경로](../docs/DEVELOPER_EXPERIENCE.md#helpdesk-화면의-템플릿-수명) · [커밋과 실측 범위](../docs/status/TEST_EVIDENCE.md#t1-helpdesk-화면의-템플릿-수명)

## 애플리케이션이 등록하는 단순 태그

`Library.Tags`는 위치·키워드 전용·선택 인수를 선언한다. 일반 호출은 반환값을 출력하고, `as`는 현재 범위에 값을 저장한다. `if`는 호출자의 범위를 공유한다. 반복문의 대입은 그 반복 안에서 다음 행까지 보이고, 빈 분기·블록·부분 템플릿·`with`의 대입은 바깥으로 나오지 않는다. 같은 이름의 태그와 필터를 선택해서 불러오면 둘 다 연결된다. 콜백 인수의 객체는 명시한 값만 담고 보관된 반복문 위치도 호출 시점을 유지한다. `url`과 `csrf_token`은 요청 권한을 사용하는 예약 이름이다. [실제 페이지 링크](../docs/DEVELOPER_EXPERIENCE.md#go-태그로-페이지-링크-만들기) · [Django의 관측 입력·출력](../templates/testdata/simple-tags-django61.json)

인용한 HTML 인수는 GoDj에서 일반 문자열이며 직접 출력한 null은 비어 있다. GoDj는 선언된 필수 인수 누락과 위치·키워드의 중복을 컴파일 때 거절한다. 정적 부분 템플릿도 시작 때 컴파일해서 로드되지 않은 태그를 그 파일에서 진단한다. Django 6.1의 해당 사례는 렌더링 때 실패한다. [실행 대조](../templates/tag_test.go)

## 폼 오류의 기본 문구

공개 렌더러의 `firstof`는 처음 참인 식에서 평가를 멈춘다. 조회한 후보에서 필터 인수가 누락되면 렌더링 오류가 발생하며, 선택 이후의 후보는 평가하지 않는다. `as`는 렌더링된 값을 저장한다. 숨은 대입도 중간 출력 한도를 사용한다. 티켓 편집기의 필드 오류와 폼 전체 오류가 같은 기본 문구를 사용한다. [개발자 예제](../docs/DEVELOPER_EXPERIENCE.md#폼-오류의-기본-문구-고르기) · [Django·Go·두 DB와 Chromium 결과](../docs/status/TEST_EVIDENCE.md#t1-firstof의-선택과-helpdesk-폼-오류)

## 순서가 있는 템플릿 소스

`Config.Fallbacks`는 처음 전달한 파일시스템 다음에 탐색할 소스를 선언한다. 선택한 이름은 include·상속 전체에서 공유한다. 빈 파일도 선택 결과다. 선택한 파일의 읽기·구문 오류가 있으면 생성이 실패하고 이전 엔진은 요청을 계속 처리할 수 있다. 파일시스템 핸들은 엔진에 저장하지 않는다. 각 소스의 경로·파일 종류를 검사하며, 우선순위가 낮은 같은 이름의 일반 파일은 열지 않는다. [프로젝트 사용법](../docs/DEVELOPER_EXPERIENCE.md#프로젝트의-admin-템플릿-교체) · [Django·Go·두 DB·Chromium 검증](../docs/status/TEST_EVIDENCE.md#t1-순서가-있는-템플릿-소스와-article-admin)

고정 Django는 `{% extends "base" %}`가 현재 파일 이름과 같으면 다음 소스에서 부모 파일을 찾는다. 이 단계에서 GoDj의 참조는 선택된 논리 이름에 연결되며, 자신을 부모로 지정하면 소스·행·열을 가진 순환 오류가 발생한다. 이 상속과 `block.super`를 후속 범위로 추적한다.

## 남은 범위

태그와 필터마다 지원할 문법·값·오류와 실제 소비자를 정리한다. 사용자 정의 블록 태그의 본문과 요청 기능 전달은 별도로 정한다. 같은 이름의 부모 상속, 부모 블록과 렌더링별 상태를 실제 사용 경로에서 검증한다. 지역화된 표현은 [L1](../docs/EXECUTION_PLAN.md#모델-성장과-사용자-표현)에서 이어간다. 현재 T1의 Hosted 검증과 이 후속 범위가 남아 있다.

main `5ab844f4`에서 템플릿 반복 순서와 부모 반복문 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-반복-순번과-중첩-범위의-main-통합)

main `239b5a9d`에서 지역 변수와 부분 템플릿의 입력 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-지역-변수와-부분-템플릿의-main-통합)

main `2cdd1f46`에서 결측값과 Helpdesk 집계의 대체 문구 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-결측값과-집계-화면의-main-통합)

main `f57503ab`에서 Admin 변경 이력의 필드 목록 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-admin-변경-이력의-필드-목록-main-통합)

main `c91537b7`에서 Go 필터 등록과 앱별 엔진 사용 검증 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-go-필터-등록과-앱별-사용의-main-통합)

main `884d1a5c`에서 Go 확장 태그와 집계 페이지 이동 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-등록-태그와-집계-페이지-이동의-main-통합)

main `0d31f224`에서 폼 오류의 템플릿 대체값 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#t1-firstof와-폼-오류의-main-통합)
