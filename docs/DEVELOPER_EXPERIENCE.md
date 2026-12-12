# 개발 흐름

실행 가능한 시작점은 [README의 Article 예제](../README.md#article-실행)다.
아래는 현재 명령과 코드 경계를 설명한다. 제품 지원 폭은 [구현 현황](status/IMPLEMENTATION_MATRIX.md)을 따른다.
새 기능의 작성·변경·진단 편의를 평가할 때는 [개발 판단 기준](DEVELOPMENT_CRITERIA.md)을 사용한다.

설치한 도구는 `godj version` 또는 `godj version --json`으로 확인한다. 프로젝트 runtime은
공개 `version.Current()`로 자신의 GoDj dependency를 조회한다. 개발 source와 replacement의 표시 규칙은
[버전 조회](../version/README.md)를 따른다. 두 결과의 출력만으로 호환성 검증이 끝난 것은 아니다.

## 새 프로젝트

`godj startproject MODULE DIRECTORY`는 identity와 모델이 없는 `site` 앱, 선언 runner, generated runtime과
설정을 만든다. 대상의 부모 디렉터리는 있어야 하고 대상 이름은 없어야 한다. 기존 빈 디렉터리도 덮어쓰지 않는다.
고정 module에서 설치한 도구는 그 version을 사용하며 `--framework-version VERSION`으로 명시할 수도 있다.
개발 checkout은 `--framework-source PATH`로 선택한다. 설치 도구의 위치나 현재 폴더에서 dependency를 추측하지 않는다.
Compiler가 checkout에 기록한 tag/pseudo-version도 개발 source의 진단 정보이며 자동 dependency 선택에 사용하지 않는다.

README에서 만든 도구를 사용해 저장소 루트에서 실행하는 개발 예시는 다음과 같다.

```sh
"$godj_demo_dir/godj" startproject example.com/my-site ../my-site --framework-source "$PWD"
cd ../my-site
"$godj_demo_dir/godj" generate --check
"$godj_demo_dir/godj" migrations check
"$godj_demo_dir/godj" migrate
"$godj_demo_dir/godj" createsuperuser
"$godj_demo_dir/godj" runserver
```

생성 명령은 실제 generator와 runtime compile을 마친 후보를 게시한다. 기본 `site.sqlite3`의 migration과 초기 계정은
위 명시적 명령으로 만든다. `/admin/`과 `/api/identity/`는 같은 저장된 identity·권한·Session/CSRF를 사용한다.
기본 runtime은 literal loopback만 허용하며 local HTTP cookie 정책을 쓴다. 운영 network/TLS 설정은 별도 entrypoint의 책임이다.

생성된 `README.md`가 모델 선언·Admin/API 노출·DB 설정과 변경 후 명령을 설명한다. 업무 모델을 추가해도 모든 field를
자동으로 HTTP에 공개하지 않는다. `published_...` 오류는 이미 생성된 디렉터리를 의미하므로 이를 미게시로 보고 반복하지 않는다.
Source 게시와 실패 시 소유권은 [ADR-0004](adr/0004-cli-and-project-binary.md#현재-startproject-게시)를 따른다.
일반 command의 현재 사용은 아래를 따른다. 모든 프로젝트 명령은 실행 전 호환성 검사를 사용한다.
[C1](../work/0137-project-core-startup.md)에서 고정 모듈 설치, 도구·runtime·생성 ABI 호환성 검사와 reload를 검증했다.
해당 제품 커밋과 실제 실행 환경은 [C1 수용 기록](status/TEST_EVIDENCE.md#gdj-0137--projectcore-전체-원격-검증과-i1-전환)에 있다.

`godj startapp LABEL [DIRECTORY]`는 `modeldef/schema.go`와 등록 안내를 새 디렉터리에 만든다.
생략한 대상은 현재 디렉터리 아래 LABEL이다. 기존 대상은 거부하며 프로젝트 탐색·실행·DB I/O는 하지 않는다.
Label은 63자 이내의 canonical schema 이름과 portable path 규칙을 사용한다. 설치 여부는 결과의 `installed: false`로 구분한다.

Starter project에서는 `godj startapp line_items apps/line_items` 뒤 새 `modeldef`를 import하고
`modeldef/apps.go`의 `Applications()`에 그 `Definition()`을 추가한다. 기존 앱 정의를 보존한다.
이후 `generate`와 명시적 migration을 사용한다. 새 앱은 빈 상태로 등록할 수 있고 나중에 첫 모델을 추가한다.
Generated model package와 선언 package는 분리하며 Admin/API 노출과 권한은 프로젝트가 명시한다.

## 수정과 개발 서버 교체

`godj runserver [--project PATH] [--addr 127.0.0.1:8000] [--no-reload]`는 기본적으로 소스 변경을 감시한다.
Go 소스·embed 자산·module 선언·생성 manifest와 사용 중인 로컬 replacement를 검사한다. 환경은 최초 invocation의
snapshot이므로 환경 변수를 바꾸려면 서버를 다시 시작한다. `--no-reload`는 한 번 build한 앱만 실행한다.

수정한 후보의 선언/생성물 검사·build·호환성·앱 시작이 성공하고 소스가 그대로일 때 같은 주소에서 교체한다.
기존 요청은 이전 앱에서 마저 처리한다. 실패한 수정은 stderr의 `project_runserver_reload_rejected/CODE`로 표시하며
기존 정상 앱을 유지한다. 연속 수정 중 오래된 후보는 게시하지 않고 정리한 뒤 최신 소스를 준비한다.

모델 변경 뒤에는 `generate`, `makemigrations`, migration 검토, `migrate`를 직접 실행한다. Watch는 DB·계정·권한을
수정하지 않는다. Migration을 마친 뒤 소스 변경을 저장하거나 서버를 다시 시작해 실패했던 후보를 다시 준비한다.
DB 파일의 일반 저장은 rebuild를 유발하지 않는다. 앱은 현재 schema·설정·필수 resource를 Start에서 검사해야 한다.
개발 서버 교체는 이전 앱과 호환되지 않는 DB migration을 자동으로 안전하게 만들지 않는다.

앱의 공개 연결은 [`project/server.Serve`](../project/server/README.md)를 따른다. 두 외부 앱에서 처리 중인 저장,
실패 후보·연속 수정·종료와 기존 로그인·관계·현재 권한을 확인하는 실행 범위는 C1과 TEST_EVIDENCE에 유지한다.

## 사용자 관리 명령과 check

`godj commands`는 프로젝트 명령 목록을, `godj help NAME`은 인자/option 안내를 표시한다.
`godj command NAME [ARGUMENTS]`로 실행한다. 다른 프로젝트는 NAME 앞의 `--project PATH`로 선택한다.
전역 built-in 도움말은 `godj help`이며 프로젝트나 Go executable 없이 표시할 수 있다.

Starter의 `internal/commands/commands.go`는 `count-groups`를 등록한다. 같은 설정으로 DB를 열고 generated Group
manager로 저장된 그룹 수를 읽는다. 새 명령은 [`project/command`](../project/command/README.md)의 명시적
등록과 typed 인자/option, invocation별 resource opener/cleanup을 사용한다. 목록·help는 callback이나 DB를 실행하지 않는다.
`godj check`는 선언·생성물·등록과 프로젝트의 순수 configuration check를 수행한다.
`godj check --list`로 선택 가능한 I/O 검사를 보고, `godj check --resource database`로 기존 DB의 연결/읽기를 확인한다.
추가 검사는 `command.ResourceCheck`로 등록하며 `--resource NAME`을 반복해 선택한다. 모든 선택을 먼저 검증하고,
순수 설정이나 앞선 검사가 실패하면 이후 I/O를 실행하지 않는다. DB·schema 생성과 migration은 검사에서 수행하지 않는다.
`CheckError`는 설정 field 이름을 명시적으로 표시하고 raw cause와 값은 진단에 포함하지 않는다.

`godj.toml`의 `commands_package`는 선언 runner와 다른 디렉터리를 선택한다. 명령 runtime은 generated 모델을 import할 수 있다.
전역 CLI는 선언 snapshot과 bundle을 검사하고 readonly runtime build 후 같은 bundle을 재확인한다.
두 linked executable의 [호환성 정보](../project/compatibility/README.md)를 비교한 뒤에만 명령을 실행한다.
고정 module은 실제 path/version과 contract가 같아야 하며 명시적인 개발 source는 동일 contract를 요구한다.
이 확인은 source byte 일치나 DB schema 검증을 대신하지 않는다.

Custom command는 실행 사용자의 OS/DB 권한을 사용한다. HTTP의 현재 사용자·인가·CSRF를 암묵적으로 부여하거나 생략하지 않는다.
명령의 비정상 종료·출력 실패·cleanup 실패는 이미 저장된 데이터의 rollback을 뜻하지 않으며 자동 재시도하지 않는다.
기존 generate·migration 명령은 선언 runner를, runserver는 선언/HTTP runtime을 같은 기준으로 검사한다.
초기 사용자 생성은 terminal 확인과 비밀번호 입력 전에 검사를 마친다. Entry point는 설정을 읽기 전에
`compatibility.Serve`를 호출하며 resource를 package `init`에서 열지 않는다. 고정 module 설치와 독립 Django 대조는 C1에서 계속한다.

## 이벤트와 기본 로그

생성된 command/server는 `GODJ_LOG_LEVEL=info`로 JSON 진단을 stderr에 기록한다. `debug`, `warn`, `error`, `off`도
지원하며 미설정은 로그를 만들지 않는다. 프로젝트·runtime·invocation ID와 닫힌 동작/결과·취소 여부를 기록한다.
`internal/config/config.go`에서 sink와 추가 속성을 명시한다. 인자·비밀번호·요청 본문·private protocol·error 원문은
자동 기록하지 않는다. 라이브러리의 apps/command/server/events에는 caller가 소유한 `*slog.Logger`를 직접 전달한다.
Sink 오류·panic·Goexit는 확정된 저장이나 command 결과를 바꾸지 않으며, handler와 cleanup은 반환까지 기다린다.

[`events.New[T]`](../events/README.md)는 명시적 등록과 순서 있는 process 내부 알림이다. `Send`는 첫 오류에서 멈추고
`SendRobust`는 receiver별 오류를 모아 계속한다. 확정된 저장 후 선택적 알림 실패와 DB 결과를 구분한다. 종료 시 등록을
해제/닫고 callback drain이 성공한 뒤 그 resource를 해제한다. 전역 registry·자동 retry·durable 전달은 제공하지 않는다.
공통 Django 의미와 Go의 typed/context/lifetime 차이 및 실제 검증 여부는 C1과 TEST_EVIDENCE를 따른다.

## 새 프로젝트의 조립과 변경 책임

C1 이전 source `680b6cd2`의 [Article 진입점](https://github.com/progresshans/godj/blob/680b6cd297c731a15f0e4aee5da924bbc92f07f9/examples/article/cmd/site/main.go)과
[DB 구성](https://github.com/progresshans/godj/blob/680b6cd297c731a15f0e4aee5da924bbc92f07f9/examples/article/databaseconfig/config.go)을
현재 공개 package·[starter](../internal/projectscaffold/templates/README.md.tmpl)와 대조한 책임 변화다.
아래는 코드와 생성 안내의 비교이며 개발 시간이나 성능을 측정한 결과는 아니다.

| 작업 | C1 이전의 프로젝트 조립 | 현재 공통 경로와 프로젝트가 지정할 부분 |
|---|---|---|
| 빈 프로젝트 시작 | Module·프로젝트 설정·선언 runner·generated runtime·identity 연결을 직접 구성했다. | `startproject`가 기본 구성을 생성·compile한 후보를 게시한다. 프로젝트는 dependency와 대상 경로, DB·identity 정책을 선택한다. |
| 앱과 첫 모델 추가 | 선언과 `ProjectSpec` 배치, Web/Admin의 앱 목록을 직접 맞췄다. | `startapp`이 빈 선언과 등록 안내를 만들고 generator가 `InstalledApps()`를 제공한다. 프로젝트는 `Applications()`에 명시적으로 등록하고 모델·노출 field·권한을 선언한다. |
| 환경과 DB 선택 | Article이 환경 parsing·상충 검사·DB 종류·SQL renderer·backend opener를 소유했다. | `settings.Environment`와 `settings/database`가 snapshot·검사·backend 연결을 제공한다. 환경 이름·기본값·명시적 override 정책은 프로젝트가 정한다. |
| HTTP 시작과 종료 | Article 진입점이 listener·한 번 닫기·ready 출력·server·DB cleanup을 직접 연결했다. | `project/server.Run`·`Serve`가 시작·ready·요청 drain·cleanup을 연결한다. 프로젝트는 `Start`에서 앱과 resource를 구성하고 `Stop`을 반환한다. 앱 간 dependency가 있으면 `apps.Start`로 명시한다. |
| 업무 명령 추가 | Generated 모델을 사용하는 별도 executable과 인자·출력·resource 수명을 직접 구성해야 했다. | `project/command` 등록·typed 인자·`Using`으로 global CLI에 연결한다. 프로젝트가 업무 callback·검사·resource와 operator 권한을 정하고 확정된 저장 후 오류의 의미를 유지한다. |
| 저장된 데이터가 있는 필드 변경 | 선언·생성·명시적 migration 뒤 실행 process를 다시 시작했다. | 같은 선언·생성·migration 절차를 유지하며 기본 `runserver`가 성공한 후보만 교체한다. 프로젝트가 migration을 검토·적용하고 필요한 schema/resource를 startup에서 확인한다. |
| 로그와 process 내부 알림 | 프로젝트마다 실행 식별·sink·callback 등록과 종료를 조립해야 했다. | Starter의 opt-in logger와 `events.New[T]`를 사용한다. 프로젝트는 sink·receiver·등록 해제와 drain을 소유하고 저장 결과와 후속 알림 오류를 구분한다. |

Notes 소비자는 starter에서 단일 모델을 추가해 기존 row를 유지하며 nullable field를 확장한다. Article 소비자는
별도 관계 모델 앱에서 저장된 로그인·그룹 membership·현재 권한을 변경하고 reload 뒤 다시 읽는다.
두 소비자가 공유하는 것은 source 준비·호환성·process 교체와 공개 resource 수명이다. 도메인 모델과 HTTP 노출 정책은
각 프로젝트가 소유한다. 실제 실행 범위와 실패·독립 Django 대조 결과는 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)에 기록하며,
이 책임 비교만으로 C1 전체 수용이나 사용성 검증 완료를 뜻하지 않는다.

## 모델에서 query까지

[modeldef/schema.go](../examples/article/modeldef/schema.go)는 선언만 소유하고 generated model을 import하지 않는다.

```go
var Definition = schema.Definition{
    AppLabel: "godj_conformance",
    Models: []schema.Model{{
        Name: "article",
        GoName: "Article",
        Fields: []schema.Field{
            schema.CharField("title", "Title", 200),
            schema.BooleanField("published", "Published", schema.Default(false)),
            schema.CharField("summary", "Summary", 200, schema.Nullable()),
        },
    }},
}
```

`schema.Build`가 normalized IR을 만들고 declaration-owned `ProjectSpec`이 app/project package 위치를 연결한다.
`schema.Definition{AppLabel: "notifications"}`처럼 모델이 없는 앱도 선언할 수 있다. 생성된
`project.InstalledApps()`를 `settings.Definition.InstalledApps`에 전달하면 동일한 앱 이름·label을 사용한다.
목록은 caller 소유 복사이며 canonical package alias 순서다. 목록 생성 자체는 startup callback을 실행하지 않는다.
`apps.Start`에 이 registry와 명시적 hook/dependency를 전달하면 앱 초기화와 resource 종료를 연결한다.
설정과 같은 canonical label을 사용하며 [실패 정리와 종료 소유권](../apps/README.md)을 따른다.
실제 서버 시작은 [`project/server.Run`](../project/server/README.md)에서 Start/Listen/Ready와 요청 drain·앱 cleanup을 연결한다.
프로젝트는 Start에서 만든 application과 Stop을 반환한다. App lifecycle을 반환하면 요청이 끝난 뒤 같은 의존 순서로 resource를 정리한다.
나중에 첫 모델을 추가하면 같은 앱 identity에 새 schema/project snapshot을 생성한다.
생성된 FieldSet과 Manager를 사용한 query는 다음 형태다. `sqliteBackend`는 application이 연 backend다.

```go
articles, err := models.ArticleObjects.Using(sqliteBackend).
    Filter(models.ArticleFields.Title.IContains("django")).
    OrderBy(models.ArticleFields.ID.Asc()).
    All(ctx)
```

`err`를 처리하고 backend를 명시적으로 닫는다. Field/model을 잘못 조합하는 typed query는 compile 단계에서 거부하고,
동적 이름으로 만든 query도 실행 전에 metadata로 검증한다. QuerySet 복사와 결과 cache의 의미는 [CONCURRENCY](CONCURRENCY.md)를 따른다.

일반 정수는 `schema.IntegerField("priority", "Priority", schema.Nullable())`처럼 선언한다. 저장·계산 타입은 int64이며 nullable
model 값은 `*int64`다. generated Create/Patch의 `WithPriority(0)`과 `WithPriorityNull()`은 다른 값을 표현한다.
`schema.Default(int64(...))`는 생략한 Create 값에 적용한다. `orm.AutoField` ID는 수정 mask에 넣을 수 없고 일반 정수는 넣을 수 있다.
긴 본문은 `schema.TextField("resolution", "Resolution", schema.Nullable())`로 선언한다. 저장형은 TEXT이고 generated 값은
`*string`이다. `WithResolution("")`와 `WithResolutionNull()`을 구분한다. 저장 길이 제약과 HTTP/parser 자원 한도는 별개다.
시각은 `schema.DateTimeField("due_at", "DueAt", schema.Nullable())`로 선언한다. Generated 값은 `*time.Time`이며 `WithDueAt(time.Time{})`은
연도 1의 실제 값이고 `WithDueAtNull()`과 다르다. 저장/조회는 UTC·microsecond로 정규화한다. JSON은 explicit offset이 있는 RFC3339,
Form은 offset 생략 시 UTC로 해석한다. [정밀도·범위·남은 시간 기능](adr/0061-datetime-field-and-canonical-instant-values.md)을 따른다.
기존 행이 있는 Helpdesk의 확장 예는 [새 migration과 consumer](../examples/helpdesk/README.md)에 있다.

## 제목과 관계 필드에 문자열 함수 사용하기

Article 제목을 화면용으로 다듬고 글자 수를 함께 읽을 수 있다. 아래 두 열은 한 SQL 조회에서 계산한다.

```go
title := orm.Text(orm.F(models.ArticleFields.Title)).Trim()
rows, err := orm.SelectInto(ctx, models.ArticleObjects.Using(backend),
	orm.Project2(title.Lower(), title.Length(),
		func(key orm.Optional[string], length orm.Optional[int64]) TitleSummary {
			return TitleSummary{Key: key, Length: length}
		}))
```

`TitleSummary`는 앱이 정하는 결과 타입이다. `Optional.Get()`으로 SQL NULL을 구분한다. `Lower`, `Upper`,
`Trim`, `LTrim`, `RTrim`, `Reverse`의 결과에 다시 문자열 함수를 적용할 수 있다. `Length`는 정수를 반환한다.
동적 조회의 `orm.DynamicF("datum__caption").Trim().Length()`는 같은 연산을 프로젝트의 관계에 바인딩한다.
표시 열로 정렬하거나 그룹을 묶어도 원본 제목은 보존된다. [실행한 Article 예제](../examples/article/articleapp/text_report_test.go) · [HTML·JSON과 두 DB의 사용 예](../codegen/consumertest/testdata/relatedexpression/text_test.go)

검색어가 들어 있는 글에서 일치 위치부터 두 글자를 읽을 수 있다. `StrIndex`는 첫 글자를 1로 세고, 찾지 못하면 0을 반환한다. 이 예제에서 원본 제목 `  Go 한글 가이드  `의 표시값은 `[한글]`이다.

```go
title := orm.Text(orm.F(models.ArticleFields.Title)).Trim()
at := title.StrIndex(orm.Value[models.Article]("한"))
excerpt := title.Substr(at, orm.Value[models.Article](int64(2)))
label := orm.Text(orm.Value[models.Article]("[")).Concat(excerpt, orm.Value[models.Article]("]"))
rows, err := orm.SelectInto(ctx, models.ArticleObjects.Using(backend).Filter(at.GreaterThan(0)),
	orm.Project1(label, func(value orm.Optional[string]) string {
		text, _ := value.Get()
		return text
	}))
```

`Concat`은 NULL을 빈 문자열로 이어 붙인다. `Replace(old)`는 일치하는 부분을 지우고, `Replace(old, NULL)`은 SQL NULL을 반환한다. `Substr(start)`는 끝까지 읽는다. 동적 조회에서도 `orm.DynamicF("datum__caption").Replace(" ", "").Right(2)`처럼 쓴다. `Substr`의 시작이나 `Left`·`Right`의 길이에 숫자를 바로 넘길 때는 양수를 사용한다. 필드·계산식·명시적 값 표현식이 반환한 0과 음수는 해당 DB 규칙을 따른다. [DB별 위치와 오류](BACKEND_MATRIX.md) · [생성 앱의 HTTP 검색](../codegen/consumertest/testdata/relatedexpression/composed_text_test.go)

## 관계 값을 계산하고 비교하기

Project binding의 단일 값 관계는 원 모델의 scalar와 같은 계산 AST를 사용한다. 다음은 Helpdesk 보고서의 완료와
티켓의 닫힘이 같은 행을 고르는 예다. `backend`는 실제 query backend이며 인가·현재 Category 범위는 application이 소유한다.

```go
relations, err := project.BindRelations()
if err != nil { return err }
fields := models.ServiceReportFields
same := orm.ExactExpressions(orm.F(fields.Completed), relations.ModelsServiceReport.Ticket.Closed)
source := models.ServiceReportObjects.Using(backend).Filter(same)
rows, err := orm.SelectInto(ctx, source, orm.Project1(fields.ID, func(id int64) int64 { return id }))
```

Forward FK/OneToOne과 reverse OneToOne의 finite 혼합 경로를 허용한다. 없는 optional 대상은 NULL이며
계산 비교의 NOT도 SQL 3값 의미를 따른다. `Scalar(related)`는 `Optional[T]` projection·비교·정렬을,
`Numeric(related)`는 int64/float64 집계를 연결한다. 관계를 UPDATE assignment에 넣는 것은 거부한다.

생성 query의 `Expression`, `ExpressionPredicate`, `ProjectExpressions`는 자기 project binding으로
`DynamicF("ticket__closed")` 같은 경로를 해석한다. 예를 들어
`ExpressionPredicate(orm.DynamicF("completed").Exact(orm.DynamicF("ticket__closed")))`는 위 typed 비교와 같은 AST다.
Generic 함수에서는 `BindExpressionIn`/`BindPredicateIn`/`ProjectDynamicIn`에 source와 일치하는 `BoundModel`을 전달한다.
`Decimal(operand)`는 정확한 Decimal 산술을, `DateTime(operand)`와 `Duration(operand)`는 시각 이동·시각 차이와
기간 산술을 연결한다. Collection 경로의 값·계산식은 완료된 집계 안에서 사용하며 일반 행 projection·WHERE·UPDATE의
operand로 사용하지 않는다. Dynamic 집계는 `BindAggregateExpressionIn` 또는 생성 query의 `AggregateExpression`을
사용한다. `DateTime(F(DueAt)).Date()/Time()`은 UTC 날짜/시계를 추출하고 `Date(F(ServiceOn)).ISOYear()`나
`Time(F(ServiceAt)).Second()`는 해당 값의 달력/시계 part를 계산한다.
`DateTime(F(DueAt)).TruncMonth()`는 UTC 월 시작 DateTime, `Date(F(ServiceOn)).TruncWeek()`는 월요일 Date,
`Time(F(ServiceAt)).TruncMinute()`는 초 이하를 버린 Time을 만든다. DateTime은 연·분기·월·주·일·시·분·초,
Date는 연·분기·월·주·일, Time은 시·분·초를 지원하며 입력 타입과 NULL을 유지한다. Dynamic의 같은 이름 메서드도
동일 AST를 사용한다.

`Date(...).Add(duration)`는 UTC 자정에서 이동한 DateTime을, `Time(...).Add(duration)`는 하루 안으로 정규화한 Time을
만든다. Date/DateTime 사이의 차이와 Time 사이의 차이는 Duration이며, `ScaleDuration`·`DivideDuration`은
Integer/Float/Decimal 배율과 나눗셈을 지원한다. 중간 분수를 유지하고 최종 Duration에서 half-even으로 반올림한다.
`Duration(...).Ratio(...)`는 두 기간의 비율을 finite Float으로 반환한다.

`timezone.Parse("Asia/Seoul")`로 검증한 zone을 `DateTime(F(DueAt)).InZone(zone).Date()`에 전달하면 해당 지역의 날짜를
얻는다. `InZone(zone).TruncMonth()`는 지역 월 시작에 해당하는 UTC instant를 반환한다. 생략한 시간대는 UTC이며
고정 IANA 데이터의 전체 이름/alias를 지원한다. 잘못된 이름이나 변환 범위 오류를 UTC·NULL로 대체하지 않는다.
이 명시적 조회 기능과 locale 표시·naive 입력·일반 wall-time 산술·사용자 설정 저장은 별개다.

JSON scalar 계산 비교·일반 named annotation·나머지 function/subquery/window는 아직 지원하지 않는다.
[Helpdesk 계산 조회](../examples/helpdesk/README.md)에서 실제 조립을 확인한다.
설계와 실제 환경별 검증은 [ADR-0090](adr/0090-query-update-and-scalar-expressions.md)·[TEST_EVIDENCE](status/TEST_EVIDENCE.md)를 따른다.

## 프로젝트 명령

README에서 만든 `$godj_demo_dir/godj`와 DB 환경을 같은 shell에서 사용한다.

```sh
"$godj_demo_dir/godj" generate --check --project examples/article/godj.toml
"$godj_demo_dir/godj" showmigrations --project examples/article/godj.toml
"$godj_demo_dir/godj" migrate --plan --project examples/article/godj.toml
"$godj_demo_dir/godj" sqlmigrate godj_conformance 0001_initial --project examples/article/godj.toml
```

- `generate --check`는 선언과 생성물의 drift를 확인한다. 선언 변경 뒤에는 `generate`로 현재 후보 전체를 검증·게시한다.
- 설치한 앱의 선언에서 모델을 제거하면 `makemigrations --dry-run`으로 삭제 정의와 앞서 해제할 관계를 확인할 수 있다. 같은 앱에서 모델 삭제와 추가가 함께 보이면 이름 변경일 수 있으므로 작성을 중단한다. 삭제를 적용하면 해당 행과 자동 중간 테이블의 링크가 사라진다. 역적용은 빈 테이블과 제약을 복원한다. [양 DB 동작](BACKEND_MATRIX.md#모델-삭제와-역적용)
- 모델 이름을 바꿀 때는 `migrations.RenameModel{AppLabel: "blog", Before: oldModel, After: newModel}`을 작성한다. 두 모델에는 당시 정규화된 필드·관계를 담고, 참조를 설치한 다른 앱의 migration도 의존성에 넣는다. 프로젝트는 `definition.Encode`로 만든 정의를 `project.Config.MigrationDefinitionSources`에 등록할 수 있다. `makemigrations`로 남은 변경을 확인하고 `sqlmigrate`로 양방향 SQL을 검토한 뒤 `migrate`와 `generate`를 실행한다. [생성 모델로 기존 행을 읽고 쓰는 프로젝트](../conformance/migrationwriterproduct/external_project_unix_test.go)
- `showmigrations`는 현재 DB history의 한 snapshot이다.
- `migrate --plan`은 preview이며 그 출력으로 나중 실행을 승인하지 않는다. 실제 `migrate`는 fresh history에서 다시 계획한다.
- `godj sqlmigrate APP EXACT_NAME`은 적용 SQL을 표시한다. `--backwards`를 붙이면 같은 migration의 역작업 SQL을 표시한다.
  `--project PATH`와 `--backwards`는 이름 뒤에서 어느 순서로든 지정할 수 있다. 내장 renderer는 DB 연결 없이 동작한다.
  데이터 함수는 주석으로 표시한다. 역함수가 없는 migration을 역방향으로 요청하면 stdout은 비어 있고 종료 코드는 1이다.
- `createsuperuser`는 선택 모델의 필드·생략/default·choice를 터미널에서 읽고, 명시적으로 설치한 빈 계정 domain에 첫 active/staff/superuser를 만든다.
  `commands_package`의 `command.Config.FirstAccount`가 실제 typed policy·DB 연결을 소유한다. 선언 runner는 migration과 Schema IR만 읽는다.
  결과의 `operation_id`, `status`, `code`, `cleanup_failed`를 함께 보관한다. `unknown`·응답 유실·정리 실패를 재시도 허가로 사용하지 않는다.

`godj.toml`은 [예제 파일](../examples/article/godj.toml)처럼 선언 runner·runserver·commands package를 지정한다.
명령은 그 프로젝트의 schema/catalog/backend/policy를 사용한다. 임의 Python settings나 generated model package를 schema 입력으로 읽지 않는다.

Process 진입점은 [환경 snapshot](../settings/README.md)을 한 번 만든 뒤 같은 `Lookup`을 설정 파서에 전달할 수 있다.
원래 값과 존재 여부를 유지하며 DB 선택·필수 값·타입의 의미는 프로젝트 설정에서 검증한다.
값이 secret일 수 있으므로 환경 snapshot이나 DB URL의 내용을 진단으로 출력하지 않는다.

### 프로젝트가 작성한 SQL 마이그레이션

모델 선언을 유지하면서 기존 행을 바꾸거나 프로젝트가 소유한 보조 테이블을 관리할 때 `migrations.RunSQL`을 사용한다. 다른 명시적 연산과 같이 `definition.Encode`한 정의를 프로젝트에 등록한다.

```go
op := migrations.RunSQL{
    AppLabel: "blog",
    Forward: []migrations.SQLStatement{{
        SQL:    "INSERT INTO {{schema}}.blog_status (code, label) VALUES (%s, %s)",
        Params: []*ir.Scalar{{Kind: ir.ScalarString, String: "review"}, {Kind: ir.ScalarString, String: "검토 중"}},
    }},
    Reverse: []migrations.SQLStatement{{
        SQL:    "DELETE FROM {{schema}}.blog_status WHERE code = %s",
        Params: []*ir.Scalar{{Kind: ir.ScalarString, String: "review"}},
    }},
}
```

각 방향은 작성 순서대로 실행되는 문장 목록이다. 예제는 `code`가 고유한 표에 프로젝트가 소유할 새 상태를 추가하고, 역적용할 때 같은 코드의 행을 삭제한다. `Forward`를 명시하고 `Reverse: []migrations.SQLStatement{}`로 역방향 무동작을 선언할 수 있다. `Reverse`를 생략하면 `migrate --plan`이 비가역 위치를 표시하며 실제 역적용과 `sqlmigrate --backwards`는 그 migration의 첫 변경 또는 출력 전에 오류를 반환한다.

SQL은 프로젝트 작성자가 관리한다. `INSERT`, `UPDATE`, `DELETE`, `SELECT`, `WITH`, `CREATE`, `ALTER`, `DROP`으로 시작하는 개별 문장을 지원한다. 식별자에는 표준 큰따옴표를 쓰고 세미콜론·제어 문자가 있는 값은 매개변수로 전달한다. 문장마다 한 명령을 작성하고 값은 따옴표 밖의 `%s`에 바인딩한다. `nil` 매개변수는 SQL NULL이다. `{{schema}}`는 SQLite의 `"main"`, PostgreSQL의 설정된 schema 식별자로 확장한다. 트랜잭션 시작·종료와 recorder 갱신은 실행기가 소유한다. SQL의 물리적 변경은 모델의 역사 상태를 자동으로 갱신하지 않는다. [실행·재접속 소비자](../internal/migrationdefaulttest/run_sql.go) · [Django 6.1 RunSQL](https://docs.djangoproject.com/en/6.1/ref/migration-operations/#runsql)

### 물리 변경과 역사 모델 상태를 따로 선언하기

직접 작성한 SQL로 열을 추가하고 이후 Go 데이터 함수에서 그 열을 모델 필드로 읽으려면 `migrations.SeparateDatabaseAndState`를 사용한다. 다음 예제의 `reviewCode`는 모델 선언에서 정규화한 nullable 문자열 필드다. 논리 이름은 `code`, 물리 열 이름은 `review_code`, 최대 길이는 24다.

```go
change := migrations.SeparateDatabaseAndState{
    AppLabel: "blog",
    DatabaseOperations: []migrations.Operation{
        migrations.RunSQL{AppLabel: "blog",
            Forward: []migrations.SQLStatement{{SQL: `ALTER TABLE {{schema}}."blog_post" ADD COLUMN "review_code" VARCHAR(24) NULL`}},
            Reverse: []migrations.SQLStatement{{SQL: `ALTER TABLE {{schema}}."blog_post" DROP COLUMN "review_code"`}},
        },
    },
    StateOperations: []migrations.Operation{
        migrations.AddField{AppLabel: "blog", ModelName: "post", Field: reviewCode},
    },
}
```

`migrate`는 물리 연산을 순서대로 실행하고 후속 연산에 상태 변경을 반영한다. `sqlmigrate`는 물리 연산의 SQL을 표시한다. 역방향에는 물리 연산의 순서와 방향을 뒤집는다. 상태 목록만 지정하면 기존 물리 테이블에 모델을 연결할 수 있고, 물리 목록만 지정하면 프로젝트가 관리하는 보조 테이블을 만들 수 있다.

모델로 사용할 테이블에 직접 DDL을 쓰면 실제 열 타입·NULL·제약이 해당 backend의 모델 선언과 일치해야 한다. SQLite는 표준 renderer가 만드는 열 선언과 테이블 구조를 대조한다. 원하는 모델 연산의 SQL은 `sqlmigrate`에서 확인할 수 있다. [양 DB에서 후속 데이터 함수가 필드를 사용하는 예](../internal/migrationdefaulttest/separate_state.go) · [Django의 상태와 데이터베이스 연산](https://docs.djangoproject.com/en/6.1/ref/migration-operations/#separatedatabaseandstate)

한 migration 안에 `AddField`, 위의 `SeparateDatabaseAndState`, `RunData`, 다음 `AddField`를 순서대로 둘 수 있다. 데이터 함수는 막 생긴 `review_code` 열을 역사 모델의 `code` 필드로 읽고 갱신한다. SQLite와 PostgreSQL은 같은 연결에서 현재 테이블 구조를 확인한 뒤 함수를 호출한다. 직접 작성한 SQL이 다른 이름의 열을 만들면 콜백 실행 전에 오류가 발생하고, 앞에서 추가한 열까지 되돌아간다. 역적용에서 마지막 SQL이 실패해도 직전 적용 상태의 열·행·이력이 함께 보존된다. [양 DB의 실행 사례](../internal/migrationdefaulttest/catalog_phases.go)

이 과정에서 migration은 한 번 커밋되고 revision도 한 번 바뀐다. `sqlmigrate`는 순방향 또는 역방향의 실제 SQL 순서를 표시하며 데이터 함수는 주석으로 표시한다. 지원 범위는 각 backend가 실제 테이블과 대조할 수 있는 필드·제약·관계 선언을 따른다. [외부 프로젝트의 CLI 검증](../conformance/migrationwriterproduct/catalog_checkpoints_unix_test.go)

### 한 마이그레이션에서 모델 이름 변경 전후의 행 읽기

`Entry`를 `Record`로 바꾸면서 기존 테이블 `blog_ledger`를 계속 쓸 때는 두 역사 모델에 같은 `DBTable`을 지정한다. 아래의 `entry`와 `record`는 당시의 정규화된 모델 선언이다. `readEntry`와 `readRecord`는 각각 `blog.entry`와 `blog.record`를 읽도록 등록한 `RunData`다.

```go
rename := migrations.RenameModel{AppLabel: "blog", Before: entry, After: record}
ops := []migrations.Operation{
    readEntry,
    migrations.SeparateDatabaseAndState{
        AppLabel:        "blog",
        StateOperations: []migrations.Operation{rename},
    },
    readRecord,
}
```

첫 함수는 `models.Model(ctx, "blog", "entry")`로 행을 읽고 두 번째 함수는 새 이름으로 같은 키를 읽는다. 역적용에서는 두 역함수가 반대 순서로 호출된다. 상태만 바꾸는 예제의 `sqlmigrate` 출력에는 두 데이터 함수의 주석만 나타난다. 참조하는 앱의 migration을 의존성에 포함하면 다른 앱의 외래 키와 다대다 중간 테이블의 행도 이름 변경을 따라간다. [양 DB에서 실제 행을 읽는 예](../internal/migrationdefaulttest/authored_rename.go) · [중간 테이블을 참조하는 앱](../internal/migrationdefaulttest/model_rename.go)

물리 테이블 이름도 바꾸는 프로젝트가 SQL을 직접 관리한다면 `DatabaseOperations`에 양방향 `RunSQL`을 넣고, 같은 `RenameModel`을 `StateOperations`에 둔다. 일반 `RenameModel`의 `sqlmigrate`와 `sqlmigrate --backwards`로 각 DB에 필요한 문장을 확인할 수 있다. PostgreSQL에서는 소유한 시퀀스와 제약 이름까지, 자동 다대다 관계가 있으면 그 중간 테이블까지 반영한다. 두 방향 모두 SQL, 데이터 함수와 적용 이력·revision 갱신이 한 트랜잭션을 공유한다. 외부 프로젝트 예제에서는 첫 함수가 기존 키의 값을 바꾸고, 두 번째 함수가 새 모델 이름으로 그 값을 확인한 뒤 다시 갱신한다. [SQLite CLI](../conformance/migrationwriterproduct/catalog_checkpoints_unix_test.go) · [PostgreSQL CLI](../conformance/projectmigratetargetproduct/postgres_unix_test.go)

## 선택 계정 구성

Article와 새 scaffold는 `modeldef`에서 계정 역할을 선택한다. 기본 User·Group·Permission의 기존 migration과 독립
`godj_account_domain`, `godj_account_audit`, `godj_sessions`의 migration을 함께 명시적으로 설치한다.
[Article 설치 선언](../examples/article/modeldef/migrations.go)과 [typed 정책](../examples/article/internal/accounts/policy.go)이 실제 구성이다.
사용자 정의 모델을 선택할 때는 역할 참조·필수 최초 입력·노출·권한·비밀번호 정책과 해당 모델의 migration을 함께 변경한다.
기존 migration 파일을 새 모델의 초기 정의로 덮어쓰지 않는다.

새 프로젝트에서 검증한 `people.Member` 예제는 고유한 `contact`를 로그인과 이메일로, `region`을 필수 프로필로 사용한다.
프로젝트의 `modeldef`에서 모델과 역할을 선언해 `ProjectSpec.Account`에 연결하고, `FirstAccountConfig[people.Member]`의 생성 정책에 `contact`와 `region`을 지정한다.
빈 DB에서는 `godj generate`와 `godj makemigrations`로 생성물과 앱 migration을 준비하고, migration을 검토한 뒤 `godj migrate`와 `godj createsuperuser`를 실행한다. [모델과 역할 선언](../internal/testschema/account.go) · [프로젝트 구성](../conformance/runserverproduct/testdata/starteraccount/modeldef/project.go) · [설치할 migration](../conformance/runserverproduct/testdata/starteraccount/modeldef/migrations.go) · [타입이 지정된 정책](../conformance/runserverproduct/testdata/starteraccount/internal/accounts/policy.go)

새 starter의 첫 계정 명령은 `internal/accounts/policy.go`의 `firstAccountConfig`에서 선택한 모델과 필수 입력을 받는다.
Admin 목록은 행 키와 읽기가 허용된 역할 필드를 표시한다. 로그인과 이메일이 같은 필드이면 한 번만 표시하고, 상수 역할은 열에서 제외한다.
`count-groups`는 선택한 그룹 모델을 조회하며, 관리 OpenAPI 문서의 열람 권한은 호스트의 `OpenAPIAccess`에서 지정한다.
[프로젝트 정책](../internal/projectscaffold/templates/internal/accounts/policy.go.tmpl) · [Admin 등록](../internal/projectscaffold/templates/internal/site/identity.go.tmpl) · [관리 명령](../internal/projectscaffold/templates/internal/commands/commands.go.tmpl)

생성 `NewAccountRuntime`은 같은 credential/session owner의 인증·login·자기 비밀번호 변경·관리 owner·catalog를 묶는다.
`InspectStartup`은 설치 이력과 현재 domain·account/catalog·audit·모든 session namespace를 읽기 전용으로 검사한다.
정확한 Fresh 상태일 때만 공개 페이지로 기동하며 Ready이면 저장된 현재 권한으로 Admin/API를 조립한다. 서버가 계정을
자동 생성하거나 입력 password 없이 기존 사용자를 새 model/domain으로 채택하지 않는다.

[`identityadmin.RegisterAccount`](../identity/admin/selected_account.go)와
[`identityadmin.RegisterCatalog`](../identity/admin/selected_catalog.go)는 실제 typed owner를 공통 Admin에 연결한다.
Slug·목록 열과 읽기/생성/수정의 명시적 노출·권한을 선택한다. 계정 생성은 add와 change를 모두 요구하며,
현재 인가·revision·관련 행·세션 폐기·감사를 같은 native transaction에 묶는다. 저장 뒤에는 확정 ID/revision을 사용한다.
그룹 권한을 잇는 중간 모델 자체가 선택 계정·그룹·권한이라면, 쓰기로 노출할 때 그 행의 생성 정책도 지정한다.
`CatalogConfig.GroupThroughCreations`의 키는 `role.Catalog.GroupPermissions`, 값은 해당 모델의 `NewAccountThroughCreation`, `NewGroupThroughCreation` 또는 `NewPermissionThroughCreation`으로 만든 정책이다.
`ThroughCreationLimit`에는 한 요청에서 새로 만들 수 있는 행 수를 지정한다. 기존 연결을 유지할 때는 생성 정책을 다시 호출하지 않는다. [Catalog 구성](../identity/model/catalog.go) · [생성 프로젝트의 Admin·JSON 사용 예](../codegen/consumertest/testdata/accountbinding/catalog_grant_write_test.go.tmpl)

새 프로젝트에서 계정 프로필에 파일이나 이미지를 받을 때는 `internal/accounts/policy.go`에 저장 정책과 결과를 받을 함수를 선언한다.
첫 계정의 `firstAccountConfig`는 모델의 `FirstAccountConfig`와 명령의 `firstaccount.Config`를 함께 반환한다.
명령 설정에는 파일당·전체 바이트 한도와 `ReportFiles`를 지정한다. Admin의 `AdminAccountRegistration`에는 업로드를 받는 생성 폼의 `ReportFileCreate`, 수정 폼의 `ReportFileEdit`를 지정한다.
보고 함수는 실제 게시된 파일과 계정 저장 결과를 함께 받아 보관한다. 파일을 받지 않는 첫 계정은 빈 명령 설정을 사용한다. [프로젝트 정책](../internal/projectscaffold/templates/internal/accounts/policy.go.tmpl) · [첫 계정 파일 입력](../project/firstaccount/README.md) · [Admin 파일 보고](../identity/admin/selected_account_files.go)

[`identityapi.NewManagement`](../identity/api/README.md)는 같은 owner를 `/api/identity/accounts/`, `groups/`, `permissions/`에 연결한다.
모델 입력은 `fields`, 비밀번호 명령은 `credential` 객체로 전달하며 기존 객체 쓰기는 현재 `If-Revision`을 사용한다.
같은 브라우저의 Session/CSRF와 현재 권한을 검사한다. 자세한 요청 예시는 해당 API 문서를 따른다.

[일반 계정](../identity/account/README.md)은 login/logout Form과 자기 비밀번호 변경의 Form·Session JSON을 제공한다.
변경은 현재 사용자에 한정하며 비밀번호·revision·현재 session 회전·다른 session 폐기·audit를 원자적으로 처리한다.
Article은 `WithPasswordReset`으로 키·메일 발신 설정·신뢰한 origin·비공개 오류 reporter를 지정하면 같은 runtime에
reset을 연결한다. 새 starter는 `internal/site/password_reset.go`의 `projectPasswordReset`이 설정을 반환하면 reset 경로도 등록한다.
호스트가 재시작 후에도 유효한 키, 메일 sender·From·신뢰한 origin, 비공개 오류 reporter를 지정하면 사이트가 같은 resetter를 Web runtime과 mailer에 연결한다.
[starter 설정](../internal/projectscaffold/templates/internal/site/password_reset.go.tmpl) · [reset 구성](../identity/account/README.md#optional-password-reset)

Article의 업무 Admin/API도 전체 Principal을 받아 현재 domain·계정·권한을 실제 읽기 snapshot/쓰기 transaction 안에서
다시 검사한다. Admin의 감사는 그 actor의 domain에 속하며 프로필 값이나 display label을 저장하지 않는다.
구현은 [Article 구성](../examples/article/internal/siteapp/siteapp.go), 추가 프로필 관계·파일과 채운 DB 전환의 수용 범위는
[I1 요구와 실제 소비자](../work/0138-custom-account-lifecycle.md#요구와-실제-소비자)에 있다.

## 기존 operator 이전

Article의 [adoptoperator 명령](../examples/article/cmd/adoptoperator/main.go)은 기존 operator를 역사 저장소의 고정 User로
이전한다. 그 User를 선택 계정 체계로 이행하는 단계는 `systemstate.NewIdentityHandoff`가 담당한다.
호스트가 현재 권한으로 `Prepare`한 대응표를 확인하고 `Commit`하면 첫 domain의 receipt와 역사 저장소의 퇴역 표시를
같은 트랜잭션에 기록한다. 결과를 받지 못했을 때는 보관한 manifest로 `Reconcile`하여 저장 결과를 확인한다. [Article 이행 소비자](../examples/article/cmd/adoptoperator/main_test.go)

알려진 `godj_system` 이력이 있는 DB에서 선택 runtime은 첫 domain의 이행 기록과 같은 작업의 퇴역 표시를 확인한다.
명시적 이행 전에는 새 계정 저장소를 설치해도 `account_transition_required`로 기동을 거부한다.
다른 사용자 정의 모델로 옮기는 단계는 별도의 typed `Transition`이 담당한다. [기동 검사](../identity/model/startup.go) · [I1-07 수용 범위](../work/0138-custom-account-lifecycle.md#요구와-실제-소비자)

### 데이터가 있는 선택 계정 모델 전환

1. 같은 DB에 원본과 대상 모델을 함께 설치하는 migration을 적용한다. 업무 FK나 OneToOne을 옮길 때는 원본 참조를 유지한 채 대상 참조를 추가한다. 같은 전체 모델 그래프에 대해 원본 역할과 대상 역할의 binding을 각각 구성한다. 같은 backend 인스턴스로 두 저장소를 열고 `accountmodel.NewTransition`에 전환 권한·업무 참조 정책과 함께 전달한다. [생성 프로젝트 구성 예제](../codegen/consumertest/testdata/accountbinding/historical_handoff_test.go.tmpl)
2. 전환할 권한이 있는 원본 계정과 이 작업을 식별할 새 64자리 소문자 16진수 operation ID를 준비한다. 이미 준비한 대상 행을 사용할 때는 `Prepare`에 모든 원본·대상 계정의 실제 키와 revision을 일대일로 넘긴다. 빈 대상 모델에 새 행을 만들 때는 `PrepareCreation`에 원본 키·revision과 새 모델의 필수 프로필 입력을 넘긴다. 카탈로그도 바뀐다면 그룹·권한 대응표 또는 명시적인 생성 정책을 함께 지정한다. [전환 API](../identity/model/transition.go) · [대상 생성](../identity/model/transition_creation.go)
3. `prepared.Manifest()`를 재시작 뒤에도 읽을 수 있게 저장한 다음, 준비할 때 사용한 전환 객체와 계정으로 `Commit`을 호출한다. 준비 결과는 사본을 만들더라도 한 번만 사용할 수 있다. 커밋 성공을 확인하면 대상 모델로 사이트를 열고 이행한 계정으로 다시 로그인한다. 기존 세션과 reset proof는 폐기되며 이전 감사 이력은 원래 계정 도메인에 남는다. 원본 참조를 제거하는 migration은 대상 참조의 저장을 확인한 뒤 별도로 적용한다.
4. 커밋 응답을 잃었거나 결과가 불명확하면 보관한 manifest와 원래 프로젝트의 원본·대상 역할 binding으로 `Reconcile`을 호출한다. 오류 없이 `found=true`이면 그 작업의 receipt와 저장된 대응표를 확인한 것이다. `found=false`는 해당 조회 시점의 미관측 결과다. 이 값만으로 롤백이나 재시도를 결정할 수 없다. [별도 프로세스의 응답 유실·재접속 예제](../codegen/consumertest/account_historical_handoff_test.go)

## Form, Admin과 API

[Admin 등록](../examples/article/adminapp/registration.go)은 model metadata, 허용 field, 권한과 persistence callback을 연결한다.
[API 구성](../examples/article/apiapp/)은 serialization·validation·authentication과 HTTP CRUD를 연결한다.
Admin 진입에는 active staff가 필요하다. Model permission, 선택적인 추가 site permission 및 Authorizer의 거부도 적용한다.
HTML과 JSON의 표현 차이는 유지하고 model 의미를 반복 선언하는 곳은 공통 metadata 경계로 모은다.

모든 field를 자동 공개하는 것이 기본 정책은 아니다. Read-only PK, 허용한 입력 field와 relationship input을 명시한다.
권한이 부족한 요청은 DB mutation 전에 거부하고, 인증/CSRF/error response에 credential이나 internal cause를 넣지 않는다.
`forms/model.NewSpecForFields`는 editable field allowlist에서 Form을 만든다. 선언 순서를 유지하고 unknown/duplicate/PK/지원하지 않는
FK 입력은 거부한다. Relation field를 입력에서 제외하고 scalar만 편집할 수 있다.
Text는 Textarea, Char는 TextInput을 기본 widget으로 사용한다. `forms/model.WithWidget`은 표시만 바꾸며 호환되지 않는 조합은
시작 시 거부한다. Optional nullable Char의 빈 입력은 Null, Text의 빈 입력은 빈 문자열이다. [상세 의미](adr/0060-text-field-and-form-widget-semantics.md)를 따른다.
`admin.ModelConfig.FormFields`는 같은 선택을 사용한다. `ReadOnly` 등록은 List/Snapshot을 요구하며 mutation callback·action을
받지 않고 mutation route를 게시하지 않는다. Get/History는 필요한 read flow에 연결한다.
List/Get/History callback은 context와 현재 인증 actor를 받으며, DB 권한 재확인은 해당 service가 소유한다.
조회에는 view 또는 change 권한을 허용하고, 인가 실행 오류를 대체 권한으로 우회하지 않는다.
CreateForm은 생성에 필요한 별도 model field 선택과 password confirmation 같은 비저장 입력을 선언한다.
Commands는 별도 Form·권한·명시적 callback으로 password 교체 같은 객체 동작을 구성한다.
RevisionField를 지정한 모델의 수정·삭제·command는 표시한 revision을 Mutation으로 전달한다.
실제 write callback은 같은 transaction에서 조건을 다시 확인한다. 충돌은 409이며 자동 재시도하지 않는다.
CRUD와 객체 command는 확정된 `admin.MutationResult{ID, Revision}`를 반환한다. Update는 실제 변경 field 목록도
반환하며, 조회용 모델·Snapshot은 저장 결과가 아니다. 자기 비활성화나 권한 회수가 성공한 뒤 표시를 위한 재조회를
요구하지 않는다. 다음 요청의 접근 권한은 새 상태로 확인한다. [결과 검증 계약](adr/0092-model-input-and-crud-assembly.md)을 따른다.
PasswordInput에는 저장 기본값을 둘 수 없고, 검증 실패에도 값을 다시 표시하지 않는다.
`forms.WithTrimWhitespace(false)`는 비밀번호의 공백을 보존한다. Form 값의 일반 진단은 비공개이며,
값 접근은 명시적 accessor, 값 비교는 `Value.Equal`을 사용한다.
List snapshot에는 목록 필드와 선언한 revision만 필수이며, 편집 snapshot에는 편집 필드도 필요하다. `forms/model.InitialValues`와
`admin.NewModelProjector`·`serializers.NewModelEncoder`는 generated descriptor의 typed reader와 명시적 필드 선택을 사용한다.
Admin/API projector는 시작 시 선택 metadata를 검증·복사하고 목록의 각 객체에서는 값만 변환한다.

`serializers.FromModel`은 명시적인 `ModelField` 목록에서 kind/null/default/length를 IR로부터 가져온다.
`ReadOnly`, `Optional`, `AllowEmpty` 같은 API 표현 선택은 여전히 명시한다. Auto PK는 read-only다.
Field 의미의 반복 정의를 없애면서도 model의 모든 field가 자동으로 API 입력이 되는 일을 막는다.

Identity로 이전하기 전의 legacy operator 권한을 바꿀 때는 `systemstate.UpdateOperatorPermissions(ctx, backend, expectedPolicy, permissions)`를 명시적으로 호출한다.
이 API는 같은 cooperative transaction에서 기존 정책을 비교하고 권한을 갱신하며 session을 폐기한다.
Username/password hash/ID/active는 바꾸지 않는다. 기존 runtime은 정책 불일치로 인증을 거부하므로 새 정책으로 다시 연다.
Startup이 새 권한을 자동 승인하거나 이미 admitted된 작업을 소급 취소하지 않는다.

[Helpdesk 소비자](../examples/helpdesk/app_test.go)는 Category–Ticket 관계, 선택형 Admin, API와 기존 operator의 권한 변경·명시적 identity 이전·재시작을 같은 공개 API로 연결한다.

두 번째 모델이나 cross-app flow를 추가할 때는 새 모델이 실제로 같은 공개 경계를 사용하도록 구성하고 core 수정 없이 안 되는 지점을 확인한다.

### 모델의 API 경로 등록

Helpdesk는 `viewset.Model(models.LabelObjects, viewset.Config{Namespace: "helpdesk", Prefix: "/api/labels/"}, actions...)`로 레이블 경로를 등록한다. `viewset.Bind(viewset.Update, config)`는 모델의 기본 키를 사용해 `PUT /api/labels/<int64:id>/`를 만들고, `viewset.Custom{Name: "ensure", Path: "ensure", Method: http.MethodPost}`는 컬렉션에 `POST /api/labels/ensure/`를 추가한다. 인증된 계정, 권한, 입력 순서, 커밋을 확인할 시점과 응답은 각 endpoint가 정한다. [레이블 등록](../examples/helpdesk/api.go) · [확보 명령](../examples/helpdesk/label_ensure.go)

`viewset.New(authentication, models...)`가 경로 충돌을 검사한다. 단독 API는 `OpenAPI(title, version, policy)`에 앱의 실제 `api.JSONPolicy`를 전달한다. Article은 시작할 때 만든 문서의 경로를 설치한다. Helpdesk처럼 여러 API를 조합할 때는 `Endpoints()`와 다른 typed endpoint를 `endpoint.Collect`에 함께 전달한다. [Article 등록](../examples/article/apiapp/openapi.go) · [Helpdesk 등록](../examples/helpdesk/api.go)

Article은 목록과 단건 GET에 사용한 설정을 `viewset.HeadOf`에 전달한다. HEAD에서도 같은 권한·필터·조회와 상태 코드를 적용하며 HTTP 응답에는 대응하는 GET의 본문 길이와 빈 본문이 실린다. `viewset.Options`에는 경로의 조회 권한을 지정한다. 등록된 메서드로 `Allow` 헤더와 응답 목록을 만들며 단건 OPTIONS에 모델 조회는 필요하지 않다. 생성 응답은 `WithHeader("Location", 설명, true)`로 필수 헤더를 선언하고 트랜잭션 안에서 새 행의 URL과 응답을 준비한다. [목록과 단건 설정](../examples/article/apiapp/openapi.go) · [생성 응답](../examples/article/apiapp/model_actions.go) · [등록 충돌과 메서드 검사](../api/viewset/router_test.go)

### 단건 생성과 일괄 생성의 계정별 요청 한도

Article API는 계정당 최근 1분 동안 단건과 일괄 생성을 합해 기본 60건을 허용한다. 어댑터를 여러 개 구성한다면 시작할 때 만든 `quota`를 각각의 `apiapp.WithCreationThrottle(quota)`에 전달한다. 같은 계정은 Session과 Bearer를 바꿔도 이미 사용한 한도를 공유한다. 유효한 자격 증명과 생성 권한을 확인한 뒤 입력을 읽으므로 잘못된 본문은 승인 한 건을 사용한다. 초과 요청의 응답에서 클라이언트는 `Retry-After`를 정수 초로 읽을 수 있다. [예제의 설정](../examples/article/apiapp/app.go) · [외부 Go 클라이언트](../api/openapi/consumertest/testdata/client/cmd/consumer/article_throttle.go)

### Article API의 경로 버전 선택

인증된 Article 프로젝트는 `/api/articles/`, `/api/v1/articles/`, `/api/v2/articles/`에서 같은 데이터와 계정 권한을 사용한다. v2의 목록 응답에는 현재 페이지 번호 `page`와 크기 `page_size`가 들어간다. 다음·이전 링크와 생성 응답의 `Location`은 요청한 버전으로 돌아간다. 각 버전의 `openapi.json`은 Article 조회 권한을 요구한다. [Article 경로 등록](../examples/article/apiapp/versions.go) · [두 버전의 네이티브 요청](../examples/article/versioned_api_test.go)

앱에서 `api.NewPathVersions("/api/", "v1", "v2")`로 허용할 버전을 선언한다. `Select("")`는 기본값인 v1을 고른다. 선택한 값을 `viewset.Config.Version`에 전달하면 같은 모델 등록으로 버전별 경로를 만들 수 있다. `PathVersion.Reverse`는 해당 버전의 경로 이름을 사용한다. Article의 `PublishedRoutes()`는 기존 경로와 두 버전을 함께 등록한다. 여러 사이트 인스턴스에서 한도를 공유하려면 각 구성의 `WithArticleCreationThrottle`에 같은 정책을 전달한다. [경로 선택과 역방향 생성](../api/versioning.go) · [사이트 설정 예제](../examples/article/internal/siteapp/version_api_test.go)

## 템플릿에서 목록의 위치 표시

Helpdesk의 티켓 편집 폼은 현재 페이지에 표시한 폼의 순번과 총수를 반복문에서 읽는다.

```html
{% for row in rows %}
  <fieldset><legend>Ticket {{ forloop.counter }} of {{ forloop.length }}</legend></fieldset>
{% empty %}No tickets.{% endfor %}
```

리스트를 역순으로 표시하려면 `{% for row in rows reversed %}`를 사용한다. `counter`와 `counter0`는 표시 순서에서 증가하고
`revcounter`와 `revcounter0`는 감소한다. `first`와 `last`도 표시 순서를 따른다. 중첩 반복문이나 그 안에서 포함한 템플릿은
`forloop.parentloop.counter`로 바깥 행의 위치를 읽을 수 있다. 빈 목록의 `empty` 블록은 들어오기 전의 컨텍스트를 사용한다.
[Helpdesk 폼](../examples/helpdesk/editor_templates/tickets.html) · [Django 반복문 기준](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/#for)

마지막 `reversed`는 역순 지정자로 해석한다. 기존 소스에서 `{% for row in reversed %}`처럼 목록 이름으로 사용했다면 그 값을
`rows` 등의 이름으로 전달한다. `Engine.Render`는 입력 목록과 큰 문자열을 검증하는 동안에도 요청 취소를 확인한다.
잘못된 값은 `templates.ValueError.Path`에서 `rows.11.labels.1` 같은 경로를 확인할 수 있다.

`for`의 목록 식에서 따옴표로 감싼 필터 인수는 공백, `|`, `:`와 `reversed`라는 단어를 그대로 담을 수 있다.
닫는 따옴표 뒤에 별도로 쓴 `reversed`가 순회를 뒤집는다. 필터 적용 결과가 목록이면 각 원소를 순회하고,
빈 목록이나 null이면 `empty` 분기를 렌더링한다. [인수와 역순의 실행 예](../templates/testdata/for-loops-django61.json)

### 템플릿 변수와 부분 템플릿의 입력

Helpdesk는 티켓 행의 필드 이름에 같은 접두사를 쓰고, 폼 전체 오류와 개별 행 오류를 같은 부분 템플릿으로 표시한다.

```html
{% with prefix=row.prefix %}
  <input name="{{ prefix }}-subject" value="{{ row.subject }}">
  {% include "ticket_errors.html" with errors=row.errors only %}
{% endwith %}
```

`with`의 오른쪽 식은 모두 블록에 들어가기 전의 값으로 계산한다. 따라서 `{% with title=row.subject previous=title %}`에서 `previous`는 바깥의 `title`을 읽는다. 블록이 끝나면 기존 이름을 다시 쓸 수 있다. `{% with row.subject as title %}` 형식도 사용할 수 있다.

문자열 리터럴에서 `\\`는 역슬래시 하나를, 여는 따옴표와 같은 따옴표 앞의 역슬래시는 따옴표 하나를 나타낸다. `{% with path="C:\new\templates" %}{{ path }}{% endwith %}`는 `C:\new\templates`를 표시한다. 실제 줄바꿈이나 탭은 컨텍스트의 문자열 값으로 전달할 수 있다.

`include`는 시작할 때 확인한 파일 이름을 받는다. `with`로 넘긴 이름은 해당 파일 안에서 바깥 이름을 가린다. `only`를 쓰면 전달한 값으로 새 컨텍스트를 구성하므로, 바깥 반복문의 위치가 필요할 때도 이름을 붙여 넘긴다. URL 역변환과 CSRF 토큰은 `Engine.Render`에 명시한 요청별 기능을 사용한다. 문자열과 템플릿의 인용 리터럴은 HTML로 출력할 때 이스케이프되며, 앱이 만든 `TrustedHTML`만 그 신뢰 속성을 유지한다. [Helpdesk의 오류 표시](../examples/helpdesk/editor_templates/ticket_errors.html) · [Django의 변수 범위](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/#with) · [부분 템플릿 인수](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/#include)

### 집계 값이 없을 때 표시할 문구

Helpdesk는 비용·평균 노력·총 경과 시간의 집계 값이 SQL NULL이면 `templates.Null()`을 전달한다. 템플릿에서는 표시할 문구를 한 번 정해 세 열에 쓴다.

```html
{% with fallback="Not set" %}
  <td>{{ row.cost|default_if_none:fallback }}</td>
  <td>{{ row.effort|default_if_none:fallback }}</td>
  <td>{{ row.elapsed|default_if_none:fallback }}</td>
{% endwith %}
```

`default_if_none`은 명시적인 null에 대체값을 적용한다. 빈 문자열은 빈칸으로, 0과 거짓은 각각 `0`과 `False`로 표시한다. `default`는 빈 문자열·빈 목록·0·거짓에도 대체값을 적용한다. 두 필터 모두 인용 문자열이나 현재 범위의 이름·객체 경로·목록 인덱스를 인수로 받는다. 대체값도 원래 값의 HTML 이스케이프 속성을 따른다. [Helpdesk 집계 화면](../examples/helpdesk/editor_templates/summary.html) · [Django 6.1의 기본값 필터](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/#default-if-none)

### 변경 이력의 필드 목록 표시

Article Admin의 이력 템플릿은 `{{ entry.changed|join:", " }}`으로 감사 기록의 필드 이름을 저장된 순서대로 표시한다. 예를 들어 제목·게시 여부·요약이 함께 바뀌면 `[title, published, summary]`로 보인다. 생성과 삭제처럼 필드 목록이 비면 `[]`로 표시한다. [Admin 이력 화면](../admin/site_templates/history.html) · [Django의 join](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/#join)

목록을 합친 뒤 소문자로 표시하려면 `{{ names|join:", "|lower }}`를 쓴다. 예를 들어 `["İSTANBUL", "ΟΣ"]`는 `i̇stanbul, ος`로 표시된다. 첫 글자는 `i`와 결합점 U+0307 두 코드 포인트다. `ΟΣ`의 마지막 글자는 `ς`가 되고, `ΟΣΑ`의 가운데 글자와 단독 `Σ`는 `σ`가 된다. [유니코드 변환과 이스케이프 비교](../templates/testdata/join-django61.json)

목록의 문자열과 구분자는 HTML로 이스케이프한다. 애플리케이션이 `templates.TrustedHTML`로 넘긴 조각은 그대로 렌더링한다. 구분자에 쓴 템플릿 리터럴에도 일반 문자열 규칙을 적용한다. 여러 단계에서 값을 합쳐도 렌더링 한 번에 순회할 원소 수와 중간 HTML의 총 바이트 수는 각각 `MaxLoopItems`와 `MaxOutputBytes` 안에 있어야 한다. [입력별 동작과 고정 기준의 차이](../work/0141-template-language-and-extensions.md#목록의-결합과-html)

### Go 필터를 템플릿에서 사용

Helpdesk는 집계한 우선순위와 미결 비율을 정수로 전달한다. 페이지를 만들 때 `templates.Config.Libraries`에 `helpdesk.tickets`를 등록한다. 집계 화면은 이 라이브러리에서 필요한 두 필터를 불러온다.

```html
{% load ticket_priority open_percent from helpdesk.tickets %}
{{ row.priority|ticket_priority }}
<data value="{{ row.open_basis_points }}">{{ row.open_basis_points|open_percent }}</data>
```

미결 비율이 6,666베이시스포인트이면 HTML의 기계 판독값과 JSON API는 정수 `6666`을 제공하고, 화면에는 `66.66%`가 표시된다. 우선순위 필터는 모델의 선택지 레이블과 과거에 저장한 int64 값을 처리한다. [필터 등록과 구현](../examples/helpdesk/template_filters.go) · [집계 템플릿](../examples/helpdesk/editor_templates/summary.html)

애플리케이션 필터는 이름, 인수 규칙, `func(context.Context, templates.Value, ...templates.Value) (templates.Value, error)`를 선언한다. 기본값은 추가 인수 0개다. `FilterOptionalArgument`와 `FilterRequiredArgument`는 리터럴이나 현재 범위의 변수를 하나 받는다. 콜백이 반환한 `String`은 이스케이프된다. 신뢰한 Go 코드가 만든 HTML에는 `TrustedHTML`을 명시한다. 같은 엔진이 여러 요청에서 콜백을 호출하므로 콜백은 동시 사용과 작업 취소를 처리해야 한다. [공개 API](../templates/library.go) · [이름 범위와 자원 한도](../work/0141-template-language-and-extensions.md#애플리케이션이-등록하는-필터)

### 폼 오류의 기본 문구 고르기

Helpdesk 티켓 편집기는 필드별 메시지가 있으면 그 내용을 표시한다. 선택한 필드에 전용 문구가 없으면 템플릿이 공통 메시지를 표시한다.

```django
{% firstof error.message "Check this value." %}
```

`firstof`는 왼쪽부터 평가해 처음 참인 값을 출력한다. 누락·null·빈 문자열·빈 목록·빈 객체·0·거짓을 건너뛴다. 모든 후보가 거짓이면 빈 문자열을 표시한다. `{% firstof error.message fallback as label %}`은 렌더링된 텍스트를 현재 범위에 저장한다. 예를 들어 일반 문자열 `A&B`에서 만든 `label`의 길이는 `A&amp;B`의 다섯 글자짜리 엔티티를 포함해 7이다. `{{ label }}`은 브라우저에 `A&B`로 보인다. [실제 오류 템플릿](../examples/helpdesk/editor_templates/ticket_errors.html) · [Django firstof](https://docs.djangoproject.com/en/6.1/ref/templates/builtins/#firstof)

### Go 태그로 페이지 링크 만들기

Helpdesk 집계 핸들러는 현재 쿼리 결과로 이전·다음 페이지의 존재 여부를 판단한다. 템플릿은 앱이 등록한 태그에 페이지 번호와 두 필터 값을 넘겨 링크를 만든다. 없는 페이지는 `Null`을 받아 링크를 생략한다.

```django
{% load ticket_summary_url from helpdesk.tickets %}
{% ticket_summary_url next_page min_open=min_open min_open_basis_points=min_open_basis_points as next %}
{% if next %}<a href="{{ next }}">Next page</a>{% endif %}
```

엔진을 생성할 때 `templates.Library.Tags`에 `SimpleTag`의 이름, 순서가 있는 `TagParameter` 목록과 함수를 등록한다. 함수는 첫 인수로 렌더링의 `context.Context`를 받아 취소를 확인하고, 선언한 템플릿 인수는 `args.Member("page")`처럼 이름으로 읽는다. 선택 인수의 기본값은 함수가 제공하며, 생략된 인수는 멤버가 없다. `as`로 저장하면 나중에 읽을 때 텍스트를 HTML 이스케이프한다. 요청별 URL 역변환과 CSRF는 기존 요청 권한을 사용한다. [실제 등록과 링크 생성](../examples/helpdesk/template_filters.go) · [공개 타입](../templates/tag.go)

### 프로젝트의 Admin 템플릿 교체

Article은 `admin.SiteConfig.TemplateOverrides`에 앱에 포함한 파일시스템을 전달한다. `site_title.html` 한 파일이 로그인 페이지 제목과 로그인 뒤 Admin 첫 화면의 제목에 사용된다. 로그인 폼, CSRF 입력, 등록 모델 목록과 로그아웃은 기본 템플릿에서 읽는다. [Article의 구성](../examples/article/internal/siteapp/siteapp.go) · [프로젝트 제목](../examples/article/internal/siteapp/admin_templates/site_title.html) · [기본 화면](../admin/site_templates/index.html)

일반 앱은 `templates.New(projectFS, templates.Config{Fallbacks: []fs.FS{appFS, defaultsFS}})`처럼 탐색 순서를 지정한다. 파일마다 처음 찾은 소스를 선택하므로 프로젝트의 부분 템플릿을 기본 화면에서도 사용할 수 있다. `Config.Root`는 각 파일시스템에 적용된다. 기본 소스 수 한도는 32이며 선택한 파일이 전체 파일 수·내용 바이트·파싱 노드 예산을 공유한다. 컴파일 오류는 선택한 파일의 이름과 위치를 알려 주고 여러 소스에서는 1부터 센 소스 번호를 제공한다. 수정한 파일을 사용하려면 새 엔진을 생성한 뒤 성공한 결과를 게시한다. [로더 API](../templates/config.go) · [Django의 템플릿 로더](https://docs.djangoproject.com/en/6.1/ref/templates/api/#loader-types)

### Helpdesk 화면의 템플릿 수명

같은 Helpdesk 애플리케이션에서 집계·미리보기 등 일곱 페이지는 처음 화면을 구성할 때 컴파일한 내장 템플릿을 공유한다. 티켓 편집기는 최대 응답 8 MiB와 반복 20,000회를 적용하는 별도 엔진을 쓴다. API만 구성하면 이 템플릿을 읽지 않는다.

각 요청은 렌더링에 필요한 값과 CSRF·URL 기능을 전달한다. 엔진이 보관하는 것은 컴파일한 템플릿이다. 새 애플리케이션은 자체 엔진을 만들며, 컴파일 오류가 발생하면 다음 화면 구성에서 다시 시도할 수 있다. [Helpdesk의 엔진 소유권](../examples/helpdesk/template_filters.go) · [동시 구성과 제한 검증](../examples/helpdesk/template_lifetime_test.go)

## OpenAPI와 client

### 브라우저에서 API 문서와 자원 사용

인증된 Article 사이트에서 `/admin/login/`으로 로그인한 뒤 `/docs/api/`를 연다. 화면이 기본 문서 `/api/v1/openapi.json`을 읽으면 메서드나 경로로 연산을 찾을 수 있다. 목록 조회에서 검색어나 페이지를 입력하고 **Send request**를 누른다. 응답의 **Next page**와 **Previous page**를 누르면 해당 GET 양식으로 이동해 결과를 읽는다. 생성한 자원은 201 응답의 **Open created resource**로 연다.

쓰기에 필요한 권한이 있는 계정에는 JSON 입력 양식이 보인다. 화면은 인증된 조회에서 받은 CSRF 토큰으로 요청을 보내고 입력한 JSON 원문과 응답 숫자의 자릿수를 보존한다. 요청을 받는 API는 현재 계정과 실제 자원의 권한을 다시 검사한다. 별도의 HTML 경로를 사용하므로 JSON 자원의 `Accept` 처리도 유지된다. [실제 Article 등록](../examples/article/internal/siteapp/siteapp.go) · [브라우저 실행](../examples/article/testdata/browser/explorer_probe.js)

앱에서 `browse.Routes`에 페이지 경로, 게시할 문서들의 URL과 `openapi.Document`, 문서를 보호하는 admission 및 permission 검사 함수를 전달한다. 제공한 순서가 문서 선택 순서다. 서버는 요청마다 해당 계정에 표시할 연산을 구하고, 브라우저는 같은 origin의 등록된 경로로 요청을 보낸다. [공개 설정](../api/openapi/browse/browse.go) · [필수·대안 권한 선언](../api/openapi/access.go)

외부 TypeScript 프로젝트는 생성기 tarball을 설치해 저장한 OpenAPI 문서와 연산 ID 목록으로 SDK를 만든다. 생성된 모듈의 JSON 런타임은 앱의 배포 의존성에 등록한다. [생성기 설치와 명령](../api/openapi/typescript/README.md#외부-typescript-프로젝트에서-사용)

**API document**에서 v1, v2 또는 기존 경로를 선택할 수 있다. 독립 브라우저 앱은 Article v2 패키지로 페이지를 읽고 Article을 생성한다. 목록·상세의 `HEAD`로 상태와 헤더를 읽고, `OPTIONS`로 그 경로의 메서드를 조회할 수 있다. 같은 계정의 단건·일괄 생성은 문서 화면과 설치형 클라이언트에서 한도를 공유한다. 429의 `Retry-After`는 다음 요청까지 기다릴 초를 나타낸다. [설치와 예제 코드](../examples/article/browser-client/README.md)

같은 npm 패키지의 `@godj-example/article-client/identity`를 import하면 로그인한 세션에서 그룹을 조회하고, 읽어 둔 `bigint` 버전으로 조건부 수정을 보낼 수 있다. [설치한 SDK에서 그룹 수정](../examples/article/browser-client/README.md#그룹-조회와-수정)

계정 도메인이 설치된 Article 사이트의 `/docs/identity/`는 `/api/identity/openapi.json`과 같은 관리 권한으로 열린다. 그룹 조회 권한으로 단건 GET을 보내면 **Response**에 `Revision`이 표시된다. 변경 권한이 있는 계정으로 PATCH를 선택하고 그 값을 `If-Revision`에 입력한다. 200 응답에서 다음 버전을 확인한다. 412를 받으면 단건을 다시 읽고 현재 이름·버전을 확인한 뒤 편집한다. 문서에 선언된 응답 헤더는 실제 상태별로 표시하고 숫자 자릿수는 원문을 유지한다. [Identity 문서 화면의 사용·검증](status/TEST_EVIDENCE.md#identity-문서-화면에서-그룹-버전으로-편집)

Helpdesk에서는 `DocumentationRoutes(helpdesk.ViewLabel, webAuth.Authorized)`를 등록한다. 운영자가 문서 화면에서 호출한 목록과 상세는 배정된 Category를 따른다. 다른 Category의 레이블을 대상으로 한 조회·수정에는 404가 표시된다. [Helpdesk 설정과 사용법](../examples/helpdesk/README.md#json-api)

계정 도메인을 준비한 Article 개발 서버에서는 Admin에 로그인해 `/docs/api/` 또는 `/api/openapi.json`을 연다. 두 경로는 Article 조회 권한을 사용한다. public-only 구성은 공개 경로만 등록한다.

[Article operation 선언](../examples/article/apiapp/openapi.go)은 실행 route와 같은 원본이며, serializer Spec에서 full/partial
요청과 응답 schema를 가져온다. 독립 구성에서는 `articleAPI.OpenAPI()`의 오류를 처리하고 반환한 `Document.Response()`를
application이 선택한 인증·권한 handler로 감싸 게시한다. Article middleware는 같은 `articleAPI.Middleware()`에서 가져온다. `Document.Bytes()`는 파일이나 client 도구에 전달할 수 있는 복사본이다.
`Document.Routes()`에는 설명한 API route만 있고 문서 조회 route를 자동 추가하지 않는다.

Model serializer를 이미 갖고 있다면 다음 공개 투영 API를 사용한다. `spec`은 실제 binding·encoding에 쓰는 같은 Spec이다.

| 용도 | 호출 |
|---|---|
| Full 입력 | `openapi.RequestSchema(spec, serializers.ModeFull)` |
| Partial 입력 | `openapi.RequestSchema(spec, serializers.ModePartial)` |
| ModelEncoder 응답 | `openapi.ModelResponseSchema(spec)` |

각 호출의 schema와 오류를 처리한다. [Typed endpoint](../api/endpoint/README.md)의 `endpoint.New`는 같은 admission과
typed 입력·출력에서 handler와 OpenAPI operation을 함께 만든다. `endpoint.Collect`로 operation/schema를 모으고
`openapi.New`로 전체 문서를 검증한다. 수동 handler를 사용하는 경로는 `openapi.Operation`에 route·permission·query·
body·response를 명시하고 같은 authentication·permission으로 handler를 보호한다. 실제 middleware 설치와
transaction·응답 게시의 책임은 application이 유지한다.

Full 입력의 `title`은 필수이고 생략한 `published`는 false다. PATCH는 생략한 값을 바꾸지 않으며 `summary:null`과
`summary:""`를 구분한다. Read-only `id`는 입력 schema에서 빠진다. Trim 후 길이·빈 문자열 규칙은 `x-godj-normalization`에,
body·문자열 byte 제한과 query의 세부 오류 규칙은 설명에 기록한다. 일반 JSON Schema 검사만으로 모든 runtime 제한을 재현할 수 없다.
Session unsafe 요청은 session·CSRF cookie와 masked header를 함께 요구한다. Bearer로 구성한 API의 문서는 HTTP bearer만 표시한다.

타입을 여러 operation에서 공유할 때는 `openapi.NamedSchema{Name: "Ticket", Schema: ticketSchema}`를 `Config.Schemas`에
등록하고 `openapi.Ref("Ticket")`의 결과를 쓴다. 이름의 중복·미해결 참조·순환은 문서를 게시하기 전에 실패한다.
공통 오류 `GoDjAPIError`는 문서가 소유하므로 재선언하지 않는다. 구조가 같은 타입을 자동으로 합치지 않는다.

JSON negotiation을 설치하는 application은 `api.NewJSONPolicy("/api/")`로 만든 같은 policy의 `Middleware()`와
`openapi.Config.JSONPolicy`를 사용한다. Zero policy에는 406이 없다. 한 dynamic route 일부에만 적용되는 prefix는 거부한다.

Helpdesk는 `application.API(helpdesk.APIConfig{Authentication: authentication, AppendAudit: appendAudit})`로
`Routes()`와 `OpenAPI()`를 얻는다. `appendAudit`는 전달받은 transaction 안에서 기록하고 별도 commit을 하지 않는다.
티켓 CRUD·bulk·우선순위 명령, Label·연결·보고서와 집계·비용/기한 미리보기를 같은 선언에 연결한다.
현재 Category는 application이 소유하고 생성 입력에서 category/id를 받지 않는다. Helpdesk에는 기본 Accept negotiation
정책이 없으며, [각 경로의 입력·권한·실패 계약](../examples/helpdesk/README.md)을 따른다.

[실제 HTTP client 회귀](../examples/article/apiapp/openapi_test.go)는 문서와 생성·PATCH·HEAD의 응답을 대조한다.
[고정 ogen v1.24.0의 Go SDK](../api/openapi/consumertest/README.md#다른-go-애플리케이션에서-sdk-사용)는
Article Bearer·Session·v2 Session, Helpdesk Session, Identity Bearer·Session과 Account Session의 일곱 프로필을 제공한다.
일반 통합 검사에서는 별도 앱이 버전 의존성으로 설치한 SDK로 HTTP를 호출한다.
생성물과 입력 문서·설정·의존성 체크섬의 일치도 확인한다.

```sh
make api-client-dependencies
go test -count=1 ./api/openapi/consumertest
```

Session은 실제 cookie·CSRF를 사용한다. Article/Helpdesk와 Identity 관리 client는 parent가 준비한 session에서 시작하고,
Account client는 제품 login Form을 제출해 session을 만든 뒤 생성 password/reset API와 제품 logout을 사용한다.
Reset 메일 조회는 fixture만 제공하며 제품 endpoint가 아니다. 임의 generator나 다른 언어의 정수/nullable 동작은
별도 검증이 필요하다. 위 명령의 실행 위치·환경은 [검증 전략](TESTING.md)을, 문서/생성물 변경은 회귀 README의 갱신 절차를 따른다.

### Go에서 Article v2 사용

v2 문서로 생성한 `articlev2session` 패키지에서 목록·단건의 읽기와 메서드 조회, 생성·수정·삭제를 호출한다. 세션 쓰기에는 쿠키 저장소의 현재 CSRF 쿠키와 가장 최근 안전한 응답의 `X-Godj-Csrftoken` 값을 함께 전달한다. `HEAD`와 `OPTIONS`도 새 토큰을 돌려줄 수 있다. 생성 성공의 `Location`은 v2 상세 경로다. `PUT`에서 생략한 `published`에는 기본값이 적용되고, 생략한 `summary`는 보존된다. [외부 Go 앱의 사용 예](../api/openapi/consumertest/testdata/client/cmd/consumer/article_version.go) · [버전 간 요청 한도](../api/openapi/consumertest/testdata/client/cmd/consumer/article_throttle.go)

## PostgreSQL

공통 선택·검증·backend opener는 [settings/database](../settings/database/README.md)가 제공한다.
예제의 환경변수 이름과 명시적 선택 정책은 [databaseconfig](../examples/article/databaseconfig/config.go)가 소유한다.
SQLite 환경변수를 해제하고 caller-owned URL/schema를 사용한다. URL에 있는 credential은 출력하거나 문서에 복사하지 않는다.

```sh
unset GODJ_ARTICLE_SQLITE_DATABASE
export GODJ_ARTICLE_POSTGRES_URL="$MY_POSTGRES_URL"
export GODJ_ARTICLE_POSTGRES_SCHEMA="godj_article_demo"
"$godj_demo_dir/godj" migrate --project examples/article/godj.toml
"$godj_demo_dir/godj" createsuperuser --project examples/article/godj.toml
"$godj_demo_dir/godj" runserver --project examples/article/godj.toml
```

DB/schema의 생성 권한과 isolation은 caller가 준비한다. Tests의 pinned PostgreSQL 환경과 임의 production 배포는 같은 검증이 아니다.
현재 backend 제한은 [BACKEND_MATRIX](BACKEND_MATRIX.md)에 있다.
