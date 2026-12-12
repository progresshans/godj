# 테스트 증거

현재 변경의 실행 결과는 이 파일에 한 번만 기록한다. 설계 채택, 코드 존재, 특정 환경에서의 검증은 서로 다른 상태다.
미실행·비대상·환경 실패를 PASS로 표현하지 않으며 다른 source의 성공을 현재 실행 결과로 옮기지 않는다.

## 개발 빌드와 조회 통합

[#65](https://github.com/progresshans/godj/pull/65)는 화면 통합 후 같은 소스에서 지역화, Article HTTP 예제, 명명한 모델과 관계 조회, 문자열 함수 두 묶음을 검증한다. 개별 PR의 이전 실행은 해당 커밋의 근거로 남긴다. 아래는 Apple Silicon과 Go 1.26.5에서 단계별로 실행한 범위다. [통합 CI](https://github.com/progresshans/godj/pull/65/checks)

- SQLite 공개 검사 16개 파일은 패키지 선언 이외의 내용이 같다. `go test -trimpath -count=1 -json ./db/sqlitetest`가 상위 86개와 하위 포함 1,997개를 통과했다. [기존 main의 관계 제품](https://github.com/progresshans/godj/actions/runs/48946762903)에서 Linux 여섯 조합과 Apple Silicon 일반 모드의 동일 이름을 확인했다. Darwin 경계의 8개 테스트 파일에서 필요한 상위 3개와 하위 포함 7개가 통과했다. [선택과 전체 컴파일 복귀 조건](../../scripts/ci/darwin_boundary.py)
- 생성 앱의 명명한 문자열 열과 nullable 관계를 함께 읽는 검사를 추가했다. SQLite에서 [생성 소비자](../../codegen/consumertest/related_expression_test.go)의 실제 실행 15건을 확인했다. 두 DB의 고정 Django 비교는 원격 작업이 맡는다.
- [앱별 생성 식별자](../adr/0036-project-schema-generated-bundle-and-recoverable-publication.md#앱을-다시-빌드하는-조건)를 적용한 후 12개 프로젝트의 Go와 manifest 192개를 다시 생성해 일치를 확인했다. 두 앱의 관계 예제에서 작성자 필드를 수정하자 블로그의 빌드 ID와 Go 캐시 객체가 유지됐다. 이전 단일 파일 17개, 앱 전체, 이전 패키지 이름과 첫 모델 이전의 빈 앱 파일은 각각 컴파일에서 거부됐다. 사용자 편집 거부, 게시 중 실패와 프로세스 중단 복구도 확인했다.
- [모듈 작업 공간](../TESTING.md#macos의-임시-모듈-캐시)은 명령·생성 후보 관련 23건 중 필수 관측 15건을 포함해 통과했다. SQLite·pgx·templ·gettext의 의존성 목록과 프로젝트 체크섬이 같은 조건에서 새로 준비한 파일은 345,873,237바이트였고 복제 후 Go가 추가한 파일은 27,596,535바이트였다. 파일 크기는 SSD에 기록한 물리 바이트와 다르다.
- [개발용 템플릿](../DEVELOPER_EXPERIENCE.md#templ-화면-개발과-배포) 26개의 문구 954개를 대조했다. 파일 필수 계정·SQLite의 첫 기동과 재시작에서 Chromium으로 두 계정의 일반·인쇄 화면과 API를 확인했다. 개별 기동 시간은 호스트와 캐시 상태에 따라 달라진다.

## Q2 문자열 결합과 부분 추출

선행 [PR #67](https://github.com/progresshans/godj/pull/67)의 제출 커밋 `e7adae340`에서는 외부 프로그램의 `text.Concat(...).Replace(...).Right(...)`가 `text.Concat undefined`로 실패했다. [구현 커밋](https://github.com/progresshans/godj/commit/dff1041def5a21e3efa14382041ac784881ce93a)에서 같은 프로그램과 두 실제 앱을 실행했다.

- Go 1.26.5 darwin/arm64의 Article은 제목에서 `한`을 찾아 `[한글]`을 반환했고 저장된 원문의 앞뒤 공백을 보존했다. 기존 표시 키 예제까지 2/2가 통과했다. 별도 생성 앱에서 `GET /search?q=É`는 같은 관계의 제목에서 두 행을 찾아 모두 `É한`을 반환했다. [Article](../../examples/article/articleapp/text_report_test.go) · [생성 앱](../../codegen/consumertest/testdata/relatedexpression/composed_text_test.go)
- 로컬 Django 6.1·Python 3.14.3·SQLite 3.50.4·PostgreSQL 17.5에서 새 관측 6종을 DB별로 생성했다. 양 DB의 생성 앱 runtime 27개와 새 관측 비교 15개는 상위·하위 실행을 포함해 42/42, skip 0이었다. Go 실행 JSONL의 SHA-256은 `8d3f7fd47eb0822fb9e08c61c59ea29d468688abb11b975010140c9862773abe`다. 외부 소스 8개의 예상 컴파일 거부, 공통 Query·SQL compiler 패키지, CI 배정 검사도 확인했다.
- 문자열 `ab한é`에서 위치 식이 −2, 길이가 2일 때 SQLite는 `한é`, PostgreSQL은 빈 값을 반환했다. PostgreSQL의 위치 범위 초과와 음수 부분 문자열 길이는 각각 `22003`·`22011`로 대조했다. SQLite에서 우측 절단은 같은 조회에 너비를 두 번 바인딩한다. 그룹 크기 2와 3으로 자른 `abcdef`가 각각 `ef`와 `def`인 결과와, 인자가 포함된 UPDATE 뒤 rollback을 확인했다.

원격의 세 PostgreSQL 모드에서는 Django 6.1·Python 3.14.10·PostgreSQL 17.10과 SQLite를 사용한다. DB별 기준 27개, 생성 앱 84개의 run/pass, 컴파일 거부 8개를 요구한다. Linux amd64·arm64의 일반·race·CGO=0은 각각 별도 SQLite 생성 앱 14개를 실행한다. [원격 결과를 기록하는 PR](https://github.com/progresshans/godj/pulls?q=head%3Afeature%2Fquery-text-composition) · [검증 명령](../../conformance/runners/django/related_expression_reference/README.md)

## Q2 문자열 함수

기준 `a39b71d9`에서 `orm.Text(orm.Value[struct{}](" ab ")).Trim().Length()`를 사용하는 외부 Go 프로그램은 `undefined: orm.Text`로 컴파일되지 않았다. [제품·소비자 커밋](https://github.com/progresshans/godj/commit/0d452c83066db1abcf1f7d1ed5ec360ab8cb4de7)에서 같은 프로그램을 실행했다.

Go 1.26.5 darwin/arm64에서 실제 생성기로 만든 FK·역방향 관계 앱을 SQLite와 로컬 PostgreSQL 17.5(C collation)에서 실행했다. Go로 실행한 runtime 21개와 별도 로컬 Django 비교 11개는 상위·하위 검사를 포함해 32/32로 끝났으며 skip은 0개였다. 네이티브 Go 원본 JSONL의 SHA-256은 `8b5f8536aff2fc9c3f881202b47dafa9e45f3a32c05b125faaa22b90bc57e318`이다. 로컬 비교 환경은 Django 6.1·Python 3.14.3·SQLite 3.50.4·PostgreSQL 17.5다. 각 DB에서 관계 조회·필터 정렬·그룹·문자열 리터럴 10개에 대한 Django 결과와 Go 결과를 대조했다.

두 DB에서 `  Ab&É한  `을 다듬은 같은 행이 HTML에는 `Ab&amp;É한`, JSON에는 `Ab&É한`으로 표시됐다. 빈 문자열과 빠진 관계의 SQL NULL도 따로 확인했다. `a`와 NUL, `B`로 이뤄진 문자열에 대해 SQLite의 `Length`는 1을 반환하고 `Lower`·`Reverse`는 뒤쪽 문자도 처리했다. PostgreSQL은 같은 입력을 SQLSTATE `22021`로 거부했다. SQLite의 BLOB·잘못된 UTF-8 TEXT로 시도한 조회는 DTO를 만들기 전에 실패했다. 필드 값을 `Trim`·`Reverse`로 바꾼 뒤 transaction을 되돌려 두 DB의 원본이 보존됨을 확인했다.

별도의 Article 모델에서 제목 `  Go 한  `을 표시 키 `go 한`과 길이 4로 읽고 저장된 원문을 재조회했다. `query`, `db/internal/queryplan`의 Go 검사와 정수 필드를 `orm.Text`에 넣은 외부 프로그램의 컴파일 거부도 확인했다. [Article 검사](../../examples/article/articleapp/text_report_test.go) · [실제 생성 앱](../../codegen/consumertest/testdata/relatedexpression/text_test.go)

원격 PostgreSQL 생성 소비자 담당은 Python 3.14.10·Django 6.1에서 각 DB의 독립 관측 21개, Go의 runtime/reference 총 66개, 별도 컴파일 거부 6개를 요구한다. 필요한 원본과 재현 명령은 [관측기 안내](../../conformance/runners/django/related_expression_reference/README.md)에 있다. 최종 소스의 원격 결과는 해당 PR에서 확인한다.

## Q2 명명한 모델과 관계 조회

지역화와 [명명 관계 조회](https://github.com/progresshans/godj/pull/66)를 합쳐 12개 선언에서 각각 두 번 생성했다. 계정·계정 검증 앱·Article·Helpdesk의 생성 파일 56개가 달라졌다. 교체 후 다시 대조한 Go 파일과 manifest 192개가 일치했다. 외부 앱을 포함한 컴파일과 DB 실행은 해당 통합 소스의 CI에서 확인한다.

시작한 `main`은 `a39b71d9`다. 외부 게시글 소비자에서 작성자를 조인하고 리뷰어를 prefetch한 뒤
`AnnotateBlogPost`에 전달하자 생성된 prefetch 조회가 annotation 원본 인터페이스를 구현하지 않아 컴파일이 실패했다.
[제품·생성기·검사 변경](https://github.com/progresshans/godj/commit/23add2b1280d4f074ab17aa109ae29522ad85ee8)

Apple Silicon의 실제 SQLite에서 작성자 Ada, 리뷰어 Grace인 첫 게시글과 리뷰어가 없는 둘째 게시글을 읽었다.
ID에 1을 더한 값은 2·3이었다. 두 호출 순서 모두 전체 읽기와 관계 접근이 SQL 2회, 같은 조회의 두 번째 읽기가
추가 SQL 0회였다. 둘째 글만 반환하는 페이지는 총수 2와 계산값 3을 가져왔고 빈 리뷰어용 SQL을 실행하지 않았다.

Go 1.26.5에서 별도 모듈로 생성한 티켓 앱을 실제 SQLite와 로컬 PostgreSQL 17.5에서 실행했다.
분류·역방향 상세·라벨·집계, 페이지, DTO, 실패/재시도와 세션 검사를 포함한 명명 조회의 시작/통과 이벤트는
17/17이었다. 로컬 Django 6.1 (Python 3.14.3, SQLite 3.50.4)과 비교한 두 호출 순서는 티켓 6개 및
중복 라벨의 개수와 쿼리 수가 일치했다. 이 대조의 시작/통과 이벤트는 두 Go DB와 상위 테스트를 포함해 7/7이었다.
두 실행을 합친 raw JSONL의 SHA-256은 `1ef6f9ef8de870e5546879186533c167c5fbecd07d93b3151bdcb73d6ce4205e`다.
12개 프로젝트와 생성 기준 파일을 같은 생성기로 다시 출력해 변경 0건을 확인했다.

재현하려면 저장소에서 `go test -count=1 -run '^TestGeneratedNamedAnnotations$/^collections$' ./codegen/consumertest`를
실행한다. PostgreSQL은 테스트 전용 `GODJ_TEST_POSTGRES_URL`을 제공한다.
고정 Python 3.14.10·PostgreSQL 17.10의 양 DB Django 비교와 Linux·Darwin CI는 PR 실행의 소스와 결과를 확인한다.
[소비자](../../codegen/consumertest/testdata/namedannotation/collections_test.go) · [독립 기준](../../conformance/runners/django/collection_aggregate_reference/README.md)

### 모델 관계가 없는 결과의 컴파일 비용

`c51f92ad`의 macOS 26 Apple Silicon 계정 CLI 검사에서는 Go 캐시 복원에 성공했지만 두 외부 앱에서
`godj generate`가 각각 10분 5초와 10분 3초 만에 준비 제한에 도달했다. 직전 전역 CLI 빌드는 각각
25.25초와 5.57초였다. [실패한 명령과 단계별 시간](https://github.com/progresshans/godj/actions/runs/48905408349/job/150407018606)

결과 단계의 `ResultOf` 타입에 모델의 관계·변경 메서드까지 컴파일되던 경로를 제거했다. 모델 조회만 관계
디코더와 접근자를 만들고 일반 DTO는 자기 열만 읽는다. 동일한 `conformance/relationfixture/project`를
Go 1.26.5 darwin/arm64에서 전후 소스와 각각의 실제 의존성으로 비교했다. 두 모델의 Go 패키지 아카이브는
72,688,176바이트에서 48,694,062바이트가 됐고, 결과 단계별 prefetch 심볼은 546개에서 0개가 됐다.
같은 소스 경로·플래그·`-c=2`로 컴파일러를 전·후·후·전 순서로 실행한 시간은 전 3.333초·3.490초,
후 2.291초·2.194초였다. 이 측정은 한 생성 패키지를 대상으로 한다. 실제 계정 앱의 준비 시간은 해당 CI 로그에서 확인한다.
Apple Silicon의 SQLite 게시글 앱도 두 호출 순서로 다시 실행해 작성자·리뷰어·계산값·페이지와 SQL 수를 확인했다.

### amd64 race 소비자 실행 시간

첫 [PR 실행](https://github.com/progresshans/godj/actions/runs/48893596254)에서 `fe2b669e`의 SQLite·PostgreSQL 17.10
일반·race·CGO=0 관찰은 두 DB, 세 모드마다 명명 조회 17개와 컬렉션 134개의 run/pass가 일치했다.
같은 소스에서 Darwin 26의 계정 CLI 외부 앱은 Go 캐시를 복원하지 못한 러너에서 `godj generate` 준비가 10분을 넘었다.
[Mac CLI 로그](https://github.com/progresshans/godj/actions/runs/48893596254/job/150366398068)

Linux amd64 race의 일반 소비자 묶음 17~21번은 각각 21분 16초, 20분 34초, 25분 13초, 30분 31초와
35분에 도달했다. 21번은 21개 상위 테스트를 통과하고 두 테스트가 종료되기 전에 패키지 제한으로 중단됐다.
ARM64 race에서 쓰던 가중치로 같은 118개 일반 소비자를 결정적으로 재배정한다. 완료된 116개 테스트
시간을 새 배정에 대입한 최장 합계는 28분 8초다. 이는 실행 시간 예측이며 실패한 두 테스트의 시간을 0으로 넣은
계산이다. 이전 [main 실행](https://github.com/progresshans/godj/actions/runs/47028547067)의 완료 시간 전체로도
같은 배정을 대조했다. 16개 분리 계정 테스트, 다섯 일반 묶음, VM 수·순서·캐시 소유자, 35분 패키지·45분 step 제한은 유지한다.
실패 러너에서 수집한 발견 목록으로 변경 전후의 계획을 복원했다. 상위 테스트 134개와 필수 실행 항목
4,988개가 한 번씩 배정됐고, 여섯 Linux 환경 중 amd64 race의 17번부터 21번까지만 담당 테스트가 달라졌다.
[첫 실행의 원본](https://github.com/progresshans/godj/actions/runs/48893596254/artifacts/16585970769)

## L1 통합 검토와 표준 HTTP 응답

[#65의 첫 main 통합 실행](https://github.com/progresshans/godj/actions/runs/48961785024/job/150594245071)에서 파일을 요구하는 계정과 SQLite의 동시 화면 조회가 실패했다. 당시 로그에는 HTTP 200 검사가 실패한 위치만 남았다. Apple Silicon에서 같은 생성 앱과 Chromium 155.0.8059.12로 두 계정의 조회를 반복해 인쇄 응답 500과 세션 처리의 `SQLITE_BUSY`를 관측했다. 다른 요청의 세션 만료 시각 갱신과 일정 조회가 겹칠 수 있어, 세션 갱신과 조율되는 읽기 스냅샷에서 일정을 읽고 응답 생성 전에 종료한다.

로컬에서 Linux용 브라우저 검사 중 파일 필수 계정과 SQLite를 선택해 macOS에서 실행했다. 수정 후 첫 기동과 재시작 각각 두 계정의 일반 화면·인쇄·API 조회 24회를 통과했다. UTC 시각이 같고 서로 다른 언어·시간대가 유지됨을 확인했다. 원격 검사에서도 두 세션의 동시 조회와 반복 결과를 대조한다. [일정 조회](../../conformance/runserverproduct/testdata/starteraccount/internal/site/appointments.go) · [브라우저 검사](../../conformance/runserverproduct/testdata/starteraccount/preferences.cjs)

macOS arm64, Go 1.26.5에서 독립 도서관 HTTP 서버에 `Accept-Language: fr`로 요청했다. #64의 `8f159d64`는 한국어 HTML에 응답 언어 두 개 `["fr", "ko"]`를 보냈다. `11f18563`에서 같은 요청은 HTTP 200, `["ko"]`, 본문 `<html lang=ko>대출 현황</html>`을 반환했다. GET·HEAD·유한 스트림, 두 독자 언어를 명시한 응답, 외부 미들웨어가 지정한 언어와 반복 쿠키를 실제 HTTP 연결에서 각각 검사했다. [재현 경로와 검사](../../web/http_handler_test.go) · [수정 커밋](https://github.com/progresshans/godj/commit/11f185635b6fca6f09679cd4a726150629eb93d2)

계정·언어 미들웨어의 순서를 바꿔도 표준 핸들러에서 서울 시간대, 한국어와 `12,345`를 읽었다. 영어 전용 경로에서는 영어와 서울 시간대를, 익명 방문에서는 프랑스어와 사이트의 파리 시간대를 읽었다. 같은 계정 미들웨어를 중첩한 요청에서 선호 설정을 한 번 조회했고 표준 writer의 flush가 성공했다. i18n·web·계정과 두 실행 원본 해시 패키지의 집중 검사가 통과했다. [표준 HTTP 사용자 설정 검사](../../identity/account/preferences_http_test.go)

선행 #64의 PR CI에서는 같은 트리의 기본·사용자 정의·파일 필수 계정으로 초기/재시작과 SQLite/PostgreSQL을 확인했다. 인쇄 화면은 후속 통합 소스에 추가했다. 통합 CI의 Chromium 검증기는 일반 화면과 인쇄 화면에서 언어·날짜 문구·시간대·오프셋·UTC를 각각 읽어 비교하고, 별도 API 요청과 SQL로 같은 일정을 확인한다. [#64 실행](https://github.com/progresshans/godj/actions/runs/48854911263) · [#64 브라우저 원본](https://github.com/progresshans/godj/actions/runs/48854911263/artifacts/16561437133) · [통합 검사](../../conformance/runserverproduct/testdata/starteraccount/preferences.cjs)

통합 head `1e123e22`에서 빌드한 도서관 바이너리를 macOS의 독립 디렉터리에서 실행했다. 4개 언어·3개 시간대의 HTTP 표시 36건과 폼 제출 16건이 기준값과 일치했다. 폴란드어 22권은 `książki`, 캐나다 프랑스어에서 같은 원문 `Open`은 문맥에 따라 `Ouvrir`와 `Ouvert`로 표시됐다. [도서관 앱](../../examples/localized/README.md)

첫 통합 CI에서 생성 앱 여섯 구성의 초기 브라우저 검사가 `Vary` 개수를 세는 단계에서 실패했다. 같은 Chromium 155.0.8059.12로 재현하니 Playwright의 `headers().vary`는 실제 두 줄을 개행으로 이었고, `headersArray()`는 `Accept-Language`와 `Cookie`를 각각 반환했다. 검증기가 각 헤더 줄과 그 안의 쉼표 목록을 읽도록 고쳤다. 두 필드가 각각 정확히 한 번이어야 한다는 조건은 일반·인쇄 화면 모두에 적용한다. [실패 원본](https://github.com/progresshans/godj/actions/runs/48872391243/artifacts/16569816797)

## L1 계정에 저장한 언어와 시간대

12월 12일 macOS arm64의 Go 1.26.5로 `godj startproject example.com/started-site`를 실행하고 독립 모듈에서 `generate`, `makemigrations`, `generate --check`, `check`, `migrations check`, `migrate`, `createsuperuser`를 실행했다. `Appointment`의 제목과 시각을 한 번 등록한 후 프로젝트 서버를 빌드했다. SQLite와 CI가 고정한 Linux arm64 PostgreSQL 17.10 서비스에 각각 연결해 같은 바이너리를 재시작했다. [등록과 읽기 경로](../../conformance/runserverproduct/testdata/starteraccount/internal/site/appointments.go) · [HTML 화면](../../conformance/runserverproduct/testdata/starteraccount/internal/site/appointment.templ)

Chromium 155.0.8059.12의 독립 로그인 두 개에서 뉴욕·영어와 서울·한국어를 저장했다. 12월 11일 뉴욕 오전 10시 4분과 12월 12일 서울 오전 12시 4분이 같은 API 값 `2026-12-11T15:04:05.123456Z`를 가리켰다. 서버 종료 후 별도 SQL 연결에서도 같은 마이크로초의 일정 하나를 읽었다. 뉴욕에서 존재하지 않는 시각과 두 번 발생하는 시각은 각각 `ambiguous_timezone`으로 거절됐고, 정상 입력을 보내기 전까지 일정은 없었다. 다른 탭에서 설정을 바꾼 뒤 오래된 설정 화면과 일정 입력 화면을 제출하면 각각 409를 받았다. 재시작 후 두 설정이 복원됐고, 서울 계정의 설정을 지우자 프랑스어 쿠키와 UTC가 적용됐다. PostgreSQL 감사 기록에는 두 번의 최초 선택과 한 번의 해제를 나타내는 세 행에 필드 이름만 있었다. [브라우저 실행 코드](../../conformance/runserverproduct/testdata/starteraccount/preferences.cjs)

독립 CPython 3.14.10·Django 6.1에서 같은 순간, 지역별 표시와 시각 입력을 다시 관측했다. 새 파일의 세 표시값과 DST 검사 두 건 및 정상 변환 한 건이 일치했다. SQLite와 PostgreSQL에서는 계정 데이터가 있는 0004 스키마를 0005로 올리고 빈 선호값, 기존 로그인·권한·세션·감사 기록과 호스트 참조를 확인했다. [Django 실행](../../conformance/runners/django/account_locale_reference.py) · [관측 JSON](../../i18n/testdata/django61-account-preferences.json) · [기존 계정 이행 검사](../../internal/identitytest/permission_revision.go)

첫 Hosted 실행에서 생성 프로젝트에 복사하는 `.templ` 파일을 테스트 준비 코드가 Go 소스로 포맷해 브라우저 기동 전에 실패했다. 파일을 원본 바이트로 복사하고 감사 이벤트의 필드 이름을 선언 순서로 대조하도록 수정했다. macOS arm64에서 Linux용 테스트 세 파일의 빌드 조건만 로컬 Go overlay로 바꿔 custom 및 파일 필수 계정의 SQLite 흐름을 실행했다. 두 계정 구성 모두 생성, Chromium 입력, 프로세스 재시작과 독립 DB 검사까지 통과했다. 이 로컬 실행은 323.382초였다. [첫 실패](https://github.com/progresshans/godj/actions/runs/48852013895/job/150219869697) · [검토 PR](https://github.com/progresshans/godj/pull/64)

## L1 내장 Admin 화면 번역

CPython 3.14.10과 Django 6.1의 Admin에 로그인한 뒤 영어·한국어·프랑스어·폴란드어로 실제 그룹 목록·편집 화면 여덟 개를 열고 응답 언어와 컨트롤을 읽었다. 모델 폼의 참·거짓·미정 옵션을 포함한 공통 문구 17개를 GoDj와 비교했다. Apple Silicon의 Go 1.26.5에서 Admin 일반·race·CGO=0 검사, web·i18n 검사와 vet를 실행했다. 같은 언어를 미들웨어와 Admin이 각각 헤더에 추가하는 오류를 실제로 재현하고, 수정 후 두 경로를 조합했을 때 `Content-Language`가 한 번만 전달되는지 확인했다. [Django 관측기](../../conformance/runners/django/admin_interface_reference.py) · [공개 경로 비교](../../admin/locale_test.go) · [수정 커밋](https://github.com/progresshans/godj/commit/8dcf699634250795dd7a08a049a044493419a2f1)

같은 커밋의 Chromium 155.0.8059.12에서 SQLite에 저장된 `Choice owner` 레코드 하나를 같은 로그인 세션으로 열었다. 캐나다 프랑스어의 프로젝트 번역 `Enregistrer la fiche`, 한국어 `저장`, 영어 `Save`를 각각 읽었다. 관계 검색의 두 번째 페이지, 통신 실패와 재검색, 자바스크립트가 꺼진 화면에서 선택 키 `9007199254740993`가 유지됐다. 한국어 인라인에서 행을 추가하고 중간 행을 지우자 세 번째 행의 범례와 제거 버튼 이름이 각각 `2번 항목`, `2번 항목 제거`로 바뀌었다. 프로젝트 위젯의 프랑스어 안내와 앱이 지정한 업무 액션 이름도 대조했다. 별도 Helpdesk 예제에서 `Enregistrer`로 저장한 금액 `1234.50`과 순간 `2026-12-11T15:04:05.123456Z`를 API와 서버 종료 후 다시 연 SQLite에서 확인했다. [Admin 브라우저](../../admin/testdata/browser/interface_probe.js) · [Helpdesk 제출과 저장값 대조](../../scripts/ci/helpdesk_browser.py)

네 언어의 카탈로그에 원문 77개가 각각 있고 번역된 이름 매개변수들이 일치했다. GNU gettext 0.26과 실제 `godj makemessages --check`, `compilemessages --check`로 원문·내장 MO 네 개·프로젝트 MO 한 개를 재현했다. 독립 도서관 앱을 CGO=0로 빌드한 뒤 HTTP와 Chromium 각각에서 표시 36건, 제출 16건을 실행했다. [카탈로그와 오프라인 예제 검증](../../scripts/ci/project_messages.py) · [프로젝트 번역 사용법](../../i18n/README.md#admin-화면의-언어)

같은 소스로 빌드한 CLI의 `godj startproject example.com/localized-desk`로 독립 프로젝트를 생성했다. `generate --check`에서 파일 13개가 일치했다. `migrate` 후 첫 계정이 없는 SQLite에서는 홈이 200, Admin이 404였다. `createsuperuser`로 임시 운영자 한 명을 만든 뒤 같은 독립 바이너리를 재기동했다. Chromium에서 `/admin/login/`의 한국어·영어·프랑스어·폴란드어 요청 네 건이 모두 200이었다. 각 응답에 언어 헤더가 하나였고 문서 언어와 일치했다. 제목·사용자 이름·암호·제출 버튼과 실제 숨은 CSRF 입력도 확인했다. [생성 앱 실행 명령](../DEVELOPER_EXPERIENCE.md#새-프로젝트) · [SQLite·PostgreSQL 생성 앱의 브라우저 검사](../../conformance/runserverproduct/testdata/starteraccount/browser.cjs)

## L1 폼 검증 오류 표시

CPython 3.14.10·Django 6.1의 실제 필드와 폼셋에서 오류 코드와 문구를 관측했다. 언어 태그 112개에서 필수값·잘못된 타입·자릿수·수량 한도·복수형 등 54개 사례가 GoDj와 일치했다. GNU gettext로 Django 카탈로그를 다시 생성한 결과는 98개 파일, 428,582바이트, SHA-256 `d53adf260a56c4ddab18e9b5fd4061bcb829f750859bb517f438063c0f42bc10`이었다. [실제 Django 실행](../../conformance/runners/django/validation_message_reference.py) · [고정된 관측값](../../forms/testdata/validation-messages-django61.json) · [공개 Go 폼의 비교](../../forms/messages_test.go)

독립 도서관 앱은 네 언어에서 빈 값·`book`·`-1`·`22`를 실제로 제출한다. Chromium은 입력값·오류·오류 요소와 입력칸의 연결·문구의 언어를 검사하고, 수량을 고치면 같은 시간대로 책 수를 표시하는지 확인한다. Helpdesk는 일반 Admin 폼과 일괄 편집 폼의 오류, 유효한 수정 이후의 API와 SQLite를 확인한다. [도서관 실행](../../examples/localized/README.md#수량-입력과-오류-수정) · [Helpdesk 브라우저 제출](../../examples/helpdesk/testdata/browser/localized_form_probe.js)

Apple Silicon·Go 1.26.5의 [제품·예제 커밋](https://github.com/progresshans/godj/commit/a21764e087f313e171183510c3db09d68afd0a59)을 깨끗한 체크아웃에서 실행했다. 독립 도서관 앱은 오프라인 CGO=0 빌드 후 소스를 삭제하고 HTTP와 Chromium 155.0.8059.12에서 각각 기존 표시 36건과 오류·수정 제출 16건을 통과했다. 프랑스어 캐나다의 빈 값에는 프랑스어 `Indiquez le nombre de livres.`, 글자 입력에는 캐나다 프랑스어 `Saisissez un nombre entier de livres.`가 표시됐다. GoDj 기본 필드·폼셋과 Admin 명령 폼의 오류 검사는 로컬 normal·race·CGO=0에서 통과했다. [제품 비교와 실행 절차](../../scripts/ci/project_messages.py)

같은 커밋의 실제 Helpdesk Admin에서 영어·프랑스어 세션에 잘못된 금액과 날짜를 동시에 제출했다. 프랑스어 일괄 편집 행의 `31/02/2026`은 `invalid`, `Saisissez une date valide.`와 연결됐다. 수정 후 API 값과 서버를 종료한 뒤 다시 연 SQLite에서 금액 `1234.50`, 날짜 `2026-12-11`, UTC 순간 `2026-12-11T15:04:05.123456Z`가 일치했다. [브라우저·DB 검증](../../scripts/ci/helpdesk_browser.py)

Article의 [첫 Linux 통합 검사](https://github.com/progresshans/godj/actions/runs/48790755582/job/150002979155)에서 바뀐 화면을 예전 진단 문자열로 판정하던 검사를 발견했다. 실제 SQLite 앱에서 한글 201자를 제출해 `max_length`, 영어 문구의 한도 200과 실제 길이 201, 입력과 오류 ID 연결을 확인했다. 행과 감사 이력은 수정 전과 같았고 200자는 저장됐다. 기본 화면과 프로젝트 제목을 교체한 화면 모두 로컬에서 통과했다. [Article의 SQLite 사용자 경로](../../examples/article/admin_site_integration_test.go)

## L1 읽기 화면의 날짜와 시간

CPython 3.14.10·Django 6.1에서 날짜 네 형식, 시계 한 형식, 순간 두 형식의 출력을 독립적으로 관측했다. 107개 언어·지역과 대체 태그 5개에서 달력 날짜 16개, 시계 18개, 시간대를 지정한 순간 9개를 사용해 결과 11,200건을 비교했다. 윤일·연도 경계, 월 이름의 격, 정오·자정, 뉴욕의 두 01:30과 가나의 과거 오프셋 `-00:00:52`를 포함한다. Apple Silicon·Go 1.26.5에서 표시 API·폼·Admin 검사를 일반·race·CGO=0로 실행했다. [Django 관측과 데이터 생성](../../conformance/runners/django/locale_display_reference.py) · [Go 비교](../../i18n/display_test.go) · [표시 구현](https://github.com/progresshans/godj/commit/4259647bec4604b78cee9b541216fe488932b5d6)

[제품·예제 커밋](https://github.com/progresshans/godj/commit/0efa98496b73844d6ddee0aff836d85b63cad8dc)에서 독립 도서관 모듈을 오프라인·CGO=0로 빌드하고 소스 디렉터리를 지운 뒤 바이너리를 실행했다. 실제 HTTP 36건과 Chromium 155.0.8059.12의 36개 화면에서 네 언어·세 시간대의 반환 기한, 페이지 언어와 기존 문맥·복수형을 함께 대조했다. UTC `2026-12-12T04:30:05.123456Z`가 프랑스어 캐나다에서 뉴욕 `11 décembre 2026, 23 h 30`, 서울 `12 décembre 2026, 13 h 30`으로 보였다. [도서관 실행](../../examples/localized/README.md) · [정규 값과 브라우저 증거 검증](../../scripts/ci/project_messages.py)

같은 커밋의 Helpdesk 브라우저에서 프랑스어로 제출한 날짜는 프랑스어 목록의 `11 décembre 2026`, 영어 목록의 `Dec. 11, 2026`이었다. 두 목록의 원래 날짜와 UTC 마이크로초를 편집 폼·API·서버 종료 후 다시 연 SQLite와 대조했다. 조회 권한 계정의 Admin 상세에서는 같은 시간대와 저장값을 표시하고 NULL 필드는 비어 있었다. 지역 연도가 범위를 벗어나는 순간은 원래 UTC로 읽혔다. [실제 Admin 브라우저](../../examples/helpdesk/testdata/browser/localized_form_probe.js) · [조회 권한 HTTP 검사](../../admin/calendar_display_test.go)

## L1 지역별 폼 입력과 모델 저장

Django 6.1과 CPython 3.14.10을 사용해 107개 언어·지역 설정에서 입력 형식을 추출했다. 다섯 개 지역 대체·미등록 언어 사례를 더해 태그 112개를 다뤘다. 여섯 필드의 입력 36,400건과 기본 위젯 표시 2,464건을 실제 Django로 관측했다. Go 폼에서 입력 결과, 위젯 값, 바뀌지 않은 값의 재제출을 비교했다. CPython 3.12.13·3.13.15는 날짜·시각의 `24:00`과 `15.04`에서 3.14.10과 달랐다. 각 버전의 예상 결과로 두 차이도 검증한다. [기준 생성](../../conformance/runners/django/locale_format_reference.py) · [폼 결과](../../forms/localized_test.go)

Apple Silicon·Go 1.26.5에서 일반·race·CGO=0 폼 검사를 실행했다. Chromium 155.0.8059.12에서 프랑스어 Admin에 `1 234,50`과 `11/12/2026`을 제출했다. 먼저 잘못된 금액과 존재하지 않는 날짜를 넣어 오류와 원문 재표시, 저장 전 값을 확인했다. 정상 입력 후 같은 세션의 영어 편집 페이지, API와 서버 종료 후 별도 SQLite 연결의 금액·날짜·시간·UTC 순간을 비교했다. 시간대 모델 폼은 뉴욕의 12월 11일 15:04:05.123456을 UTC 20:04:05.123456, 서울의 다음 날 05:04:05.123456으로 확인했다. [제품 커밋](https://github.com/progresshans/godj/commit/e8e8340ede17ad2dfdcfd6cf9cd42f964d5ee14a) · [브라우저 제출](../../examples/helpdesk/testdata/browser/localized_form_probe.js) · [저장과 재조회](../../examples/helpdesk/localized_form_test.go)

## L1 프로젝트 번역 카탈로그

[PR #59](https://github.com/progresshans/godj/pull/59)의 제출 `fe1d2ba0e`와 체크아웃 `5ad1a542b`에서 [full 140개 작업](https://github.com/progresshans/godj/actions/runs/48739095004)이 1시간 34분 3초에 통과했다. 독립 앱은 Linux amd64와 Apple Silicon에서 각각 36개 HTTP 결과를, Linux Chromium에서 36개 화면을 대조했다. [Linux 앱 실행](https://github.com/progresshans/godj/actions/runs/48739095004/artifacts/16497823839) · [Apple Silicon 앱 실행](https://github.com/progresshans/godj/actions/runs/48739095004/artifacts/16498561292) · [플랫폼 집계](https://github.com/progresshans/godj/actions/runs/48739095004/artifacts/16503203277)

제품과 예제 커밋 `ed76bca1`의 동작을 Apple Silicon·Go 1.26.5에서 확인했다. 실제 `godj makemessages`로 독립 모듈 `example.com/librarydesk`의 Go·templ 메시지를 추출했다. 이전 생성 Go에 없는 `New shelf`를 폴란드어로 번역해 `compilemessages`로 게시했다. 기존 번역과 번역자 메모가 남고, 삭제한 항목은 PO에서 obsolete로 보존되며, fuzzy 번역은 MO에서 빠지는 것을 확인했다. 틀린 PO와 templ, 동시 쓰기와 `--check` 실패 뒤 이전 게시 파일이 보존됐다. [실행 경로](../../scripts/ci/project_messages.py)

`CGO_ENABLED=0 GOPROXY=off go build -mod=readonly -trimpath` 후 독립 모듈 소스를 삭제하고 도구 없는 PATH에서 바이너리를 실행했다. 실제 HTTP 36건과 Chromium 155.0.8059.12의 36개 화면에서 영어·스페인어·프랑스어 캐나다·폴란드어의 문맥별 동작/상태, 수량과 예약 도서의 복수형, 응답 언어와 새 번역을 확인했다. 폴란드어 `9,007,199,254,740,993`권은 `książki`였고 프랑스어 캐나다 0권은 부모 카탈로그의 `livre`였다. [도서관 앱](../../examples/localized/README.md) · [Django 6.1 화면 대조](../../examples/localized/testdata/django61-catalog.json)

고정 CPython 3.14.10·Django 6.1에 설치된 `django.mo` 98개의 서로 다른 25개 복수 규칙 및 산술·조건식 4개를 정수 23개에서 대조했다. 음수·int64 양 끝값을 포함한 667개 결과가 일치했다. 카탈로그·추출·계정 회귀는 로컬 일반·race·CGO=0에서 통과했다. 별도로 `godj startproject`로 만든 `example.com/accountcatalog`는 생성 파일 13개가 일치했고 오프라인·CGO=0 읽기 전용 빌드에 성공했다. [독립 관측기](../../conformance/runners/django/project_gettext_reference.py) · [규칙별 원본](../../internal/gettextcatalog/testdata/django61-plurals.json)

## L1 요청 언어와 계정 화면

[PR #58](https://github.com/progresshans/godj/pull/58)의 제출 `3a171d4e`와 체크아웃 `73134846`에서 [full CI 140개](https://github.com/progresshans/godj/actions/runs/48723577341)가 1시간 17분 31초에 통과했다. [플랫폼 집계](https://github.com/progresshans/godj/actions/runs/48723577341/artifacts/16495567326) · [실제 브라우저](https://github.com/progresshans/godj/actions/runs/48723577341/artifacts/16492401342)

제품·브라우저 커밋 `dc1821cb`의 Apple Silicon에서 Go 1.26.5 일반·race·CGO=0로 요청 언어와 계정 패키지를 확인했다. CPython 3.14.10·Django 6.1의 실제 LocaleMiddleware로 얻은 24개 요청의 언어·응답 헤더를 대조했다. 같은 한국어 MO를 Python gettext와 Go에서 열어 로그인·필수 오류·누락 메시지 결과를 확인했다. 한 HTTP 서버에 영어·뉴욕과 한국어·서울 요청을 동시에 진입시켜 같은 UTC 순간의 두 표시값을 확인했다. [Django 관측](../../i18n/testdata/django61-language.json) · [두 시간대의 HTTP 검사](../../i18n/languages_test.go) · [Go 카탈로그 대조](../../identity/account/locale_test.go)

Chromium 155.0.8059.12에서 실제 Article 앱의 계정 화면을 두 브라우저 세션으로 열었다. 한국어 화면의 “사용자 이름”, “비밀번호”, “로그인”과 영어 라벨을 읽었다. 빈 비밀번호를 실제 폼으로 제출해 언어별 오류 문구와 공통 코드 `required`, 원래 입력, `no-store`를 확인했다. CSRF 없는 POST는 양쪽에서 403이었다. 같은 브라우저가 직접 연 JSON 엔드포인트는 두 언어 모두 `403 not_authenticated`를 반환했다. 각 쿠키를 반대 언어로 바꾸자 화면 제목, HTML lang, Content-Language가 함께 바뀌었다. [브라우저 시나리오](../../examples/article/testdata/browser/account_locale_probe.js) · [원본 검증기](../../scripts/ci/article_browser.py)

GNU gettext 0.26로 소스 PO를 다시 컴파일해 포함된 MO와 바이트가 일치했다. 번역 변경을 검사 모드에서 발견하고 정상 갱신을 읽었으며, 문법 오류가 난 다음 갱신에서는 이전 MO가 보존됐다. [컴파일 회귀 검사](https://github.com/progresshans/godj/blob/3a171d4e8118eef0b3e57e34c737034d70adf9f6/scripts/test_compile_catalog.py)

[첫 full CI](https://github.com/progresshans/godj/actions/runs/48722334245)에서 Intel 일반·CGO=0 작업은 실행 증거를 만들기 전에 소스 변경을 감지했다. 같은 커밋의 모듈 파일을 복사해 CI 준비 명령을 실행하니 `go.sum`에 `golang.org/x/lint` 체크섬 두 줄이 추가됐다. 그 값을 기록한 뒤 Go 1.26.5로 준비 명령을 두 번 실행해 `go.mod`와 `go.sum`이 모두 유지되는 것을 확인했다. [Intel 작업 로그](https://github.com/progresshans/godj/actions/runs/48722334245/job/149771588056)

같은 실행의 [Linux CGO=0 검사](https://github.com/progresshans/godj/actions/runs/48722334245/job/149771588287)에서는 운영 명령과 시스템 상태의 증거가 새 언어 패키지와 내장 MO의 변경을 감지하지 못하는 문제를 발견했다. 두 검증기에서 같은 실패를 로컬로 재현했다. 패키지, 번역 원본 PO, 배포 MO, 컴파일 스크립트를 각각 소스 목록에 넣고 네 파일을 하나씩 바꿀 때 두 증거의 해시가 달라지는지 검사한다.

새 앱 `example.com/requestlocale`의 첫 생성은 번역 모듈 체크섬이 없어서 실패했다. 빈 프로젝트의 모든 실제 패키지에서 의존성을 준비한 `c603c3eb` 코드로 생성이 성공했고 `generate --check`에서 13개 일치를 확인했다. `migrate`와 터미널 `createsuperuser`로 SQLite를 준비한 뒤 `CGO_ENABLED=0 GOPROXY=off go build -mod=readonly -trimpath`로 서버를 빌드했다. 바이너리와 DB만 복사한 별도 디렉터리에서 실행 도구 없는 PATH로 기동했다. 영어·한국어 브라우저 헤더와 영어 헤더+한국어 쿠키 조합에서 각 로그인 HTML과 Content-Language가 모두 200으로 일치했다. [새 프로젝트 명령과 기동 기준](../DEVELOPER_EXPERIENCE.md#새-프로젝트)

## L1 지역 시각 폼과 UTC 저장

[PR #57의 원격 CI](https://github.com/progresshans/godj/actions/runs/48708387378)는 제출 `56f492f4`·체크아웃 `b79e632c`의 pr 프로필로 131개 작업을 1시간 10분 24초에 통과했다. Linux의 일반·race·CGO=0에서 필수 폼·Admin 36개와 각 모드의 실제 SQLite·PostgreSQL 티켓 저장·조회를 확인했다. [검증 원본과 DB별 링크](https://github.com/progresshans/godj/pull/57)

제품 커밋 `2db50fce`의 Apple Silicon·Go 1.26.5에서 모델 폼을 확인했다. [시간대 폼](../../forms/zoned_datetime_test.go)과 공통 시각·IANA 규칙·직렬화 검사가 통과했다. 고정 CPython 3.14.10·Django 6.1의 모델 폼에 IANA 2025c 데이터를 주어 얻은 9개 시간대의 32건을 Go 결과와 대조했다. 정상 18건, 건너뛰거나 겹친 지역 시각 13건, 일반 형식 오류 1건이다. 각 정상값은 UTC와 현지 시계·오프셋을 확인한 뒤 표시값으로 재입력했다. [관측 원본](../../forms/testdata/zoned-datetime-django61.json) · [독립 관측기](../../conformance/runners/django/zoned_datetime_form_reference.py)

같은 GoDj 기능을 SQLite와 전용 PostgreSQL 17.5에서 실행했다. 뉴욕의 `2024-07-15 09:12:34.123456`을 티켓 모델 폼으로 저장한 뒤 다른 연결과 로그인한 HTTP API에서 `2024-07-15T13:12:34.123456Z`를 읽었다. 서울 편집란에는 `22:12:34.123456+09:00`이 표시됐다. 거절된 폼으로 저장 준비를 할 수 없었고, JSON PATCH로 오프셋 없는 입력을 보내면 `due_at` 필드가 400 오류를 반환했다. [두 DB의 동일한 소비자 검사](../../examples/helpdesk/zoned_form_test.go)

Chromium 155.0.8059.12를 로컬 HTTPS 리스너의 실제 templ Admin 명령에 연결했다. 로그인 후 가을의 두 번째 `01:30`은 `-05:00`으로 표시됐다. 오프셋을 뺀 입력에서는 `ambiguous_timezone` 안내와 원문이 남았다. 여름 오전 9시로 고쳐 제출한 뒤 목록의 변경 확인 화면으로 돌아왔고 명령 콜백은 UTC 13시를 한 번 받았다. [Admin HTTP 회귀 검사](../../admin/zoned_form_test.go) · [입력 컴포넌트](../../admin/view_field.templ)

## Typed 화면과 표준 Go 통합

[#55의 full CI](https://github.com/progresshans/godj/actions/runs/48954507072)에서 제출 커밋 `b1d06746e`, 기준 커밋 `de112f27a`의 병합 트리 `7bb6c8b5cf99`를 검사했다. 140개 작업이 모두 통과했다. [병합 커밋](https://github.com/progresshans/godj/commit/eff13b49e07bae42a3ef3bbcce919d145ff50c1d)도 같은 트리다.

[#55의 기존 full](https://github.com/progresshans/godj/actions/runs/48636255449)은 `a39b71d94`와 `c720964f9`의 조합에서 140개 작업을 통과했다. [#69](https://github.com/progresshans/godj/pull/69)의 검사기로 이 실행의 산출물 144개를 다시 읽었다. 같은 내용의 로그를 한 번만 센 결과, 테스트가 실행된 Go 로그 1,504개가 이전·현재 판독기의 수명 검사에 모두 통과했다. 새 기준 `de112f27a`를 합친 트리 `4352f1f5c784`에서 관련 CI 도구 테스트 29개가 통과했다. 이 재판독과 부분 검사는 [새 조합의 전체 검증](https://github.com/progresshans/godj/pull/55/checks)을 대체하지 않는다.

[첫 통합 full](https://github.com/progresshans/godj/actions/runs/47303413103)에서 `dbd1f1b9`의 실패를 확인했다. 12월 10일 로컬 Darwin arm64에서 같은 TOML로 모든 전역 명령의 호환성 검사 이전 거부를 재현했다. 선언 패키지만 독립시키고 웹·명령 런타임 공유를 허용한 후 검사가 통과했다. 빈 프로젝트의 계정 화면 의존성 누락도 실제 CLI로 재현했다. 수정한 `startproject`가 생성한 example.com/checkaccount에서 `generate --check`가 13개 파일 일치를 보고했다. [#44](https://github.com/progresshans/godj/pull/44) · [#46](https://github.com/progresshans/godj/pull/46)

Article의 로그인 후 문서 제목·앱별 제목 컴포넌트, 원본이 손상된 저장 이미지의 오류·무기록을 각각 실제 검사로 확인했다. Intel 설치 검사는 생성 앱의 현재 welcome.templ을 수정한다. 이전 DTL 관측은 각 시점에 존재한 Git 파일에 연결했다. 표준 HTTP 서버의 [#45 집계 재실행](https://github.com/progresshans/godj/actions/runs/47290207388/attempts/2)은 통과했다.

12월 11일 macOS arm64에서 두 리뷰를 실제 사용 경로로 재현하고 수정했다.

- 표준 HTTP 핸들러가 요청 본문을 끝까지 읽은 뒤 원래 연결에서 보낸 트레일러를 읽었다. multipart 파일은 핸들러 안에서 사용할 수 있었고, 정상 반환과 요청 중단 뒤에는 정리됐다. 호출자가 미리 만든 multipart 폼의 수명도 별도로 확인했다. web·공식 서버 패키지와 HTTP 핸들러 race 검사가 통과했다. [HTTP 수정과 검사](https://github.com/progresshans/godj/commit/976042656dce05c98794078a2e7c9633f34ca9ec)
- 외부 Article 앱에서 새 템플릿 패키지를 import하면 기존 runserver는 시작 중 `project_source_changed`를 반환했다. 수정 후에는 시작 시 새 패키지를 찾고 실행 중 두 단계로 중첩된 컴포넌트까지 화면에 표시했다. 문구 수정 시 PID 유지, Go 표현식 수정 시 PID 교체, 잘못된 편집 후 기존 세션·관계·권한 보존을 검증한 Article 실행은 116.24초였다. [개발 서버 수정과 검사](https://github.com/progresshans/godj/commit/fa0ba481a09d664796d3550b31016269d2111269)

통합 소스 [95620689](https://github.com/progresshans/godj/commit/956206895f4e254a0656bd8eda2d5ceb67a568cd)에서 새 프로젝트 `example.com/componentcheck`를 생성하고 마이그레이션했다. 환영 화면에 두 단계로 중첩된 컴포넌트를 추가해 HTTP 200을 받았다. 문구를 편집한 후에도 PID 16913과 생성 Go 파일 4개의 해시가 유지됐다. SIGINT 후 앱과 자식이 정상 종료했다. 같은 소스로 배포용 컴포넌트를 생성해 앱을 빌드하고, 앱 소스·GoDj 저장소·Go 캐시를 읽을 수 없는 환경에서 바이너리와 SQLite만으로 편집한 컴포넌트를 담은 420바이트 응답을 받았다. 종료 코드는 0이었다. 생성 프로젝트 11곳의 drift 검사, 문서 251개와 CI 도구 검사 178개도 통과했다.

12월 10일 통합 소스 [0d4a06ec](https://github.com/progresshans/godj/commit/0d4a06ec7aa6282362a14c2fd3cff5185981ddb5)을 macOS arm64에서 실행했다.

- 새 외부 프로젝트 `example.com/verifiedsite`에서 `generate --check`로 13개 파일 일치와 `migrate`로 정의 8개를 확인했다. `runserver`로 연 환영 화면의 문구를 바꾼 뒤 PID 44035가 같은 주소에서 HTTP 200을 반환했다. Go 표현식을 바꾸자 PID 45107로 교체됐다. 다음 빌드가 실패해도 해당 프로세스가 직전 화면을 제공했다. 소스를 복구한 뒤 PID 47112에서 새 화면을 받았다. SIGINT 종료 코드는 0이었고 확인한 앱 프로세스는 모두 종료됐다. [생성 앱의 소스](../../internal/projectscaffold/templates/internal/site/welcome.templ) · [Intel에서 같은 편집을 검증하는 테스트](../../conformance/runserverproduct/compatibility_darwin_amd64_test.go)
- Linux arm64 컨테이너에서 CI와 같은 PostgreSQL 17.10, UTF-8, libc/C를 설정하고 macOS 앱에서 접속했다. Article Admin 사용자 흐름, 생성 모듈의 기본·변경 모델과 폼셋이 통과했다. 한 번 등록한 Note의 CRUD는 두 모델 구성에서 SQLite와 PostgreSQL로 각각 실행했다. PostgreSQL로 새 프로젝트의 마이그레이션, 인증된 쓰기, 재시작 후 재조회, 물리 연결 종료도 확인했다. [Article](../../examples/article/admin_site_postgres_integration_test.go) · [생성 모델](../../codegen/consumertest/model_resource_test.go) · [새 프로젝트의 재시작](../../conformance/runserverproduct/startproject_postgres_unix_test.go)
- `make generate-check`에서 실제 CLI로 11개 프로젝트의 생성물을 확인했다. CI 도구 검사 178개가 생략 없이 통과했다. `go list -mod=readonly -deps`로 검사한 GoDj CLI·Admin·계정과 새 프로젝트 서버의 종속 패키지에 Helpdesk는 0개였다. Helpdesk의 업무 화면과 모델은 예제 앱이 소유한다. [Helpdesk 프로젝트](../../examples/helpdesk/godj.toml)

통합 커밋 [b6bebcdb](https://github.com/progresshans/godj/commit/b6bebcdb89887c6bfbdd8df547e1a4cede76fe09)의 full CI는 140개 작업이 모두 통과했다. 검증 원본의 PR head, 체크아웃 `8fc0c99d`, 트리 `eb58baaa`, 생산자 8개와 실행 attempt 1을 대조했다. 실행 생성부터 완료까지 8시간 43분 46초였고 개별 작업의 시작부터 종료까지 합계는 Linux 36시간 27분 58초, macOS 5시간 45분 2초였다. [full CI](https://github.com/progresshans/godj/actions/runs/48499238245) · [검증 원본](https://github.com/progresshans/godj/actions/runs/48499238245/artifacts/16427282404)

같은 커밋에서 다음 사용자 경로도 실행했다.

- macOS arm64의 Chromium 155.0.8059.12에서 Admin의 인라인 폼·업로드·관계 선택·일괄 편집 네 흐름의 브라우저 결과와 서버 관측이 일치했다. Helpdesk 예제도 통과했다. 시험 모듈 두 버전을 로컬 파일 프록시에서 `go install`해 버전별 앱·명령, 호환되지 않는 CLI의 거부, 재시작 후 저장 데이터 한 건을 확인했다. [설치형 소비자](../../conformance/runserverproduct/fixed_module_unix_test.go)
- `go build -trimpath -mod=readonly -o site ./cmd/site`로 만든 앱과 마이그레이션한 SQLite만 별도 디렉터리에 두었다. 프레임워크·프로젝트 소스와 Go 빌드·모듈 캐시 읽기를 막은 상태에서 `./site serve --listen 127.0.0.1:0`이 HTTP 200, 337바이트와 편집한 제목을 반환했다. SIGTERM 종료 코드는 0이었다. `make templ-check`는 정상 생성물에서 통과했고 수정·누락·미추적 생성물을 각각 거부했다.
- CPython 3.14.10·uv 0.13.6에서 Django/DRF 관측 311건의 1,083,882바이트와 아래 SHA-256을 재현했다. `godjcheck`의 현재 제품 출력은 FRM-001~005 다섯 건이었다. 기준 main과 비교해 Django 관측기·oracle 디렉터리와 원래 12건의 매니페스트가 Git 객체 단위로 일치했다.

중간 PR의 [#51 검사](https://github.com/progresshans/godj/actions/runs/48498326217/job/149100965313)와 [#52 검사](https://github.com/progresshans/godj/actions/runs/48498325821/job/149126973315)에서 두 증거 패키지의 Go 포맷 실패를 재현하고 수정했다. #51의 [별도 Apple Silicon 작업](https://github.com/progresshans/godj/actions/runs/48498326217/job/149025152227)은 저장소 체크아웃 중 DNS 조회에 실패했다. 과거 근거의 GitHub 링크는 공개 파일 30개를 직접 조회해 로컬 Git blob과 대조했다. 로컬에만 있던 반복문 검사 파일은 원래 해시를 유지하고 후속 공개 소스에서 본문이 일치하는 두 함수에 연결했다.

아래는 macOS arm64, Go 1.26.5에서 수행한 이전 실행이다. 원격 환경별 결과와 실행 attempt는 해당 PR의 Checks가 소유한다.

| 실제 실행 | 관찰한 결과 |
|---|---|
| 새 프로젝트의 godj.toml을 한글·줄 끝 주석, 재정렬된 키와 마지막 개행 없이 작성한 뒤 `godj generate --check` | 13개 생성물 일치, SHA-256 `6de4d25185e6921b4c65735970a5013bc0f378162297df94c668d9e8a3d0e96d`. 버전·오타·패키지 역할 충돌은 진단하고 종료했다. [#44](https://github.com/progresshans/godj/pull/44) |
| 공식 HTTP 서버에 일반 화면과 표준 핸들러를 같이 장착 | 표준 미들웨어, 인가 거부 403, 경로값 7을 첫 flush에서 확인, 취소 후 자원 정리. 렌더 오류·초과는 각각 500이며 부분 본문은 게시되지 않았다. [테스트](../../project/server/http_composition_test.go) |
| 외부 Article에서 저장한 후 같은 주소에 요청, 별도 디렉터리에서 생성 앱 바이너리 실행 | 문구 수정 후 PID 유지, Go 표현식 변경 후 PID 교체, 구문·빌드 오류 동안 세션과 기존 응답 유지. runtime-only 디렉터리에서 바이너리와 마이그레이션한 SQLite로 HTTP 200, 348바이트 응답 뒤 SIGTERM 종료값 0. [#51](https://github.com/progresshans/godj/pull/51) |
| 별도 Go 모듈에서 inventory.Note 등록과 DB CRUD, Article 게시 액션, 입력 컴포넌트가 있는 생성 앱의 폼셋 | 공개 필드 allowlist, private 기본값, 변경·삭제와 재조회, 선택한 행만 게시, 쓰기 거부, 오류·escaping·multipart 확인. [Note](../../codegen/consumertest/testdata/modelresource/admin_test.go) · [위젯과 DB](../../codegen/consumertest/testdata/admincollection/runtime_test.go) |
| Chromium 155.0.8059.12, 저장소 고정 Playwright CLI 0.1.22 | Admin `2220e609`의 inline·uploads·choices·collections 네 흐름 모두 통과. Helpdesk `77334c10`의 브라우저 실행도 통과. SQLite 페이지와 요청별 값·한도·취소는 Helpdesk Go 테스트로 확인했다. [Admin](https://github.com/progresshans/godj/pull/53) · [Helpdesk](https://github.com/progresshans/godj/pull/52) |
| `CGO_ENABLED=0 go test -count=1 ./uploads`와 실제 Form·Admin 저장 | JPEG·정적 PNG 원본과 치수 확인, GIF·APNG·WebP·BMP/DIB·TIFF/BigTIFF 거부, 오류·한도 시 무기록. 일반 FileField의 입력 계약은 별도의 테스트로 검사한다. [#47](https://github.com/progresshans/godj/pull/47) |
| 고정한 CPython 3.14.10·uv 0.13.6의 `scripts/ci/python_semantics.py`, Go의 `godjcheck` | Python에서 311개 실제 관측, 1,083,882바이트, SHA-256 `b0189a057b16e3f0e2a6dcdf050382412ed383a63724dac1acb472d9b5731a21`. 혼합 폼 기준에서 Go 제품 원본은 실제 실행 5개, 과거 DTL은 7개다. [#54](https://github.com/progresshans/godj/pull/54) |

통합 코드 `13d0a7ec`의 10개 Go 패키지와 CGO=0 uploads, 생성 모듈의 Note CRUD가 통과했다. 이어서 `e9276373`에서 다시 생성한 example.com/compiledsite는 주석·재정렬·마지막 개행 없는 descriptor를 읽고 13개 생성물 일치, HTTP 200을 반환했다. 독립 실행 디렉터리에는 site와 app.sqlite3만 있었다. 같은 checkout에서 Chromium Admin 네 흐름, 실제 Article PID·세션·오류 복구 검사도 통과했다. 통합 PR의 최신 원격 실행과 환경별 결과는 [검토 PR](https://github.com/progresshans/godj/pull/55)의 Checks에 연결한다.

## 로컬 검증 보관소에서 옮긴 회귀 검사

[#69 PR 검증](https://github.com/progresshans/godj/actions/runs/48936011588)은 `fb5aec957`에서 131개 작업, [main 전체 검증](https://github.com/progresshans/godj/actions/runs/48946762903)은 `de112f27a`에서 140개 작업을 통과했다. [최종 판정](https://github.com/progresshans/godj/actions/runs/48946762903/job/150565253757)은 `profile=full`, `full_platform_verified=true`다. main의 달력 검사 960개가 일반·race·CGO 비활성 모드에서 각각 통과했고, Python은 Linux에서 건너뛴 네 개를 Darwin에서 실행해 합집합 427개를 확인했다.

기준은 `a39b71d9`다. 과거 실행 자체와 지금 다시 검사하는 동작을 구분한다. [과거 기록을 찾는 방법](#과거-검증-기록-찾아보기) · [새 검증을 남기는 기준](../TESTING.md#문서와-과거-증거)

- [검사 변경](https://github.com/progresshans/godj/commit/b7bf52e35289bde37f253120c0c79c96da11cc44)에서 Go 이벤트의 패키지·자식 수명과 재시도 전후의 작업·산출물 ID를 대조한다. [과거 수집 작업](https://github.com/progresshans/godj/actions/runs/38380836199)의 중복 시작과 통과 후 skip을 작은 입력으로 옮겼다. 로컬에 남은 Go 로그 중 시작 이벤트로 시작하는 2 MiB 이하의 표본을 중복 제거해 2,494개를 재판독했다. 기존 검사기가 허용한 1,928개 중 두 의도적 오류만 추가로 거부했다. 과거 CI를 다시 실행한 결과는 아니다.
- [달력 비교](../../codegen/consumertest/testdata/calendarextraction/decimal_replay_test.go)는 PostgreSQL의 소수점 자릿수가 있는 정수를 반올림 없이 판정한다. Go 1.26.5 darwin/arm64에서 `go test -trimpath -count=1 -run '^(TestGeneratedCalendarExtraction|TestGeneratedZonedCalendarReferenceBindingRejectsForeignEvidence)$' ./codegen/consumertest`를 실행했다. 생성 앱의 SQLite 경로와 단독 수치 검사를 포함해 24/24, skip 0이었다. 독립 비교용 파일을 포함한 별도 컴파일에서도 일반·시간대 숫자 입력을 대조했다. PostgreSQL 서버를 사용한 실행은 아니다.
- [버전 검사](https://github.com/progresshans/godj/commit/c17bc564c4e13fedb10b2a99b202fc50fc8f322f)는 `-trimpath`의 모듈 경로를 실제 소스 경로로 오인하지 않는다. Git 관리 경로가 파일인 연결 작업 트리에서는 Go 1.26.5가 실행 파일에 리비전을 기록하지 않았다. 같은 커밋의 일반 Git 체크아웃에서 CLI 인자·설치 실행 파일·고정 및 개발 의존성 검사 3개가 통과했다.
- 원본 자료와 별도 백업에 대한 읽기를 모두 막고 `make ci-tools-test` 182개, `python3 -B -m unittest discover -s conformance/runners/django/tests -p test_zoned_calendar_reference.py` 5개를 실행해 skip 없이 통과했다. [배포 시각 검사](../../conformance/runners/django/tests/test_zoned_calendar_reference.py)는 IANA 파일을 두 번 풀어도 원래 수정 시각을 보존하는지 확인한다. 로컬 결과는 전체 플랫폼·DB·race 검증을 대체하지 않는다.

## T1 firstof와 폼 오류의 main 통합

폼 오류의 템플릿 대체값 작업을 [PR #42](https://github.com/progresshans/godj/pull/42)에 통합했다.

커밋 `2f7a4f42`, 체크아웃 `b6f71b1b`, 트리 `d6ecbf15ebed`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 15분 41초, 러너 점유 시간 합은 39시간 2분 8초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46997759135)

관련 원본 32개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 41개와 DB 검사 6개가 모드마다 통과했다. SQLite와 PostgreSQL의 잘못된 UUID·긴 제목·폼 전체 오류에서 전용 문구와 기본 문구를 실제 HTML에서 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46997759135/artifacts/15668942061) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46997759135/artifacts/15669393203)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46997759135/artifacts/15668769744) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46997759135/artifacts/15668719459)

Chromium에서 서로 다른 두 편집 요청을 제출해 기본 오류와 필드 전용 문구, 입력 보존과 응답 200을 확인했다. 편집이 거절된 뒤 다시 읽은 티켓은 30개였다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46997759135/artifacts/15668916471)

별도 로컬 검증으로 Apple Silicon에서 제출 커밋 `2f7a4f42`의 CLI와 프레임워크를 버전 의존성으로 설치했다. 생성한 도서 목록 앱의 SQLite·PostgreSQL 17.10에 각각 책 네 권을 저장했다. 제목이 비었거나 null일 때 `firstof`가 대체 제목과 요청의 기본 문구를 차례로 선택하는지, 대입한 텍스트의 길이가 맞는지 확인했다. Chromium 155에서 빈 목록·입력 변경·재시작까지 여덟 문서의 HTML과 직접 요청한 JSON을 대조했다. 모듈 체크섬은 `h1:t7x5SSvCPNf9Ni8XjBYhfO71kQsVIDXg0t45aHRUsqI=`이다.

커밋 `0d31f224`, 체크아웃 `0d31f224`, 트리 `d6ecbf15ebed`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 14분 50초, 러너 점유 시간 합은 41시간 2분 1초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/47008478436)

관련 원본 33개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 41개와 DB 검사 6개가 모드마다 통과했다. SQLite와 PostgreSQL의 잘못된 UUID·긴 제목·폼 전체 오류에서 전용 문구와 기본 문구를 실제 HTML에서 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/47008478436/artifacts/15674995577) · [DB 원본](https://github.com/progresshans/godj/actions/runs/47008478436/artifacts/15674557095)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/47008478436/artifacts/15674296313) · [macOS Python](https://github.com/progresshans/godj/actions/runs/47008478436/artifacts/15674122445)

Chromium에서 서로 다른 두 편집 요청을 제출해 기본 오류와 필드 전용 문구, 입력 보존과 응답 200을 확인했다. 편집이 거절된 뒤 다시 읽은 티켓은 30개였다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/47008478436/artifacts/15672764600)

Apple Silicon에서 GitHub 원격 저장소의 병합 커밋 `0d31f224`을 Go 도구로 직접 조회했다. 해당 버전 `v0.0.0-20261203010425-0d31f2246fca`으로 CLI를 설치하고 새 도서 목록 앱을 생성했다. 모델·마이그레이션을 생성해 SQLite와 PostgreSQL 17.10에 책 네 권을 각각 저장한 뒤 서버를 재시작했다. Chromium 155에서 연 여덟 화면의 제목과 직접 호출한 JSON이 제출 커밋의 독립 앱 결과와 일치했다. Git 원격에서 받은 모듈 체크섬은 `h1:DHb/HgelS2Vx+8BIDI8cBxw5dS6eesJObx3M9loWB4Y=`이다.

## T1 순서가 있는 템플릿 소스와 Article Admin

Apple Silicon의 로컬 검증에서 후보 커밋 `94991db0`의 CLI와 모듈을 설치해 도서 목록 앱을 생성했다. 프로젝트 폴더에 둔 제목 파일 한 개를 앱에 내장한 기본 템플릿과 조합했다. 잘못된 파일은 첫 번째 소스의 `title.html` 2행 1열에서 컴파일이 실패했고, 실행 중인 서버는 직전 화면을 계속 제공했다. 수정한 제목과 파일을 제거한 뒤의 기본 제목을 각각 명시적 재시작으로 확인했다. SQLite와 PostgreSQL 17.10에서 네 권을 보존했고, Chromium 155로 연 열 문서의 제목·행·직접 호출한 JSON 및 고정 Django 6.1의 HTML을 대조했다. [공개 로더 검사](https://github.com/progresshans/godj/blob/fcf5bc3eead32eb3a6f77e01e2800a1dce98d9b1/templates/sources_test.go)

파일 교체 검사 `9d7989f4`는 실제 프로젝트 폴더의 제목 파일을 교체하고 삭제한다. 잘못된 교체본의 소스·파일·행·열, 이전 엔진의 정상 출력과 기본 파일로의 복귀를 검증한다. 배정 커밋 `d97cdeb0`에서 Apple Silicon의 기존 네이티브 명령을 실행했다. race 독립 실행에서 필수 22개, CGO 비활성 reload에서 필수 7개가 통과했다. 일반 PR·공용 Unix·full의 작업 행렬은 변경 전후 바이트 단위로 일치했다. [파일 교체 검사](https://github.com/progresshans/godj/blob/ec692f289375cbe2102df11bcd87408b4b25e037/templates/source_files_test.go) · [플랫폼별 실행 책임](../TESTING.md#원격-ci-실행-범위)

기준 `c19c7177`에서 프로젝트 소스만 여는 공개 엔진은 기본 화면을 찾지 못했고, 기본 소스만 연 엔진은 기본 제목을 출력했다. 구현 `d287d14e`에서 고정 Django 6.1의 파일 선택 12개 사례를 CPython 3.12.13·3.13.15·3.14.10으로 정순·역순 관찰했다. Python 버전 필드를 제외한 의미 결과의 SHA-256은 `cdd981cce8f251a1ac33bec4826d60d3a74fbfbd4cc86322c1889aa29b8f971e`였다. Django가 같은 이름의 부모를 다음 소스에서 찾는 사례도 원본에 남겼다. GoDj의 이 단계는 한 이름에서 선택한 파일로 참조를 고정하고 같은 이름의 자기 상속에 위치가 있는 순환 오류를 반환한다. [관측 입력과 결과](../../templates/testdata/sources-django61.json) · [참조 위치와 소스의 Go 검증](https://github.com/progresshans/godj/blob/dd805f54b6a3bcfe24da1dc21e5da9dc1dca8875/templates/sources_test.go)

macOS ARM64와 Go 1.26.5에서 템플릿 검사 416개가 통과했다. 소스 선택 필수 검사 32개는 일반·race·CGO=0에서 각각 모두 실행했다. 빈 파일, 읽기 실패, 가려진 파일의 미개방, 여러 소스의 예산, 포함된 파일의 오류 위치, 기존·새 엔진의 동시 렌더링을 확인했다. 두 제품 증거 수집기에서 프로젝트 HTML 경로의 포함 범위를 검사했고 템플릿·Admin·Article 조립에 `go vet`를 실행했다. [시스템 증거 범위](../../conformance/systemstate/attestation/source.go) · [운영 명령 증거 범위](../../conformance/projectoperatorproduct/attestation/source.go)

SQLite와 전용 PostgreSQL 17.5에 붙인 Admin HTTP 테스트에서 프로젝트 제목과 기본 로그인 폼·허용된 모델 링크·로그아웃 CSRF가 함께 표시됐다. 기본 Admin의 기존 제목과 Article 앱이 게시한 로그인·첫 화면도 확인했다. 실제 Chromium 155.0.8059.12에서 읽기·편집 계정 모두 `Article administration login`을 읽고 로그인해 API 문서의 권한별 동작을 통과했다. 서로 다른 API 버전의 쓰기를 마친 뒤 SQLite에서 Article 세 행을 다시 읽었다. Chromium과 재조회는 16.825초가 걸렸다. 이 소스의 Hosted 실행은 남아 있다. [두 DB의 공개 Admin 검사](../../examples/article/admin_site_integration_test.go) · [프로젝트 화면](../../examples/article/internal/siteapp/siteapp.go) · [브라우저 검사](../../examples/article/testdata/browser/explorer_probe.js)

## T1 등록 태그와 집계 페이지 이동의 main 통합

Go 확장 태그와 집계 페이지 이동 작업을 [PR #41](https://github.com/progresshans/godj/pull/41)에 통합했다.

커밋 `f460cbd5`, 체크아웃 `18094c9a`, 트리 `d16c5203f978`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 14분 28초, 러너 점유 시간 합은 38시간 15분 36초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46972609998)

관련 원본 32개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 67개와 DB 검사 2개가 모드마다 통과했다. SQLite와 PostgreSQL의 집계 화면에서 실제 행 수에 맞는 이전·다음 링크가 보이는지 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46972609998/artifacts/15657907101) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46972609998/artifacts/15660170243)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46972609998/artifacts/15656757516) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46972609998/artifacts/15655967270)

Chromium 집계 검사 35개에서 두 필터를 유지한 다음·이전 링크, 실제 문서 요청과 응답을 확인했다. Linux 두 아키텍처의 세 모드에서 시작 시 등록하는 함수와 요청 값의 호출 경계 22개도 검사했다. [Chromium 원본](https://github.com/progresshans/godj/actions/runs/46972609998/artifacts/15655447584) · [ARM64 race 원본](https://github.com/progresshans/godj/actions/runs/46972609998/artifacts/15661070562)

Apple Silicon의 독립 Go 앱에 제출 커밋 `f460cbd5`을 버전 의존성으로 설치했다. 앱에서 등록한 태그의 직접 출력과 대입을 실제 렌더링했고 관련 네이티브 검사 186개의 실행과 종료를 확인했다. 설치한 모듈의 해시는 `h1:ETn01LatgYUC5wHGBl0tnVWUQAnUubozwWF4+Klzm5s=`이다.

커밋 `884d1a5c`, 체크아웃 `884d1a5c`, 트리 `d16c5203f978`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 12분 1초, 러너 점유 시간 합은 40시간 28분 20초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46986102872)

관련 원본 33개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 67개와 DB 검사 2개가 모드마다 통과했다. SQLite와 PostgreSQL의 집계 화면에서 실제 행 수에 맞는 이전·다음 링크가 보이는지 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15663617070) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15664461906)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15662823232) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15663948899)

Chromium 집계 검사 35개에서 두 필터를 유지한 다음·이전 링크, 실제 문서 요청과 응답을 확인했다. Linux 두 아키텍처의 세 모드에서 시작 시 등록하는 함수와 요청 값의 호출 경계 22개도 검사했다. [Chromium 원본](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15664186315) · [ARM64 race 원본](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15664902638)

별도 로컬 검증으로 Apple Silicon에서 병합 커밋 `884d1a5c`의 CLI와 프레임워크를 버전 의존성으로 설치했다. 생성한 도서 목록 앱의 SQLite·PostgreSQL 17.10에 각각 책 네 권을 저장했다. 앱이 등록한 `book_title` 태그의 직접 출력과 대입을 확인했다. 문자열 `<b>도감</b>`은 화면에 꺾쇠까지 표시됐고 대입한 값의 길이는 9였다. Chromium 155에서 빈 목록·입력 변경·재시작까지 여덟 문서의 HTML과 직접 요청한 JSON을 대조했다. 모듈 체크섬은 `h1:+4Ltp37rFqSZ9KoBT8YrcNYwvS4PX0vRyDondj8r5XU=`이다.

Linux ARM64 race에서 Notes·Article 프로세스 검사 12개가 실행됐다. 부모 CLI 종료는 15.66초, 이어지는 명시적 재시작은 26.76초였다. [실행 작업](https://github.com/progresshans/godj/actions/runs/46986102872/job/143840208463) · [프로세스 원본](https://github.com/progresshans/godj/actions/runs/46986102872/artifacts/15664157617)

## T1 firstof의 선택과 Helpdesk 폼 오류

독립 도서 목록 앱은 제품 후보 `a746954a`의 CLI와 프레임워크를 같은 버전 모듈(`h1:DZIo6cjhEoGUCpcmYJu5udZsSXeRp9bwImFi5OH9hdg=`)로 설치했다. `startproject`와 `startapp`으로 빈 프로젝트와 앱을 만들고 Book 모델에서 코드와 마이그레이션을 생성했다. SQLite와 PostgreSQL 17.10에 각각 책 네 권을 저장했다. `{% firstof book.title book.alternate placeholder as caption %}`으로 제목·대체 제목·요청의 기본값을 차례로 선택했다. 빈 목록, 기본값 변경, 재시작을 포함한 HTML 응답이 고정 Django 6.1과 일치했다. Chromium 155.0.8059.12는 두 DB에서 총 여덟 페이지를 열고 표준 `fetch`로 같은 앱의 JSON API를 읽었다. 대체 제목 `<b>도감</b>`은 꺾쇠까지 화면에 표시됐고, 응답의 null과 빈 문자열은 각 DB 행과 일치했다. Apple Silicon에서 같은 커밋의 필수 41개는 일반·race·CGO 비활성에서 각각 통과했다. 이 실행은 로컬에서 수행했다. [공개 렌더러 검사](https://github.com/progresshans/godj/blob/b1ba0c06f5cdb6e2042578ccd75e6cd89690a027/templates/firstof_test.go) · [앱과 프로젝트를 생성하는 CLI](../../internal/projectscaffold/render.go)

`2da99c8a`에서 실제 오류 부분 템플릿의 선택식을 공개 엔진에 전달하면 `unknown_tag`가 발생했다. 구현 `d4294377`에서 고정 Django 6.1과 CPython 3.12.13·3.13.15·3.14.10으로 26개 사례를 관찰했다. 순서를 뒤집어도 출력과 오류가 같았고 Python 버전 필드를 제외한 의미 결과의 SHA-256은 `d65d8f52f4cbe11ac364a78cd987ec25e6b57b6b424b22089d3de915491b2a76`이었다. GoDj는 인용한 HTML을 일반 텍스트로 이스케이프하고, 목록의 암시적 문자열화와 점이 있는 대입 이름을 거절한다. Django가 세 경우에 실제로 출력한 값도 기준 파일에 보존했다. [Python 관측기](../../conformance/runners/django/template_firstof_reference.py) · [원본 결과](../../templates/testdata/firstof-django61.json)

Go 1.26.5, macOS ARM64 일반 모드에서 템플릿 검사 384개가 통과했다. 필수 41개는 일반·race·CGO=0에서 각각 실행됐다. 선택 이후 필터를 호출하지 않는지, 도달한 필터 인수를 찾을 수 없을 때의 오류, 대입·이스케이프·범위·취소와 출력 한도를 확인했다. 템플릿과 Helpdesk에서 `go vet`도 통과했다. [Go 공개 렌더러 검증](https://github.com/progresshans/godj/blob/88dfd913e27b27448a8ad4479302b5086dd758eb/templates/firstof_test.go) · [모드별 필수 검사](../../scripts/ci/portable-core-required.txt)

인증된 Helpdesk HTTP를 SQLite와 전용 PostgreSQL 17.5에 연결했다. 두 DB 각각에서 잘못된 UUID·긴 제목·폼 전체 오류가 올바른 위치와 문구로 표시됐다. Chromium 155.0.8059.12에서 첫 행의 잘못된 UUID에는 `Check this value.`, 빈 제목에는 `Enter a value.`가 나타났다. 두 응답 모두 200이었고 제출값과 22개 그룹의 순서를 확인했다. 프로세스 종료 뒤 SQLite 티켓 30개를 다시 읽어 원래 행·감사 기록과 대조했다. 이 소스의 Hosted PR·main 실행이 남아 있다. [두 DB의 실제 폼](../../examples/helpdesk/ticket_editor_test.go) · [Chromium 제출](../../examples/helpdesk/testdata/browser/ticket_editor_errors_probe.js)

## T1 Go 필터 등록과 앱별 사용의 main 통합

Go 필터 등록과 앱별 엔진 사용 검증 작업을 [PR #40](https://github.com/progresshans/godj/pull/40)에 통합했다.

커밋 `e0338c35`, 체크아웃 `f1903f72`, 트리 `99d466fada31`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 16분 6초, 러너 점유 시간 합은 38시간 46분 13초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46937732579)

관련 원본 32개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 73개와 앱 검증 12개가 모드마다 통과했다. SQLite와 PostgreSQL에서 Helpdesk 집계 첫 페이지 20개 행의 원본 우선순위·미결 비율과 HTML 표시를 대조했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15638542185) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15641288032)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15637988204) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15637862769)

Linux AMD64·ARM64의 세 모드에서 등록 콜백과 요청 값의 경계를 검사하는 이름 18개가 각각 실제 실행됐다. [AMD64 원본](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15640518478) · [ARM64 race 원본](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15642701632)

예제에서는 동시 첫 사용·프로필별 제한·실패 후 재시도에 대한 4개 결과와 SQLite·PostgreSQL의 8개 HTTP 동작을 각 모드에서 확인했다. 편집 화면과 다시 연 DB의 티켓도 대조했다. [원본](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15639147155)

Chromium에서 집계 검사 34개를 통과했다. 등록 필터가 그린 우선순위·미결 비율을 실제 API와 대조했다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46937732579/artifacts/15639147155)

macOS arm64의 독립 Go 앱에 제출 커밋 `e0338c35`을 버전 의존성으로 설치했다. 등록한 필터의 렌더링은 `A&amp;B 66.66%`였고 같은 소스의 로컬 검사 115개가 통과했다. 실행 바이너리가 기록한 모듈 체크섬은 `h1:lgqENZGXRtNl1V/FS93IIJoE/ZUtpiCl1U3wOdYmVro=`이다. [Go 필터 사용 경로](https://github.com/progresshans/godj/blob/e0338c35b984de08929a0c9170980f1859c4666a/docs/DEVELOPER_EXPERIENCE.md#go-필터를-템플릿에서-사용)

커밋 `c91537b7`, 체크아웃 `c91537b7`, 트리 `99d466fada31`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 36분 36초, 러너 점유 시간 합은 41시간 29분 22초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46953290062)

관련 원본 33개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 73개와 앱 검증 12개가 모드마다 통과했다. SQLite와 PostgreSQL에서 Helpdesk 집계 첫 페이지 20개 행의 원본 우선순위·미결 비율과 HTML 표시를 대조했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15644309895) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15648125988)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15646503951) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15652040370)

Linux AMD64·ARM64의 세 모드에서 등록 콜백과 요청 값의 경계를 검사하는 이름 18개가 각각 실제 실행됐다. [AMD64 원본](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15646814676) · [ARM64 race 원본](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15650281412)

예제에서는 동시 첫 사용·프로필별 제한·실패 후 재시도에 대한 4개 결과와 SQLite·PostgreSQL의 8개 HTTP 동작을 각 모드에서 확인했다. 편집 화면과 다시 연 DB의 티켓도 대조했다. [원본](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15646061525)

Chromium에서 집계 검사 34개를 통과했다. 등록 필터가 그린 우선순위·미결 비율을 실제 API와 대조했다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15646061525)

첫 실행에서 Linux ARM64 race의 두 세대 동시 종료 검사가 부모 CLI 종료를 45초 기다린 뒤 실패했다. 두 번째 실행은 같은 병합 커밋에서 해당 단계를 15.91초에 통과했다. 뒤따르는 명시적 재시작과 기존 DB 행, 두 앱의 필수 검사 12개와 관측 원본을 확인했다. 첫 실패의 내부 대기 위치는 미확인이다. [최초 실패](https://github.com/progresshans/godj/actions/runs/46953290062/job/143720609466) · [재실행 원본](https://github.com/progresshans/godj/actions/runs/46953290062/artifacts/15652424361)

워크플로 2회차에서 최종 결과를 확인했다. 러너 시간에는 이전 실행도 포함했다.

## T1 등록 태그와 Helpdesk 페이지 이동

기준 `7fe397a9`의 공개 엔진은 Helpdesk 페이지 링크용 태그에서 `unknown_tag`를 반환했다. 제품 `6850e464`에서 별도 Go 모듈이 공개 API로 위치·키워드 인수를 선언하고 두 링크를 렌더링했다. 출력은 `A&amp;B /tickets/?p=2&amp;min_open=3 / /tickets/?p=2`였다. 같은 엔진의 템플릿을 동시에 렌더링해도 요청 값과 대입 결과가 분리됐다. [공개 선언](https://github.com/progresshans/godj/blob/3f067a92470a830f5341ffbb8f856b55055d92ae/templates/tag.go) · [렌더링과 실패 사례](https://github.com/progresshans/godj/blob/3f067a92470a830f5341ffbb8f856b55055d92ae/templates/tag_test.go)

Apple Silicon에서 잠금 파일의 Django 6.1로 CPython 3.12.13·3.13.15·3.14.10의 관찰 테스트 7개를 정순·역순으로 실행했다. 태그 사례 45개의 Python 버전 외 의미 결과는 세 환경 모두 SHA-256 `1342c8b00b15c05ba70b7a15050f441375534cb135c2f2c02ee05319a4d36f59`였다. Go 1.26.5 일반 모드에서 템플릿 검사 343개가 통과했다. 태그 필수 검사 67개와 별도 conformance 패키지의 호출 경계 필수 검사 22개는 normal·race·CGO=0에서 각각 통과했다. `go vet`는 템플릿·Helpdesk·해당 conformance 패키지에서 통과했다. [차이를 포함한 Django 기준](../../templates/testdata/simple-tags-django61.json) · [요청 값의 호출 경계](https://github.com/progresshans/godj/blob/6fea4a3780fe5f7ace66698db4357d8c0dc13f09/conformance/runners/godj/template_registry_contract_test.go)

인증된 Helpdesk HTTP 경로를 SQLite와 전용 PostgreSQL 17.5에서 실행했다. 두 페이지에 표시된 이전·다음 링크를 DB의 행 수와 맞췄고 기존 쿼리 수 검사도 통과했다. Chromium 155.0.8059.12에서 최소 미결 건수 1과 비율 6667을 함께 적용하고, 그린 다음·이전 링크의 주소와 실제 문서 요청의 200 응답을 대조했다. 집계 검사 35개와 서버 종료 후 SQLite 재조회가 통과했다. [실제 화면](https://github.com/progresshans/godj/blob/6fea4a3780fe5f7ace66698db4357d8c0dc13f09/examples/helpdesk/editor_templates/summary.html) · [두 DB 검사](../../examples/helpdesk/ticket_summary_test.go) · [브라우저 검사](../../examples/helpdesk/testdata/browser/summary_probe.js)

대입을 사용하지 않는 기존 1,000행 렌더링을 같은 CPU에서 여섯 번씩 교대로 측정했다. 기준 중앙값은 159.650µs, 후보는 159.398µs였고 양쪽 모두 호출당 15,104바이트와 할당 18회였다. 이 커밋에 대한 Linux·Hosted macOS·PostgreSQL 17.10의 검증은 남아 있다. [반복문 벤치마크](https://github.com/progresshans/godj/blob/6fea4a3780fe5f7ace66698db4357d8c0dc13f09/templates/benchmark_test.go) · [원격 태그 필수 관측](../../scripts/ci/portable-core-required.txt)

기존 등록 필터를 1,000행에 적용하는 경로도 같은 Mac의 한 CPU에서 아홉 번씩 순서를 바꿔 측정했다. 각 콜백은 입력 문자열을 그대로 반환했다. 명시적 인수가 없는 렌더링의 중앙값은 기준 158.368µs, 태그 도입 후 161.937µs였고 리터럴 인수 한 개를 넘길 때는 227.625µs와 231.119µs였다. 할당은 두 소스 모두 각각 15회와 1,015회였다. 인수 조회 뒤로 취소 확인을 옮긴 실험은 160.242µs와 230.033µs였다. 인수 조회 전에 이미 취소된 요청을 중단하고 콜백을 호출하기 직전에 다시 확인하는 동작을 유지했다. [측정한 필터 호출 경로](https://github.com/progresshans/godj/blob/b2240de3cae9260bbd08e892327f2e37b8e946ab/templates/library.go)

## T1 Admin 변경 이력의 필드 목록 main 통합

Admin 변경 이력의 필드 목록 작업을 [PR #39](https://github.com/progresshans/godj/pull/39)에 통합했다.

커밋 `9f60313e`, 체크아웃 `dc23fdcc`, 트리 `d1f99ee26f64`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 17분 30초, 러너 점유 시간 합은 37시간 26분 31초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46917000725)

관련 원본 32개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 62개와 DB 검사 2개가 모드마다 통과했다. 공개 렌더러에서 소문자 확장·문맥에 따른 시그마·HTML 출력과 바이트 한도, 공유 유니코드 기준을 대조했다. 두 데이터베이스의 Article Admin에서 생성·수정·삭제 후 변경 이력의 필드 이름과 순서를 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15625229620) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15629617855)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15625887564) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15625079075)

Linux AMD64·ARM64의 일반·race·CGO 비활성 작업 6개에서 ADM-009가 실제 Admin 화면의 필드 목록과 감사 기록을 대조했다. 세 모드의 CLI 원본에서도 Article Admin 비교가 통과했다. [처음 실패한 비교](https://github.com/progresshans/godj/actions/runs/46905753331/job/143574238772) · [AMD64 일반 모드](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15627377722) · [ARM64 race](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15634220413) · [CLI 원본](https://github.com/progresshans/godj/actions/runs/46917000725/artifacts/15626197518)

커밋 `f57503ab`, 체크아웃 `f57503ab`, 트리 `d1f99ee26f64`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 13분 39초, 러너 점유 시간 합은 40시간 40분 2초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46930193513)

관련 원본 33개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 62개와 DB 검사 2개가 모드마다 통과했다. 공개 렌더러에서 소문자 확장·문맥에 따른 시그마·HTML 출력과 바이트 한도, 공유 유니코드 기준을 대조했다. 두 데이터베이스의 Article Admin에서 생성·수정·삭제 후 변경 이력의 필드 이름과 순서를 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15635535077) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15637105419)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15634354372) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15633379352)

Linux AMD64·ARM64의 일반·race·CGO 비활성 작업 6개에서 ADM-009가 실제 Admin 화면의 필드 목록과 감사 기록을 대조했다. 세 모드의 CLI 원본에서도 Article Admin 비교가 통과했다. [처음 실패한 비교](https://github.com/progresshans/godj/actions/runs/46905753331/job/143574238772) · [AMD64 일반 모드](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15634751311) · [ARM64 race](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15635587127) · [CLI 원본](https://github.com/progresshans/godj/actions/runs/46930193513/artifacts/15632908210)

## T1 Helpdesk 화면의 템플릿 수명

Apple Silicon·Go 1.26.5에서 SQLite 기반 Helpdesk 서버를 실행했다. 기준 `e7f70e78`과 제품 `2d3f80ae`에 같은 측정 코드를 Go overlay로 적용했다. 각 실행은 새 DB에서 비로그인 집계의 302와 로그인 후 200을 확인하고 서버를 종료했다. 한 CPU에서 양쪽을 여섯 번씩 교대로 시작했다. 매번 내장 파일 9개를 컴파일한 횟수는 8회에서 2회로 줄었다. 일반 화면 일곱 개가 하나를 사용하고 편집기는 별도 제한으로 한 번 컴파일했다. [실제 화면 구성 경로](../../examples/helpdesk/testdata/browser/main.go) · [앱에서 엔진을 소유하는 코드](https://github.com/progresshans/godj/blob/f812f8ce92b08716297d575a8fff05fd945e5884/examples/helpdesk/template_filters.go)

첫 편집기부터 마지막 서비스 미리보기까지 경로를 구성하는 구간의 중앙값은 6.188ms에서 4.042ms로 줄었다. 같은 구간의 누적 할당량은 4,172,376바이트에서 2,388,408바이트로, 할당 횟수는 27,476회에서 17,342회로 줄었다. 데이터베이스 초기화와 요청 처리 시간은 이 구간 밖이다.

측정 코드를 제외한 제품 커밋에서 두 프로필의 동시 첫 구성, 요청마다 다른 CSRF 값, 일반·편집기의 출력 및 반복 한도, 실패한 소스의 복구와 이미 컴파일한 앱의 결과를 검증했다. 일반·race·CGO 비활성 모드에서 필수 항목 4개가 각각 통과했고 `go vet ./examples/helpdesk`도 통과했다. SQLite와 전용 PostgreSQL 17.5에서 기존 편집·집계·권한 흐름 4개가 DB마다 통과했다. 같은 원격 실행 계획의 세 모드에서 신규 검사의 소유자는 기존 `core` 작업이며 선행 검사의 배정은 모두 일치했다. [동시 구성과 한도](https://github.com/progresshans/godj/blob/4a178af73e3c383496a462e45b174cb83b30ce25/examples/helpdesk/template_lifetime_test.go) · [실행 소유 목록](../../scripts/ci/postgres-core-required.txt)

후속 커밋 `e691d9df`에서 SQLite 집계의 기존 권한·질의 검사를 필수 목록에 명시했다. 같은 HTTP 실행 원본에서 이 항목의 시작과 성공을 확인했다. 그 항목을 제외한 입력은 저장소의 검사기가 거절했다. 세 모드에서 같은 상위 테스트를 실행하며 기존 항목의 소유자는 그대로였다. [실행 판독기](../../scripts/ci/go_test_events.py)

Chromium 155.0.8059.12에서 집계 검사 34개와 편집 폼의 기존 행 20개를 통과했다. 서버를 닫은 뒤 새 SQLite 연결에서 티켓 30개를 확인했다. 브라우저 원본 53개 파일의 해시를 대조했다. 해당 제품 커밋의 Hosted 검증은 남아 있다. [실제 브라우저 검증기](../../scripts/ci/helpdesk_browser.py)

## T1 등록 필터의 호출 경계

필터 제품 커밋의 첫 로컬 검증에서 별도 conformance 패키지의 호출 경계 검사가 빠졌다. 기록 커밋 `e7f70e78`에서 기존 검사를 실행하자 컴파일러가 보유한 등록 필터를 요청 값의 호출 가능 함수로 판정해 실패했다. `b8347705`는 엔진 생성 때 받는 필터와 컴파일된 필터의 두 함수 필드에 선언된 서명을 확인한다. 요청 값·컨텍스트·공개 메서드는 전체 타입 그래프를 검사한다. 등록 필드 옆에 임의 함수를 추가하거나 함수가 든 설정을 요청 값으로 전달하는 경우도 거절한다. [검사 구현과 회귀 사례](https://github.com/progresshans/godj/blob/ec59c824df720d6e3839c99290087d9e24abcc17/conformance/runners/godj/template_registry_contract_test.go)

Apple Silicon Go 1.26.5에서 `b8347705`의 관련 상위·하위 테스트 42개가 normal·race·CGO=0에서 각각 통과했다. 이 중 원격에서 요구할 이름 18개의 실행과 통과를 세 모드에서 확인했다. CI 분할과 원본 집계 테스트 31개도 통과했다. Linux 두 아키텍처의 세 모드는 기존 project-check 작업이 이 패키지를 실행한다. 아래의 앱·브라우저 결과는 제품 코드가 같은 `c69c24b5`에서 측정했다. 이 수정의 원격 검증은 대기 중이다. [원격 필수 관측](../../scripts/ci/relation-required.txt) · [실행 담당](../../scripts/ci/packages.py)

## T1 등록 필터와 Helpdesk 집계 표시

기준 `b6164628`의 공개 템플릿 엔진은 Helpdesk 라이브러리를 불러오는 첫 태그에서 `unknown_tag`를 반환했다. 제품 `c69c24b5`에서는 엔진을 만들 때 등록한 라이브러리의 필터가 사용 위치에서 결정된다. CPython 3.12.13·3.13.15·3.14.10에 잠금 파일의 Django 6.1을 설치해 템플릿 관찰기 6개를 정순과 역순으로 실행했다. 필터 로딩 사례 37개의 의미 결과는 세 환경에서 SHA-256 `fa2bc8a27ee865207d2fa73f91609113028853f07e4af936ea7ec0e4434d020f`로 일치했다. GoDj는 인용한 HTML 인수를 일반 텍스트로 전달한다. [Django 실제 입력·출력](../../templates/testdata/libraries-django61.json) · [공개 Go API 비교](https://github.com/progresshans/godj/blob/47d0f8017fd1f7140585d6c19902345f4731bbfe/templates/library_test.go)

Go 1.26.5와 Apple Silicon에서 일반 모드의 템플릿 테스트·하위 테스트 276개가 통과했다. 새 필수 항목 73개는 race와 CGO 비활성 모드에서도 각각 통과했다. 로드 순서와 파일 범위, 인수 개수, 등록 선언 변경 후 기존 엔진, 동시 렌더링, 콜백이 보관한 자식·부모 반복문 값, 결과의 깊이·크기·순회 한도를 검사했다. 오류와 취소가 함께 발생해도 양쪽 원인을 확인할 수 있었다. 렌더러는 부분 HTML을 폐기하고 진단 문자열에서 콜백의 오류 본문을 숨겼다. 별도 Go 모듈이 이 커밋의 소스를 로컬 의존성으로 연결해 자체 필터를 등록한 결과는 `A&amp;B 66.66%`였다. 같은 커밋에서 `go vet ./templates`도 통과했다. [원격 core 필수 실행](../../scripts/ci/portable-core-required.txt)

SQLite와 전용 PostgreSQL 17.5에서 인증된 Helpdesk의 실제 HTML과 JSON API를 조회해 첫 페이지 20개 그룹의 우선순위·상향 레이블·미결 비율을 행별로 대조했다. 같은 HTTP 응답에서 추가로 확인하므로 기존 snapshot·쿼리 수는 그대로였다. Chromium 155.0.8059.12에서 집계 검사 34개와 서버 종료 후 SQLite 재조회를 통과했다. JSON 정수 `6666`, 화면의 기계 판독값 `6666`과 표시값 `66.66%`가 일치했다. 브라우저 원본에서 파일 53개의 해시를 확인했다. [두 DB의 공통 HTTP 흐름](../../examples/helpdesk/ticket_summary_test.go) · [브라우저 대조](../../examples/helpdesk/testdata/browser/summary_probe.js)

기존 1,000행 반복문을 한 CPU에서 기준과 후보 각각 6회 교대로 측정했다. 중앙값은 기준 159.307µs, 후보 161.610µs였고, 둘 다 호출당 15,104바이트와 18회 할당이었다. 이 제품 커밋의 Hosted 실행은 남아 있다. [반복문 벤치마크](https://github.com/progresshans/godj/blob/f812f8ce92b08716297d575a8fff05fd945e5884/templates/benchmark_test.go)

## T1 Admin 변경 이력과 감사 기록의 대조

PR #39의 첫 제출 `77442177`에서 Linux 검사 10개가 같은 ADM-009 오류를 보고했다. Article Admin은 변경 필드를 `[published, summary]`로 표시했고 감사 기록에는 `published`와 `summary`가 순서대로 저장됐다. 관측기가 공백에서만 분리해 첫 필드 이름에 쉼표를 포함했다. Apple Silicon에서도 실제 Admin 요청과 `godjcheck` 비교에서 같은 차이를 재현했다. [프로젝트 검사 로그](https://github.com/progresshans/godj/actions/runs/46905753331/job/143547457007) · [CLI 계약 검사 로그](https://github.com/progresshans/godj/actions/runs/46905753331/job/143547457327)

관측기 수정 `cda22456`에서 Go 1.26.5로 Article Admin과 CLI 비교 검사 20개가 통과했다. 관측기는 화면의 빈 목록·단일 필드·여러 필드를 읽고 저장된 감사 이벤트와 대조한다. 잘못된 구분자, 필드 순서 변경, 중간의 빈 항목은 원래 필드 목록과 다른 결과로 남는다. [관측기와 회귀 검사](../../conformance/runners/godj/gdj0043_article_admin_scenarios_test.go)

## T1 결측값과 집계 화면의 main 통합

결측값과 Helpdesk 집계의 대체 문구 작업을 [PR #38](https://github.com/progresshans/godj/pull/38)에 통합했다.

커밋 `bd5f1fe2`, 체크아웃 `477c846f`, 트리 `c46d246780ee`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 18분 28초, 러너 점유 시간 합은 38시간 0분 14초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46822600048)

관련 원본 26개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 40개와 DB 검사 6개가 모드마다 통과했다. 두 데이터베이스의 집계에서 빈 값과 숫자 0을 구분했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46822600048/artifacts/15577281472) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46822600048/artifacts/15579350436)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46822600048/artifacts/15576207986) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46822600048/artifacts/15577053781)

Chromium의 집계 화면·API 검사 33개가 통과했다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46822600048/artifacts/15577081464)

커밋 `2cdd1f46`, 체크아웃 `2cdd1f46`, 트리 `c46d246780ee`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 14분 27초, 러너 점유 시간 합은 40시간 43분 31초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46833297314)

관련 원본 27개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 40개와 DB 검사 6개가 모드마다 통과했다. 두 데이터베이스의 집계에서 빈 값과 숫자 0을 구분했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46833297314/artifacts/15581467004) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46833297314/artifacts/15583760284)

Linux와 Apple Silicon에서 고정 Django 관측 1개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46833297314/artifacts/15581609956) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46833297314/artifacts/15582397601)

Chromium의 집계 화면·API 검사 33개가 통과했다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46833297314/artifacts/15582255098)

## T1 유니코드 소문자와 템플릿 출력

Apple Silicon에서 외부 Go 모듈이 공개 엔진으로 문자열과 목록 결합 결과를 각각 렌더링했다. Django 6.1과 Python 3.14.10의 출력 22개 중 준비 소스 `b6164628`에서 12개가 달랐고, 제품 커밋 `eb677b82`에서 22개가 일치했다. `İ`의 확장, 단어 끝·중간의 시그마와 그 주변의 결합 기호 80개, HTML 엔티티, 빈 문자열을 비교했다. 신뢰된 HTML을 소문자로 바꿀 때 적용하는 GoDj의 이스케이프 규칙과 확장 후 출력 바이트 한도도 공개 엔진으로 확인했다. [기준 관측기](../../conformance/runners/django/template_join_reference.py) · [렌더러 회귀](https://github.com/progresshans/godj/blob/dffca577c5070efbed5a60049416ef857f5b2635/templates/join_test.go)

같은 제품 커밋에서 Django의 결합·소문자 결과 39개를 Python 3.12.13·3.13.15·3.14.10으로 대조했다. Apple Silicon 일반 모드에서 템플릿 검사 213개와 공유 유니코드 검사 3개가 통과했다. race와 CGO 비활성 모드에서는 각각 템플릿 검사 59개 및 유니코드 검사 2개가 통과했다. 공유 검사는 모든 유니코드 스칼라와 네 문맥의 변환 결과를 고정한 Python 관측 해시와 대조한다. [공유 유니코드 검사](../../internal/unicode16/text_test.go) · [필수 실행 목록](../../scripts/ci/portable-core-required.txt)

Apple Silicon의 독립 렌더러로 ASCII 소문자 4 KiB에 `lower|length`를 적용했다. 기존 필터, 유니코드 함수를 바로 연결한 실험, 채택한 구현에서 호출당 할당량은 차례로 16, 20,496, 16바이트였다. 같은 로컬 측정의 소요 시간은 4.05, 41.76, 5.00마이크로초였다. [변환 구현](../../internal/unicode16/text.go)

## T1 Admin 변경 이력의 필드 목록

Apple Silicon에서 기준 `67614ab7`의 Article Admin에 로그인해 Article을 생성·수정·삭제했다. SQLite에서 삭제된 객체의 이력은 변경한 필드를 `[title published summary ]`로 표시했다. 공개 템플릿 엔진은 `join`을 알 수 없는 필터로 거절했다. 제품 커밋 `b1e92b4b`에서 같은 HTTP 흐름을 SQLite와 전용 PostgreSQL 17.5에 실행했다. 두 이력 화면 모두 저장된 세 이름을 `[title, published, summary]`로, 추가·삭제 기록은 `[]`로 반환했다. [두 DB의 공통 HTTP 흐름](../../examples/article/admin_site_integration_test.go) · [Admin 템플릿](https://github.com/progresshans/godj/blob/21fbf0efdbc79e51746a610ff14ef4e6eef5374a/admin/site_templates/history.html)

CPython 3.12.13·3.13.15·3.14.10에서 잠금 파일의 Django 6.1을 설치해 관찰기 다섯 개를 정순·역순으로 실행했다. `join` 사례 32개의 관측은 Python 버전 필드를 제외하고 세 환경에서 같은 SHA-256 `9ef4ff5c00c69f26f15adbce3e0c435cd15c32ffabf5ab2e443a7c59b05e90ee`을 냈다. GoDj의 객체 키 순서, 따옴표 엔티티, 리터럴의 신뢰, null 출력, 컨테이너의 암시적 변환과 신뢰한 HTML의 소문자 변환은 별도 기대값 여덟 개로 대조한다. [실제 Django 입력·출력](../../templates/testdata/join-django61.json) · [공개 렌더러 대조](https://github.com/progresshans/godj/blob/dffca577c5070efbed5a60049416ef857f5b2635/templates/join_test.go)

Go 1.26.5 일반 모드에서 템플릿 테스트와 하위 테스트 203개가 통과했다. 신규 필수 항목 49개는 race와 CGO 비활성 모드에서도 각각 통과했다. 출력 한도·누적 반복 수·취소 오류에는 템플릿 위치가 있고 부분 HTML을 반환하지 않았다. 같은 엔진에서 여섯 요청이 UTF-8 경계에 걸친 텍스트를 독립적으로 결합했다. 원격에서는 기존 Linux core 작업이 49개 실행을 요구하며 PostgreSQL core 작업이 두 Article HTTP 흐름의 실제 통과를 확인한다. 이 소스의 원격 실행은 남아 있다. [템플릿 필수 실행](../../scripts/ci/portable-core-required.txt) · [DB 필수 실행](../../scripts/ci/postgres-core-required.txt)

기존 1,000행 반복문은 한 CPU에서 기준과 후보를 여섯 차례 교대로 측정했다. 초기 구현의 중앙값은 기준보다 2.21% 높았다. 필터 없는 식의 평가 경로를 분리한 최종 측정은 기준 154.708µs, 후보 155.828µs였다. 양쪽 모두 호출당 15,104바이트와 할당 18회를 사용했다. [측정한 반복문](https://github.com/progresshans/godj/blob/dffca577c5070efbed5a60049416ef857f5b2635/templates/benchmark_test.go)

## T1 지역 변수와 부분 템플릿의 main 통합

지역 변수와 부분 템플릿의 입력 작업을 [PR #37](https://github.com/progresshans/godj/pull/37)에 통합했다.

커밋 `23bed944`, 체크아웃 `93a8a0bd`, 트리 `c049a2fc0ba6`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 13분 54초, 러너 점유 시간 합은 37시간 57분 0초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46803982688)

관련 원본 26개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 71개와 DB 검사 2개가 모드마다 통과했다. 두 데이터베이스의 Helpdesk 편집과 요청별 부분 템플릿 범위를 확인했다. 따옴표 속 공백·구분자와 실제 역순 지정, 유니코드 공백 뒤의 태그 인수를 고정 Django 결과와 대조했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46803982688/artifacts/15569320172) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46803982688/artifacts/15569527773)

Linux와 Apple Silicon에서 고정 Django 관측 2개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46803982688/artifacts/15568905636) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46803982688/artifacts/15568372002)

Chromium의 편집 폼에서 기존 행 20개와 전체 필드셋 22개를 확인했다. 잘못된 UUID를 제출한 행의 입력을 다시 읽고, 서버 종료 후 티켓 30개를 다시 열었다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46803982688/artifacts/15568975338)

수정한 브라우저 검증기가 편집·읽기 전용 두 역할로 보낸 Identity 요청 6건과 버전 헤더를 검증했다. [Article 원본](https://github.com/progresshans/godj/actions/runs/46803982688/artifacts/15568971641)

Apple Silicon에서 제출 커밋의 Go 모듈을 외부 앱에 설치했다. 체크섬은 `h1:8aCzhg84opG+Wy+3gBhe6iZpfmqQmyucr5dWTXbm+2Y=`이다. race 검사를 켠 HTTP 서버에서 요청 8개씩 세 차례를 겹쳤다. 각 응답의 지역 값과 부분 템플릿 입력, 문자열 경로, 바깥 범위의 복구를 Django 6.1과 대조해 24개 응답과 105개 행이 일치했다. 요청 취소 뒤에는 같은 엔진으로 다음 페이지를 렌더링했다.

커밋 `239b5a9d`, 체크아웃 `239b5a9d`, 트리 `c049a2fc0ba6`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 16분 4초, 러너 점유 시간 합은 40시간 19분 49초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46813083064)

관련 원본 27개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 71개와 DB 검사 2개가 모드마다 통과했다. 두 데이터베이스의 Helpdesk 편집과 요청별 부분 템플릿 범위를 확인했다. 따옴표 속 공백·구분자와 실제 역순 지정, 유니코드 공백 뒤의 태그 인수를 고정 Django 결과와 대조했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46813083064/artifacts/15573425804) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46813083064/artifacts/15573971884)

Linux와 Apple Silicon에서 고정 Django 관측 2개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46813083064/artifacts/15572551427) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46813083064/artifacts/15573411263)

Chromium의 편집 폼에서 기존 행 20개와 전체 필드셋 22개를 확인했다. 잘못된 UUID를 제출한 행의 입력을 다시 읽고, 서버 종료 후 티켓 30개를 다시 열었다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46813083064/artifacts/15572697683)

수정한 브라우저 검증기가 편집·읽기 전용 두 역할로 보낸 Identity 요청 6건과 버전 헤더를 검증했다. [Article 원본](https://github.com/progresshans/godj/actions/runs/46813083064/artifacts/15573500445)

## T1 템플릿 대체값과 Helpdesk 집계

Apple Silicon에서 커밋 `59abb0bf`의 공개 렌더러를 Django 6.1의 실제 출력·오류 32개와 대조했다. 기준 `25fe8975`는 잘못된 문법 거절 2개를 통과했고 후보는 32개를 통과했다. CPython 3.12.13·3.13.15·3.14.10에서 같은 잠금 파일로 설치하고 템플릿 관찰 테스트 4개를 두 순서로 실행했다. Python 버전 필드만 제외한 의미 결과의 SHA-256은 모두 `e41a6226c9d49464ec1763979ec90d773e152e3c32d820c3e1796ea8b31e1331`이다. [Django 입력과 출력](../../templates/testdata/default-values-django61.json) · [Go 실행 대조](https://github.com/progresshans/godj/blob/21fbf0efdbc79e51746a610ff14ef4e6eef5374a/templates/default_values_test.go)

Go 1.26.5에서 템플릿 패키지의 normal 실행은 상위·하위 테스트 154개의 통과를 기록했다. 대체값 필수 관측 40개가 normal·race·CGO=0에서 각각 실제 실행됐다. SQLite와 PostgreSQL 17.10의 Helpdesk HTTP 테스트에서는 NULL 집계, 0을 포함한 집계, 넓은 십진 합계, 유한하지 않은 값의 오류, 빈 카테고리를 확인했다. 필수 하위 검사 두 개를 기존 SQLite 상위 테스트에 연결한 뒤 세 모드 모두에서 실행할 패키지·상위 테스트·분할이 같은지 비교했다. [DB 동작](../../examples/helpdesk/ticket_summary_test.go) · [DB 검사 목록](../../scripts/ci/postgres-core-required.txt)

같은 소스의 Chromium 155.0.8059.12에서 집계 검사 33개를 통과했다. 한 행의 세 결측값은 모두 `Not set`, 다른 행의 비용·노력·기간은 각각 `Not set`, `0`, `00:00:00`이었다. 같은 그룹의 실제 HTTP JSON 값과 대조했다. 브라우저 작업 전체는 57.636초였고, 실행 후 다시 연 SQLite 티켓 30개와 증거 파일 53개의 해시를 확인했다. [브라우저 검사](../../examples/helpdesk/testdata/browser/summary_probe.js)

기존 1,000행 반복 렌더링에서 첫 구현 `97ee4656`은 159.848µs에서 173.943µs로 8.82% 느려졌다. 컴파일한 식과 큰 값을 매번 복사하는 경로를 줄인 후 기준과 후보를 한 CPU에서 각각 8번 교대로 측정했다. 중앙값은 160.143µs와 159.647µs였고 둘 다 15,104바이트·18회를 할당했다. 이 브랜치의 Hosted와 main 통합 검증은 남아 있다. [측정한 렌더링](https://github.com/progresshans/godj/blob/56303abeefd1c911ad5954cd062a2e4ed67ce41e/templates/benchmark_test.go)

## T1 반복 순번과 중첩 범위의 main 통합

템플릿 반복 순서와 부모 반복문 작업을 [PR #36](https://github.com/progresshans/godj/pull/36)에 통합했다.

커밋 `5b147efc`, 체크아웃 `f050eb26`, 트리 `c4ac4a640b5d`의 pr에서 131개 검사가 통과했다. Linux 124개, macOS 7개였다. 실제 경과 시간은 1시간 8분 55초, 러너 점유 시간 합은 38시간 0분 20초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46783029878)

관련 원본 26개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 22개와 DB 검사 4개가 모드마다 통과했다. 두 데이터베이스의 Helpdesk 폼에서 행의 순서와 잘못된 입력을 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46783029878/artifacts/15558586531) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46783029878/artifacts/15559268777)

Linux와 Apple Silicon에서 고정 Django 관측 2개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46783029878/artifacts/15559038244) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46783029878/artifacts/15558194765)

커밋 `5ab844f4`, 체크아웃 `5ab844f4`, 트리 `c4ac4a640b5d`의 full에서 140개 검사가 통과했다. Linux 124개, macOS 16개였다. 실제 경과 시간은 1시간 29분 48초, 러너 점유 시간 합은 40시간 39분 3초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46792480873)

관련 원본 27개의 출처와 해시를 대조했다. Linux 일반·race·CGO 비활성 모드에서 이 변경의 공개 템플릿 검사 22개와 DB 검사 4개가 모드마다 통과했다. 두 데이터베이스의 Helpdesk 폼에서 행의 순서와 잘못된 입력을 확인했다. [공개 렌더러](https://github.com/progresshans/godj/actions/runs/46792480873/artifacts/15563865114) · [DB 원본](https://github.com/progresshans/godj/actions/runs/46792480873/artifacts/15564492964)

Linux와 Apple Silicon에서 고정 Django 관측 2개의 실제 시작·종료와 결과를 확인했다. [Linux Python](https://github.com/progresshans/godj/actions/runs/46792480873/artifacts/15563241646) · [macOS Python](https://github.com/progresshans/godj/actions/runs/46792480873/artifacts/15562333241)

첫 회차의 Article 브라우저 검사에서는 Chromium이 Identity 응답 본문을 읽지 못했다. 같은 병합 커밋으로 실패한 작업을 다시 실행해 문서 화면과 생성 클라이언트의 실제 요청 각 6건, 읽기 전용 계정과 저장된 버전을 새 원본에서 확인했다. [첫 회차 실패](https://github.com/progresshans/godj/actions/runs/46792480873/job/143158235756) · [재실행 브라우저 원본](https://github.com/progresshans/godj/actions/runs/46792480873/artifacts/15567302368)

워크플로 2회차에서 최종 결과를 확인했다. 러너 시간에는 이전 실행도 포함했다.

### 별도 Go 앱에 설치한 macOS 검증

제출 커밋 `5b147efc`을 비공개 로컬 Go 모듈 프록시에서 `v0.0.0-20261202005539-5b147efce4c6`로 설치했다. 체크섬은 `h1:Xy7dIadC6ntVGqusxIzImhZyZa3HkSAZcO17W/eX3dc=`이다. Apple Silicon·Go 1.26.5의 외부 앱에서 빌드 입력을 옮긴 뒤 바이너리를 실행했다. 같은 템플릿 엔진의 HTTP 요청을 8개씩 세 차례 겹쳐 중첩 순번과 이스케이프가 있는 24개 응답을 Django 6.1과 대조했다. race 검사를 켠 서버에서 부분 템플릿 처리 중 요청을 취소한 뒤 빈 출력과 취소 원인을 확인하고 같은 엔진으로 새 요청을 처리했다. [설치한 템플릿 소스](https://github.com/progresshans/godj/tree/5b147efce4c68af48531df47151bc48015f941e2/templates)

### 브라우저에서 읽은 응답의 수명

#36 병합 커밋의 첫 Chromium 실행은 Identity 응답 본문을 읽는 단계에서 중단됐다. 이전 화면과 다음 화면이 같은 URL을 읽는 조건을 만들자 기존 관측기는 12회 모두 만료된 응답을 읽었다. 역할마다 새 탭을 열고 응답이 도착할 때 본문 읽기를 시작한 수정 소스 `62ddf508`는 같은 12회에서 새 문서를 확인했다. 실제 Article 앱도 Apple Silicon Chromium 155.0.8059.12에서 두 번 실행해 각각 문서 화면의 요청 6건, 독립 클라이언트 요청 6건, 읽기 권한과 저장된 버전을 대조했다. 첫 원격 로그는 실패한 역할이나 요청 URL까지 식별하지 않는다. [첫 원격 실패](https://github.com/progresshans/godj/actions/runs/46792480873/job/143158235756)

## T1 반복문 필터 인수의 따옴표와 공백

기존 소스 `3a11c33b`에서 공백이 든 필터 인수를 `for`에 전달하면 여섯 경우 모두 `invalid_for`가 발생했다. Django 6.1은 같은 목록을 순회했다. 필터 인수를 수정한 중간 커밋 `08bb0b40`에서는 태그 이름과 첫 인수 사이에 줄 바꿈 방지 공백(U+00A0)을 두면 `unknown_tag`가 발생했다. `a3fd2576`에서 반복문은 다른 태그와 같은 인수 파서를 사용하고 태그 이름과 인수 경계가 같은 유니코드 공백을 인식한다. [반복문 기준 관찰](../../conformance/runners/django/template_loop_reference.py) · [바인딩 기준 관찰](../../conformance/runners/django/template_binding_reference.py)

Apple Silicon에서 Python 3.12.13·3.13.15·3.14.10의 실제 Django 결과를 비교했다. 반복문 관측 19개의 출력·구문 오류가 일치했다. 태그 구분 공백, 인용 부호, 이스케이프, 필터 구분 문자와 역순을 조합한 별도 공개 렌더러 비교 258건에서 렌더링 240건과 구문 오류 18건이 일치했다. Go 1.26.5의 템플릿 패키지 일반 모드에서 124개가 통과했고, 그중 반복문과 바인딩 54개를 race와 CGO=0에서도 확인했다. SQLite·PostgreSQL 17.5의 실제 Helpdesk 편집 폼에서 저장과 행 오류를 검사했다. Chromium에서는 기존 20개·추가 2개의 필드셋과 오류 행을 확인하고 SQLite 티켓 30개를 다시 읽었다. [Go 렌더러 검사](https://github.com/progresshans/godj/blob/239047fc53677f4fc1b019e08623a062513f4526/templates/loop_test.go) · [브라우저 편집 폼](../../examples/helpdesk/testdata/browser/ticket_editor_errors_probe.js)

일반 ASCII 반복문 32개를 담은 템플릿에서 `templates.New`를 여섯 차례 번갈아 측정했다. 중앙값은 기존 42.68µs·297회 할당, 모든 인수를 따옴표 파서로 읽은 첫 구현 45.10µs·329회, 인용 부호가 없는 인수에 표준 공백 분할을 사용한 최종 구현 43.00µs·297회였다. 최종 할당량은 기존과 같은 36,992바이트였다. [인수 파서](https://github.com/progresshans/godj/blob/239047fc53677f4fc1b019e08623a062513f4526/templates/parser.go)

문자열 리터럴에서는 고정 Django 6.1에 경로, 두 종류의 따옴표, 겹친 역슬래시, 필터 구분 문자와 유니코드를 포함한 8개 입력을 추가했다. 기존 Go 파서에서 5개가 달랐고, 수정한 제품 소스 `a371e3f5`에서 8개가 모두 일치했다. Apple Silicon에서 템플릿 패키지 133개 검사를 실행했고, 부분 템플릿 파일 이름의 역슬래시 거부도 확인했다. Python 3.12.13·3.13.15·3.14.10의 지역 변수·부분 템플릿 관측 35개는 Python 버전 필드를 제외하면 같았다. [렌더링 원본](../../templates/testdata/bindings-django61.json) · [관측기](../../conformance/runners/django/template_binding_reference.py) · [Django 문자열 규칙](https://github.com/django/django/blob/6.1/django/utils/text.py#L445-L465)

## T1 지역 변수와 부분 템플릿의 입력

Apple Silicon의 외부 Go 모듈에 로컬 소스 `489ec34b`을 설치했다. Go 모듈 체크섬은 `h1:wHF6n0Hgj5NKpTHHJCyoNpFjKVq7e+evmZ5MHuiPrRk=`이다. 같은 엔진을 공유하는 실제 HTTP 요청 24개의 HTML과 105개 행을 Django 6.1 원본과 비교했다. 지역 변수와 독립된 부분 템플릿에서 각 행의 값, 일반 경로 문자열, 바깥 변수의 복구를 확인했다. 렌더링 중 취소한 한 요청은 출력 없이 종료했고 다음 요청은 정상 응답했다. 별도 파서 비교에서는 변수·필터·지역 값·길이에 쓰인 문자열 416개의 본문을 GoDj의 HTML 이스케이프 규칙에 맞춰 대조했다. [같은 템플릿 소스](https://github.com/progresshans/godj/tree/6c264fc0fa76175ee5e963b896720564801f3a08/templates)

CPython 3.14.10·Django 6.1에서 형제·중첩 변수 바인딩, 목록 안의 이름 가리기, 포함 인수, 상속, 오류, CSRF를 실제로 렌더링했다. 32개 비교 중 28개는 공개 출력 또는 구문 오류가 일치한다. GoDj의 문자열 리터럴 이스케이프, null의 빈 출력, 종료 태그의 추가 인수 거절, `only`에서도 요청에 부여한 CSRF 기능 사용은 별도로 관찰했다. 이전 `c1d13d8e`에 같은 검사 32개를 실행하면 6개가 통과하고 26개가 실패했다. 고정 관찰 SHA-256은 `1d4e771001cd0b2e70022e2d072ac1d46a34e14886fdbe54247ddc8b465a1956`다. [Django 입력과 실제 결과](../../templates/testdata/bindings-django61.json) · [공개 Go 렌더링 비교](https://github.com/progresshans/godj/blob/eb99ee639b1bfa98007b8ab26f270fae4f160522/templates/bindings_test.go)

같은 소스를 Apple Silicon의 CPython 3.12.13·3.13.15·3.14.10에서 실행했다. 고정 uv 0.13.6과 잠금 파일의 네 wheel 해시를 사용해 별도 환경을 만들었다. 세 템플릿 관찰 검사를 정순과 역순으로 각각 실행했고, Python 패치 기록을 제외한 32개 결과의 정규화 SHA-256은 세 환경 모두 `e4c4a0f79d66a1cade98465edf3cac84cb3b5ab0bc7dcd6411447f179f0257e4`였다. [참조 의존성 잠금](../../conformance/reference/drf/uv.lock)

Apple Silicon·Go 1.26.5에서 `fd968404`의 일반·race·CGO=0 모드가 필수 검사 52개를 각각 실행했다. SQLite와 PostgreSQL 17.10에서 혼합 저장, 잘못된 행, 폼 전체 관리 오류 6개를 대조했다. 실제 Chromium 155.0.8059.12에서는 잘못된 UUID의 오류가 편집한 행에 한 개 표시됐고, 수정 후 HTTP 303과 새 티켓 ID 2를 다시 연 SQLite에서 확인했다. 양 DB 이벤트 SHA-256은 `58303c0fa3f468fa59a8268cfac1402e22c4f45ac3e6bcffca0e814f2b864896`다. [실제 HTML·DB 검사](../../examples/helpdesk/ticket_editor_test.go)

`c1cdc84e`의 기존 Helpdesk 브라우저 작업도 같은 Mac에서 전체 실행했다. 저장된 첫 페이지 20행과 빈 폼 2개의 접근 가능한 그룹을 오류 재표시 전후에 읽었고, 새 DB 연결로 원본 티켓 30개를 확인했다. 전용 브라우저 단계는 로컬 명령 로그의 생성부터 마지막 쓰기까지 0.94초였다. 이 작업은 기존 브라우저·로그인·앱 프로세스를 재사용한다. 결과 파일 53개의 해시를 대조하고 행·오류·입력 등 9가지 결과 변조를 각각 거절했다. 브라우저 실행 원본 SHA-256은 `bef2f080539b4019e4b48bf87fbf324158e850135f93fbed68e881f9ca5498bd`다. [브라우저 시나리오](../../examples/helpdesk/testdata/browser/ticket_editor_errors_probe.js) · [생산 작업과 DB 대조](../../scripts/ci/helpdesk_browser.py)

편집 폼 증거를 문자열로 보존하는 `1a8827e1`에서는 별도 SQLite의 다음 티켓 키를 2⁵³으로 설정했다. 실제 Chromium 폼을 11번 제출해 22개 티켓을 만들었다. 서버 종료 후 다시 읽은 총 23행과 대조해, 첫 페이지에서 인접한 ID `9007199254740992`와 `9007199254740993`이 서로 다른 십진 문자열로 남는 것을 확인했다. 기존 숫자 변환은 두 번째 ID를 첫 번째 값으로 반올림했다. 이 소스의 전체 Helpdesk 브라우저 검사도 통과했다. 경계 데이터 실행 원본의 SHA-256은 `07ad43f8962529052061a8c90aed56684a129b36aaded664e36b3e70ea2c4a82`다. [브라우저의 ID 추출](../../examples/helpdesk/testdata/browser/ticket_editor_errors_probe.js) · [정확한 키와 잘못된 증거 검사](../../scripts/ci/test_helpdesk_browser.py)

동일한 1,000행 벤치마크를 단일 CPU와 취소 가능한 컨텍스트로 기준·후보 각 8회 측정했다. 중앙값은 159.202µs와 158.475µs였고 둘 다 15,104바이트·18회를 할당했다. 이 브랜치의 Hosted 실행과 main 통합 검증은 남아 있다. [벤치마크 소스](https://github.com/progresshans/godj/blob/eb99ee639b1bfa98007b8ab26f270fae4f160522/templates/benchmark_test.go)

## A2 Identity 그룹 조건부 편집의 main 통합

Identity 그룹의 조건부 편집 작업을 [PR #35](https://github.com/progresshans/godj/pull/35)에 통합했다.

커밋 `629e4af7`, 체크아웃 `cf5db8b8`, 트리 `b3f973ddfae9`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 8분 39초, 러너 점유 시간 합은 38시간 20분 19초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46760126413)

관련 원본 26개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547007984) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15550266835) · [Chromium](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546658624) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15552775963)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 21개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 13개를 확인했다. 배포 파일의 SHA-256은 `b60e5274184c99a378175bb6cc0748b8a2038731b2a70e71ce835ce40c590538`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546658624)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547897666) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546769174)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546658624) · [Article](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547728181)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547728181) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546769174) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548707101)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 19344바이트의 SHA-256은 `2bf13c803aaa1f0a087701d8d240495a27966cb1c4264d17a11116f1af67e066`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547728181)

설치한 Helpdesk SDK가 마감 미리보기·달력·서비스 일정에 보낸 실제 요청 8건의 날짜·시간대·마이크로초와 권한 오류를 비교했다. 서버 종료 뒤 다시 읽은 SQLite 티켓 30개에서 서비스 시작 하한을 적용한 결과는 26개였다. [일정 요청과 DB 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546658624)

SQLite·PostgreSQL에서 마감·달력·서비스 일정의 실행 24개를 normal·race·CGO=0 모드마다 확인했다. 달력 경계에는 뉴욕·서울·로드하우·아피아가 포함된다. Linux와 Apple Silicon의 고정 Python에서도 날짜·시계·시각 관찰 3개가 각각 시작하고 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15549532915) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548666753) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546769174) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548707101)

설치한 Helpdesk SDK의 티켓 연산 9개를 실제 HTTP 요청 15건에서 확인했다. 생성·일괄 수정·삭제 뒤 SQLite를 다시 열어 남은 행 1개와 저장된 원본 JSON·바이너리 다이제스트를 대조했다. [티켓 요청과 재조회 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546658624)

세 Linux 모드마다 외부 Go SDK의 티켓 관련 검사 18개와 SQLite·PostgreSQL의 생성·일괄 쓰기 관련 실행 11개를 확인했다. Linux와 Apple Silicon에서 고정 Django의 JSON·UUID·Decimal·Duration 관측 4개도 각각 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15549532915) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548666753) · [외부 Go SDK](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547007984) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546769174) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548707101)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547007984)

Identity 문서 화면의 실제 요청 6건과 설치한 SDK의 요청 6건을 확인했다. 그룹 조회 전용 계정의 접근, 200 이후의 버전과 오래된 수정의 412를 SQLite 재조회와 대조했다. [화면과 SDK 원본](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547728181)

두 독립 DB 연결에서 같은 그룹 버전으로 동시에 수정했을 때 한 요청만 저장되는지 확인했다. 서로 다른 그룹이 같은 계정을 수정하는 경우와 오래된 버전으로 수정·삭제한 경우도 Linux 두 아키텍처의 SQLite와 Linux PostgreSQL의 일반·race·CGO=0 실행에서 대조했다. [SQLite ARM64 race](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15552385563) · [PostgreSQL race](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548419648) 설치된 `@godj-example/article-client/identity` 모듈의 SHA-256은 `7b32bcf18a12bf695afafdf4d7287c8f088eaf6142654a37afe67067d689421c`이었다. [설치한 패키지와 실제 브라우저 실행](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547728181)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547007984) · [race](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548693405) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15547278235)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548615675) · [race](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15546344511) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46760126413/artifacts/15548391046)

커밋 `973fb303`, 체크아웃 `973fb303`, 트리 `b3f973ddfae9`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 15분 18초, 러너 점유 시간 합은 41시간 4분 41초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46771687534)

관련 원본 27개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553817713) · [Chromium](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15558121164)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 21개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 13개를 확인했다. 배포 파일의 SHA-256은 `b60e5274184c99a378175bb6cc0748b8a2038731b2a70e71ce835ce40c590538`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15551184808) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15555095130)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643) · [Article](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15555095130) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553588526)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 19344바이트의 SHA-256은 `2bf13c803aaa1f0a087701d8d240495a27966cb1c4264d17a11116f1af67e066`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065)

설치한 Helpdesk SDK가 마감 미리보기·달력·서비스 일정에 보낸 실제 요청 8건의 날짜·시간대·마이크로초와 권한 오류를 비교했다. 서버 종료 뒤 다시 읽은 SQLite 티켓 30개에서 서비스 시작 하한을 적용한 결과는 26개였다. [일정 요청과 DB 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643)

SQLite·PostgreSQL에서 마감·달력·서비스 일정의 실행 24개를 normal·race·CGO=0 모드마다 확인했다. 달력 경계에는 뉴욕·서울·로드하우·아피아가 포함된다. Linux와 Apple Silicon의 고정 Python에서도 날짜·시계·시각 관찰 3개가 각각 시작하고 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554624443) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15555746077) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15555095130) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553588526)

설치한 Helpdesk SDK의 티켓 연산 9개를 실제 HTTP 요청 15건에서 확인했다. 생성·일괄 수정·삭제 뒤 SQLite를 다시 열어 남은 행 1개와 저장된 원본 JSON·바이너리 다이제스트를 대조했다. [티켓 요청과 재조회 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643)

세 Linux 모드마다 외부 Go SDK의 티켓 관련 검사 18개와 SQLite·PostgreSQL의 생성·일괄 쓰기 관련 실행 11개를 확인했다. Linux와 Apple Silicon에서 고정 Django의 JSON·UUID·Decimal·Duration 관측 4개도 각각 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554624443) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15555746077) · [외부 Go SDK](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15555095130) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553588526)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818)

Identity 문서 화면의 실제 요청 6건과 설치한 SDK의 요청 6건을 확인했다. 그룹 조회 전용 계정의 접근, 200 이후의 버전과 오래된 수정의 412를 SQLite 재조회와 대조했다. [화면과 SDK 원본](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065)

두 독립 DB 연결에서 같은 그룹 버전으로 동시에 수정했을 때 한 요청만 저장되는지 확인했다. 서로 다른 그룹이 같은 계정을 수정하는 경우와 오래된 버전으로 수정·삭제한 경우도 Linux 두 아키텍처의 SQLite와 Linux PostgreSQL의 일반·race·CGO=0 실행에서 대조했다. [SQLite ARM64 race](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554494264) · [PostgreSQL race](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554237913) Apple Silicon 일반 모드에서도 같은 SQLite 사례가 통과했다. [macOS SQLite](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15557041747) 설치된 `@godj-example/article-client/identity` 모듈의 SHA-256은 `7b32bcf18a12bf695afafdf4d7287c8f088eaf6142654a37afe67067d689421c`이었다. [설치한 패키지와 실제 브라우저 실행](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) · [race](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554858260) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15552656912)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553413195) · [race](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553758783) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553632108)

## T1 기본 태그와 필터 조사

CPython 3.14.10에서 Django 6.1 기본 엔진이 등록한 세 라이브러리를 읽었다. 고유 이름은 태그 28개, 필터 57개였고 소스 지문을 포함한 등록 목록의 SHA-256은 `02bfc7dac368cb97008038803736b9553202b817ff0a5d3244ae0d10eb73cad3`이다. [고정 목록](../../templates/testdata/django61-builtins.json) · [실제 레지스트리 검증](../../conformance/runners/django/tests/test_template_language_inventory.py)

Go 엔진 `26b8f5f4`의 공개 생성·렌더링 API로 이름 85개를 대조했다. 이름 역변환과 CSRF에는 명시적 요청 기능을 주고, 상속과 포함은 별도 템플릿을 실제로 읽었다. 현재 문법에서 태그 7개와 필터 3개가 기대한 출력을 냈다. 태그 21개와 필터 54개는 파서의 미지원 이름 진단을 확인했다. 이 시점의 비교 출력 SHA-256은 `76714e210331fdbe7b68b1175f2d35b09d4580187e88c42745adb090dab919a6`이다. 지원할 세부 문법, 신뢰 경계와 locale의 책임은 [T1 언어 목록](../../work/0141-template-language-and-extensions.md#언어-목록과-검증-책임)에서 추적한다.

## T1 렌더링 입력 검증의 비용과 취소

반복문을 처음 확장한 `aea885a1`은 기존 1,000행 벤치마크보다 16.95% 느렸다. 할당 프로필에서 객체 수의 99.22%가 닫힌 입력 값의 검증 경로에 있었다. 최종 `26b8f5f4`는 오류 경로를 실패한 값에서만 구성하고, 목록과 큰 문자열을 검증하는 도중 취소를 처리한다. 처음 실험한 방식에서는 취소할 수 없는 컨텍스트도 큰 문자열을 나눠 검사해 1MiB 거절 경로가 7.10% 느려졌다. 이 컨텍스트에는 한 번에 검사하는 경로를 적용했다.

Apple Silicon·Go 1.26.5에서 기준 `41469d0e`와 최종 `26b8f5f4`를 각각 독립 바이너리로 빌드했다. 한 CPU에서 워밍업 후 기준·후보·후보·기준 순서를 네 번 반복한 각 8회 중앙값이다. 취소 가능한 경우에는 두 버전 모두 같은 벤치마크에 `b.Context()`를 전달했다.

| 한 번의 렌더링 | 기준 | 최종 | 시간 변화 | 할당 횟수 |
|---|---:|---:|---:|---:|
| 1,000행, background | 192.994µs | 151.492µs | −21.50% | 2,759 → 18 |
| 1,000행, 취소 가능한 컨텍스트 | 191.571µs | 154.374µs | −19.42% | 2,759 → 18 |
| 1MiB 입력, 64바이트 출력 한도로 거절, background | 24.646µs | 24.551µs | −0.39% | 2 → 2 |
| 같은 입력 거절, 취소 가능한 컨텍스트 | 24.576µs | 26.336µs | +7.16% | 2 → 2 |

1,000행의 할당 크기는 50,682에서 15,104바이트로 줄었다. 취소 가능한 1MiB 거절 경로는 중간 취소를 확인하는 데 1.760µs를 더 썼다. 두 거절 경로 모두 96바이트를 할당했다. 취소 가능한 두 비교의 원본 SHA-256은 렌더링 `ab7447c1e5c5e0ca03ed86058e0327cf2344f14a5f16073cd0865a7c9d84f755`, 거절 `e13d3d6e2a6c24492ededa2fea04cb130e2b87737260d432615042b14dd5a8e9`다. [목록 벤치마크](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/templates/benchmark_test.go) · [출력 한도 벤치마크](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/templates/output_benchmark_test.go)

기존 코드에서 사전 취소, 목록 검사 중 취소, 문자열 검사 중 취소가 모두 데이터 오류로 끝나는 경우를 재현했다. 최종 트리 `193fbb7ebbff`에서 세 경우와 만료한 deadline이 취소 원인과 빈 출력을 반환했다. 유효한 UTF-8의 경계, 잘린 문자와 NUL의 정확한 오류 경로를 확인했다. 템플릿 일반·race 검사와 Django 비교, Helpdesk SQLite·PostgreSQL의 혼합 저장·오류 재표시 네 하위 검사가 통과했다. DB 이벤트의 SHA-256은 `94082b08596ac326a14c5cc822878ddb33ef48e56d3cb60260f165bbd570874c`다. 이 커밋의 Hosted 검증은 후속 통합에서 수행한다. [입력 검증](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/templates/engine.go) · [회귀 검사](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/templates/loop_test.go)

추가 로컬 대조에서 64KiB·128KiB 경계 앞뒤의 정상·불완전 문자열을 일반 문자열과 신뢰된 HTML 값으로 전달했다. 두 컨텍스트에서 936개 결과가 표준 UTF-8·NUL 판정과 일치했다. 504개는 렌더링됐고, 432개는 출력 없이 `rows.0` 오류를 반환했다. 대조 지문은 `1f68e3844e9e950af56e317b833298b3d1df6367901d2db26803603763d2760d`이다.

## T1 반복문의 위치와 중첩 범위

CPython 3.14.10과 Django 6.1로 정순·역순·중첩·포함·빈 분기, 이름 가리기와 잘못된 문법을 실제 렌더링했다. 기존 `41469d0e`의 엔진은 열 사례 중 아홉 결과가 달랐다. `forloop|length`는 4를 반환했고, 고정 Django에서는 `length`, `parentloop`, 두 역방향 카운터를 포함해 8을 반환했다. 비교 원본의 SHA-256은 `26771008b3be8f391705284517d8f12b4b3d781b4ab348aa991d6dec50937c1c`이다. [관찰기](../../conformance/runners/django/template_loop_reference.py) · [입력과 출력](../../templates/testdata/for-loops-django61.json)

Apple Silicon의 Go 1.26.5에서 커밋 `aea885a1`, 트리 `571b9b477c04`로 열 결과가 일치했다. 일반 모드에서는 `./templates` 전체가 통과했다. race 모드에서 같은 입력, 동시 렌더링과 호출 간 범위 복원, 취소·목록 한도 초과의 출력 폐기를 확인했다. 당시 파일의 Git blob은 `6e2be7b72fb09cec592b0cfca2d6f8de39f8e54b`이다. 후속 공개 커밋에서 두 검사 함수의 본문이 당시 원본과 일치한다. [반복문 렌더 검사](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/templates/loop_test.go#L16) · [출력 한도 검사](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/templates/loop_test.go#L84)

같은 커밋에서 Helpdesk 티켓 폼의 혼합 저장과 잘못된 행의 재표시를 SQLite 및 PostgreSQL 17.10에서 실행했다. HTML을 파싱해 필드셋의 순서·총수를 실제 렌더링한 행 수와 대조하고 기존 폼·DB 결과를 검사했다. 네 DB별 하위 검사 모두 실행됐고 이벤트 원본의 SHA-256은 `e782dcc481f3f6ff943638c768bf082c670587b06c89fdcd0a75fee364edca34`이다. 원격에서는 Linux 세 모드의 core 이벤트, 두 DB의 네 하위 검사와 고정 Python 관측을 확인할 예정이다. [실제 HTTP 폼 검사](../../examples/helpdesk/ticket_editor_test.go) · [core 필수 목록](../../scripts/ci/portable-core-required.txt)

Apple Silicon의 Chromium 155.0.8059.12에서도 `cd9a041d`의 Helpdesk 편집 폼을 열었다. 저장된 티켓 1개와 빈 폼 2개의 그룹 이름은 `Ticket 1 of 3`부터 `Ticket 3 of 3`까지였다. 잘못된 UUID를 제출하자 HTTP 200으로 오류와 입력값이 다시 표시됐고 세 그룹과 DB 행이 유지됐다. UUID를 수정해 다시 제출하자 HTTP 303 뒤 그룹이 네 개로 늘었다. API와 서버 종료 후 다시 연 SQLite에서 새 티켓 ID 2와 기존 티켓을 확인했다. 로컬 관찰 원본의 SHA-256은 `0c1e80e65ae719f73e28f229a03481203953f25433b2db553e612680b3376c79`이다. [티켓 편집 폼](https://github.com/progresshans/godj/blob/ecee3b409df1954e0e29301e59801d90db5a6c72/examples/helpdesk/editor_templates/tickets.html) · [SQLite를 다시 여는 브라우저 검증 앱](../../examples/helpdesk/testdata/browser/main.go)

## A2 브라우저 SDK의 Ticket 모델 main 통합

브라우저 SDK의 Ticket 모델 읽기·쓰기 작업을 [PR #34](https://github.com/progresshans/godj/pull/34)에 통합했다.

커밋 `8800c1d5`, 체크아웃 `63d25573`, 트리 `bf5abd9c9638`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 10분 55초, 러너 점유 시간 합은 38시간 29분 5초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46732434028)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534632978) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15536697451) · [Chromium](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535360638) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15540591558)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 21개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 13개를 확인했다. 배포 파일의 SHA-256은 `01bf71917f737eaf794767f3d95b3fac72d8e08008e57a168298d7c3c5772bd7`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535360638)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535800998) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535606510)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535360638) · [Article](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535530842)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535530842) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535606510) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15536142481)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 17306바이트의 SHA-256은 `f9056fa08ba860d8636ee68bbdca2533470efa7531f6914de3bc553c947858fe`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535530842)

설치한 Helpdesk SDK가 마감 미리보기·달력·서비스 일정에 보낸 실제 요청 8건의 날짜·시간대·마이크로초와 권한 오류를 비교했다. 서버 종료 뒤 다시 읽은 SQLite 티켓 30개에서 서비스 시작 하한을 적용한 결과는 26개였다. [일정 요청과 DB 원본](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535360638)

SQLite·PostgreSQL에서 마감·달력·서비스 일정의 실행 24개를 normal·race·CGO=0 모드마다 확인했다. 달력 경계에는 뉴욕·서울·로드하우·아피아가 포함된다. Linux와 Apple Silicon의 고정 Python에서도 날짜·시계·시각 관찰 3개가 각각 시작하고 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15537765848) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535494167) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535606510) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15536142481)

설치한 Helpdesk SDK의 티켓 연산 9개를 실제 HTTP 요청 15건에서 확인했다. 생성·일괄 수정·삭제 뒤 SQLite를 다시 열어 남은 행 1개와 저장된 원본 JSON·바이너리 다이제스트를 대조했다. [티켓 요청과 재조회 원본](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535360638)

세 Linux 모드마다 외부 Go SDK의 티켓 관련 검사 18개와 SQLite·PostgreSQL의 생성·일괄 쓰기 관련 실행 11개를 확인했다. Linux와 Apple Silicon에서 고정 Django의 JSON·UUID·Decimal·Duration 관측 4개도 각각 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15537765848) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535494167) · [외부 Go SDK](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534632978) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535606510) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15536142481)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534632978)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534632978) · [race](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15535751919) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534597597)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534881070) · [race](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15534891853) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46732434028/artifacts/15533822467)

커밋 `36cc7ce3`, 체크아웃 `36cc7ce3`, 트리 `bf5abd9c9638`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 16분 19초, 러너 점유 시간 합은 41시간 54분 24초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46746036375)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541890962) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540519638) · [Chromium](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540147973) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15547910598)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 21개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 13개를 확인했다. 배포 파일의 SHA-256은 `01bf71917f737eaf794767f3d95b3fac72d8e08008e57a168298d7c3c5772bd7`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540147973)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540882489) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15542169552)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540147973) · [Article](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541052460)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541052460) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15542169552) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540083670)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 17306바이트의 SHA-256은 `f9056fa08ba860d8636ee68bbdca2533470efa7531f6914de3bc553c947858fe`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541052460)

설치한 Helpdesk SDK가 마감 미리보기·달력·서비스 일정에 보낸 실제 요청 8건의 날짜·시간대·마이크로초와 권한 오류를 비교했다. 서버 종료 뒤 다시 읽은 SQLite 티켓 30개에서 서비스 시작 하한을 적용한 결과는 26개였다. [일정 요청과 DB 원본](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540147973)

SQLite·PostgreSQL에서 마감·달력·서비스 일정의 실행 24개를 normal·race·CGO=0 모드마다 확인했다. 달력 경계에는 뉴욕·서울·로드하우·아피아가 포함된다. Linux와 Apple Silicon의 고정 Python에서도 날짜·시계·시각 관찰 3개가 각각 시작하고 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15545446908) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541353759) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15542169552) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540083670)

설치한 Helpdesk SDK의 티켓 연산 9개를 실제 HTTP 요청 15건에서 확인했다. 생성·일괄 수정·삭제 뒤 SQLite를 다시 열어 남은 행 1개와 저장된 원본 JSON·바이너리 다이제스트를 대조했다. [티켓 요청과 재조회 원본](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540147973)

세 Linux 모드마다 외부 Go SDK의 티켓 관련 검사 18개와 SQLite·PostgreSQL의 생성·일괄 쓰기 관련 실행 11개를 확인했다. Linux와 Apple Silicon에서 고정 Django의 JSON·UUID·Decimal·Duration 관측 4개도 각각 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15545446908) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541353759) · [외부 Go SDK](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541890962) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15542169552) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540083670)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541890962)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541890962) · [race](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541929884) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15541960829)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15540312032) · [race](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15539804316) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46746036375/artifacts/15542093290)

## Article 패키지에서 Identity 그룹 클라이언트 설치

기존 트리 `8cbb4234805f`에서 빌드한 Article tarball을 빈 npm 앱에 설치했다. 기본 모듈의 `request`는 로드됐고 `@godj-example/article-client/identity`는 `ERR_PACKAGE_PATH_NOT_EXPORTED`로 실패했다. 기존 Chromium 검사에서는 테스트 앱에 따로 생성한 Identity 파일로 그룹을 수정했다. [설치와 번들 확인](../../api/openapi/typescript/verify-client.mjs)

제품 커밋 `33e83dbf`에서 Node 22.12.0/npm 10.9.0과 Node 24.11.1/npm 11.6.2로 각각 공개 예제를 빌드하고 독립 앱에 설치했다. 두 tarball은 20,711바이트로 SHA-256이 `d52be6a883921a7750938701a0e2a3adcbc74776fc21f5730c29150b052b8b0a`였다. 기본 모듈과 Identity 모듈의 JS·타입 선언을 설치본과 대조했다. README의 그룹 수정 예제가 strict TypeScript로 컴파일됐고 숫자형 버전, 필수 헤더 생략, 412에서 성공 헤더 읽기는 타입 검사에서 거절됐다. [패키지 내보내기](../../examples/article/browser-client/package.json) · [소비자 예제](../../examples/article/browser-client/README.md#그룹-조회와-수정)

Apple Silicon의 Chromium 155.0.8059.12에서 SQLite와 PostgreSQL 17.5에 각각 설치형 그룹 클라이언트의 요청 6건과 문서 화면의 요청 6건을 보냈다. `9007199254740993`을 보낸 수정은 200과 다음 버전을 반환했고, 이전 버전을 다시 보내면 412가 나왔다. 독립 연결에서 두 그룹의 저장된 이름과 버전 `9007199254740994`를 확인했다. 실제 Helpdesk·Article·Identity 문서를 재생성한 외부 앱은 개발 의존성을 정리한 뒤 세 모듈을 로드했다. [실제 브라우저와 저장 행](../../scripts/ci/article_browser.py) · [설치한 생성기](../../api/openapi/typescript/verify-generator-package.mjs)

Apple Silicon의 추가 관측에서는 커밋 `120c6681`의 패키지를 설치한 두 Chromium 세션이 같은 그룹을 편집했다. 테스트 서버는 같은 버전의 PATCH 두 건이 모두 도착한 뒤 앱에 전달했다. SQLite·PostgreSQL 각각에서 다섯 쌍에 항상 200 한 건과 412 한 건이 돌아왔다. DB별 HTTP 요청 25건과 서버 종료 뒤 별도 SQL 조회에서 마지막 승자의 이름, 버전 `9007199254740998`과 대조 그룹의 원래 버전을 확인했다. [SDK가 사용하는 그룹 연산](../../examples/article/browser-client/identity-operations.json) · [두 연결에서의 저장소 동시 수정 검사](../../internal/accountstoretest/catalog_concurrency.go)

## Identity 문서 화면에서 그룹 버전으로 편집

Apple Silicon에서 제품 커밋 `63dd1048`, 트리 `2e62cc1bf9fd`를 Chromium 155.0.8059.12으로 검증했다. 페이지와 검사만 추가한 `7edcc836`에서 그룹 조회의 실제 HTTP `Revision`은 `9007199254740993`이었지만 응답 화면에는 값이 없었다. 수정한 화면은 실제 HTTP 상태에 선언된 헤더의 원문을 표시한다. 인증 프로필에 등록된 헤더와 쿠키 값은 표시 대상에서 제외한다. [응답 표시](../../api/openapi/browse/explorer.js) · [Identity 화면과 문서의 등록](../../examples/article/internal/siteapp/siteapp.go)

그룹 편집자가 문서 화면에서 목록과 단건을 읽은 뒤 화면의 버전을 `If-Revision`에 입력했다. 첫 PATCH는 200과 `9007199254740994`, 앞선 버전을 다시 제출한 PATCH는 412와 `revision_conflict`를 반환했다. 편집자와 그룹 조회 전용 계정이 다시 읽은 이름·버전이 일치했다. 그룹 조회 전용 계정은 Identity 화면과 원본 문서를 열 수 있었고 수정 양식은 숨겨졌다. 이 계정의 Article 문서 화면은 403이었다. 비로그인과 Article 조회 전용 계정은 Identity 화면과 원본 문서 모두에서 403을 받았다. 계정 도메인을 설치하기 전에는 두 Identity 경로에서 404를 확인했다. [Chromium 요청과 화면 대조](../../examples/article/testdata/browser/identity_explorer_probe.js) · [공개 전용 기동 검사](../../examples/article/internal/siteapp/siteapp_test.go)

SQLite를 다시 연결해 확인한 화면용 그룹과 기존 SDK용 그룹은 각각 한 번만 변경됐다. 같은 제품과 브라우저를 PostgreSQL 17.5에 연결했다. 두 테스트 파일의 로컬 DB 어댑터를 교체했고, 독립 psql 연결에서 두 그룹의 이름과 최종 버전을 다시 읽었다. 두 DB에서 문서 화면의 요청 6건과 SDK의 요청 6건이 일치했다. 화면의 요청·헤더 원본 SHA-256은 `048f5801221a869834cee7d8fbf70120dad3c4889f46dc1b45583aa5a99b1c2e`이었다. Article 브라우저의 로컬 SQLite 실행은 18.436초, 같은 화면 자산을 쓰는 Helpdesk 실행은 34.628초였다. PostgreSQL 준비·브라우저·SQL 대조·종료는 18.381초였다. [재연결 검사](../../examples/article/internal/siteapp/explorer_browser_test.go) · [CI 원본 검증](../../scripts/ci/article_browser.py)

별도의 로컬 도서 목록 예제에서 같은 공개 `browse.Routes`를 사용했다. 서비스가 두 응답에 헤더를 함께 보내도 200에는 선언한 커서 `000017`, 204에는 재고 값 `007`이 표시됐다. 기본 헤더와 문서에 대소문자만 다르게 선언한 이름은 한 번만 표시됐다. 실제 원본에서 역할·상태·자원·자릿수·요청 수·저장값을 바꾼 21개 사례를 수집기 검증과 독립 판독기가 모두 거절했다. 해당 제출의 Hosted 검증은 남아 있다. Linux normal의 기존 Article Chromium 작업이 화면·SDK·SQLite 원본을 생산한다.

## A2 브라우저의 조건부 그룹 수정

Apple Silicon의 커밋 `a5290a4b`에서 Article이 세션으로 제공한 Identity 문서로 그룹 목록·단건 조회·부분 수정 클라이언트를 생성했다. Chromium 155.0.8059.12에서 같은 그룹을 두 편집자가 읽고 순서대로 수정하는 요청 6건을 실행했다. 처음 읽은 버전 `9007199254740993`이 `If-Revision`으로 전송됐다. 첫 수정은 200과 `Revision: 9007199254740994`, 이전 버전의 수정은 412와 `revision_conflict`를 반환했다. HTTP가 끝난 뒤 새 SQLite 연결에서 첫 수정만 저장된 것을 확인했다. [그룹 편집 소비자](../../examples/article/testdata/browser/identity_consumer.ts) · [HTTP와 저장 행 검증](../../scripts/ci/article_browser.py)

임시 PostgreSQL 17.5에서도 같은 커밋의 Article 사이트와 Chromium을 실행했다. 테스트용 DB 연결을 PostgreSQL로 교체했고 제품 코드와 소비자 번들은 같은 소스에서 만들었다. 요청 6건의 메서드·경로·상태·요청 및 응답 버전이 SQLite와 일치했고, 별도 SQL 연결에서도 최종 그룹 이름과 버전을 읽었다. SQLite에서 두 앱의 Chromium과 생성기 설치 검증은 88.791초, PostgreSQL의 Article 검증은 29.148초였다.

이전 `5b52720a`의 배포용 생성기는 Identity 세션 22개 연산 중 정수 요청 헤더를 사용하는 10개를 거절했다. 같은 일곱 문서로 새 생성기를 설치해 개별 생성과 strict TypeScript 컴파일을 실행했다. 세션 문서의 연산은 Account 6개, Article 11개, Article v2 11개, Helpdesk 37개, Identity 22개 모두 생성됐다. 브라우저 생성기는 현재 Bearer 문서의 Article 11개와 Identity 22개를 지원하지 않는다. Go SDK의 Session·Bearer 검증은 별도로 유지한다. [공개 문서](../../api/openapi/consumertest/testdata/client/specs/) · [기존 Go 소비자](../../api/openapi/consumertest/README.md)

외부 앱에 설치한 생성기 tarball의 SHA-256은 `dc33156d9fc428e2ec04532a1841e9bd682bcd6d036e322ef771b109a946b416`다. 이 CLI가 만든 그룹 클라이언트는 Chromium에서 사용한 원본과 바이트 단위로 일치했고, 개발 의존성을 제거한 뒤에도 세 클라이언트를 로드했다. 정수 헤더 852개 입력에서 응답을 읽는 852개 판정은 Go의 십진 int64 판독·범위와, 요청을 보내는 852개 판정은 Go의 선언된 `If-Revision` 파서와 일치했다. 숫자를 반올림하거나 요청·원본 파일·설치 결과를 바꾼 18개 사례는 검증기가 거절했다. 해당 커밋의 Hosted PR과 main 검증은 남아 있다. [생성기 설치 경로](../../api/openapi/typescript/verify-generator-package.mjs) · [정수 헤더 경계 검사](../../api/openapi/typescript/generator.test.mjs)

## A2 브라우저 SDK의 일정 조회 main 통합

브라우저 SDK의 Helpdesk 일정 조회 작업을 [PR #33](https://github.com/progresshans/godj/pull/33)에 통합했다.

커밋 `f2cd1732`, 체크아웃 `00438aaa`, 트리 `ba90e5b7df5b`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 10분 3초, 러너 점유 시간 합은 38시간 0분 25초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46703079619)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15517564907) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15519057369) · [Chromium](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15516839320) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15525620406)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 12개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 10개를 확인했다. 배포 파일의 SHA-256은 `4e4ff830653f051ae2f1ff7e76f6fe685d1363d4f3dc175d0e21b5354490c4c7`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15516839320)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15522006501) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15523401862)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15516839320) · [Article](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15517876418)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15517876418) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15523401862) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15519480313)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 13850바이트의 SHA-256은 `5eeb15680a43253f94f14a2044004251869bd1a0113da94cdad46d1da007a97d`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15517876418)

설치한 Helpdesk SDK가 마감 미리보기·달력·서비스 일정에 보낸 실제 요청 8건의 날짜·시간대·마이크로초와 권한 오류를 비교했다. 서버 종료 뒤 다시 읽은 SQLite 티켓 30개에서 서비스 시작 하한을 적용한 결과는 26개였다. [일정 요청과 DB 원본](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15516839320)

SQLite·PostgreSQL에서 마감·달력·서비스 일정의 실행 24개를 normal·race·CGO=0 모드마다 확인했다. 달력 경계에는 뉴욕·서울·로드하우·아피아가 포함된다. Linux와 Apple Silicon의 고정 Python에서도 날짜·시계·시각 관찰 3개가 각각 시작하고 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15523585715) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15519245992) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15523401862) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15519480313)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15517564907)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15517564907) · [race](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15521447801) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15518990878)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15518681931) · [race](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15519038075) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46703079619/artifacts/15516824827)

커밋 `3f58d4bc`, 체크아웃 `3f58d4bc`, 트리 `ba90e5b7df5b`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 16분 35초, 러너 점유 시간 합은 42시간 30분 17초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46717424669)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15524567698) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15529835729) · [Chromium](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525727428) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15533383711)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 12개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 10개를 확인했다. 배포 파일의 SHA-256은 `4e4ff830653f051ae2f1ff7e76f6fe685d1363d4f3dc175d0e21b5354490c4c7`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525727428)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525482791) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526808214)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525727428) · [Article](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526672882)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526672882) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526808214) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526112736)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 13850바이트의 SHA-256은 `5eeb15680a43253f94f14a2044004251869bd1a0113da94cdad46d1da007a97d`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526672882)

설치한 Helpdesk SDK가 마감 미리보기·달력·서비스 일정에 보낸 실제 요청 8건의 날짜·시간대·마이크로초와 권한 오류를 비교했다. 서버 종료 뒤 다시 읽은 SQLite 티켓 30개에서 서비스 시작 하한을 적용한 결과는 26개였다. [일정 요청과 DB 원본](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525727428)

SQLite·PostgreSQL에서 마감·달력·서비스 일정의 실행 24개를 normal·race·CGO=0 모드마다 확인했다. 달력 경계에는 뉴욕·서울·로드하우·아피아가 포함된다. Linux와 Apple Silicon의 고정 Python에서도 날짜·시계·시각 관찰 3개가 각각 시작하고 통과했다. [race DB 원본 1](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15528490742) · [race DB 원본 2](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15529305367) · [Linux Python](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526808214) · [Apple Silicon Python](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526112736)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15524567698)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15524567698) · [race](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15526992915) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15527030578)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525741949) · [race](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525238365) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46717424669/artifacts/15525922261)

## A2 브라우저 SDK의 Ticket 모델 필드

Apple Silicon의 제품 트리 `e03429fe038d`에서 다시 생성·설치한 SDK로 SQLite와 PostgreSQL 각각에 Chromium 요청 5건을 보냈다. 윤일, 시계의 마지막 마이크로초, 음수 1마이크로초, 고정 소수점 금액 `999999999999.99`를 저장했다. `+09:00` 시각의 9자리 소수초가 UTC 6자리로 돌아왔고, 시계와 금액을 null로 수정할 때 생략한 필드가 보존됐다. 서버 종료 뒤 모델과 별도 SQL 연결로 다섯 값을 대조했다. [모델 시간 쓰기](../../examples/helpdesk/time_test.go) · [정확한 금액의 저장](../adr/0069-exact-decimal-values-and-storage.md)

커밋 `9d8aa69c`에서 설치한 공개 생성기로 Helpdesk 문서의 37개 연산을 개별 생성하고 하나의 모듈로 다시 생성해 strict TypeScript로 컴파일했다. 이전 `05fb9e70`에서 거절한 Ticket 연산 8개가 포함됐고 Article v2는 11/11이었다. 앱에 설치한 SDK에는 실제 사용하는 Helpdesk 21개와 Article 8개를 선택했다. 외부 프로젝트에서 두 SDK의 소스를 재생성한 뒤 `verbatimModuleSyntax`로 컴파일하고 개발 의존성을 제거한 상태로 로드했다. 생성기 tarball의 SHA-256은 `66f143f7765b8c3694c59c5b9b53f730bb2d5eab8547971542ad56601a848e44`이다. [생성기 설치 검증](../../api/openapi/typescript/verify-generator-package.mjs) · [Helpdesk 설치와 사용](../../examples/helpdesk/browser-client/README.md)

Apple Silicon의 Chromium 155.0.8059.12에서 SQLite Helpdesk에 보낸 티켓 요청 15건을 메서드·경로·상태로 확인했다. 중복 UUID 일괄 생성은 두 번째 항목의 오류로 400을 반환했다. 성공한 일괄 생성·수정, 요청 순서의 우선순위 변경, 삭제 후 404, 생략과 명시적 null도 확인했다. 새 연결에서 다시 읽은 티켓 한 행의 UUID·우선순위·JSON·SHA-256이 브라우저 값과 일치했다. SQLite가 보낸 `9007199254740993`, `1.2300`, `1e+80`의 자릿수를 보존했다. 두 앱의 브라우저와 외부 생성기 설치 검증에는 89.247초가 걸렸다. [외부 앱](../../examples/helpdesk/testdata/browser/typescript_consumer.ts) · [HTTP 및 DB 검증기](../../scripts/ci/helpdesk_browser.py)

같은 npm SDK와 Helpdesk를 PostgreSQL 17.5에 연결해 별도로 실행했다. 임시 클러스터의 DB 연결만 교체한 fixture에서 인증된 브라우저 요청 5건, JSON 지우기·복원, 재접속한 행과 SQL 원본을 확인했다. JSONB는 `1e+80`을 1 뒤에 0이 80개인 정수로 반환했다. SDK가 읽은 JSON과 DB에서 다시 읽은 JSON의 SHA-256은 `f014e222b4663c730070772559ce17e88236e7f031789a5b85fb09f9005c94ca`였다. 저장된 JSON에서 계산한 값이 SQLite의 해시와 다른 이유다. [저장된 값의 해시 계산](../../examples/helpdesk/payload_digest.go) · [PostgreSQL JSONB 계약](../BACKEND_MATRIX.md)

공개 Go 모델과 API 직렬화기, 설치한 SDK에 같은 JSON 원문 708개를 전달했다. 공개 API와 SDK는 283개를 받아들이고 425개를 거절했으며, 수용한 283개 모두 원래 값의 숫자 표기와 값을 보존했다. 모델 단독으로 허용한 사례 5개에는 API에서 금지한 NUL과 루트를 포함해 64단계를 넘긴 값이 있었다. SDK의 경계 테스트에 루트 깊이 차이를 반영했다. 브라우저·DB 원본 검증기도 요청 생략, ID 교체, 숫자 자릿수·해시 변경 등 16개 변형을 거절했다. 이 커밋의 Hosted PR과 main 검증은 남아 있다. [API 직렬화기](../../serializers/json_field.go) · [SDK 회귀 검사](../../examples/helpdesk/testdata/browser/typescript_wire.mjs)

## A2 브라우저 SDK의 메서드 조회 main 통합

브라우저 SDK의 HTTP 메서드 조회 작업을 [PR #32](https://github.com/progresshans/godj/pull/32)에 통합했다.

커밋 `c8bcec0d`, 체크아웃 `f3fc4325`, 트리 `30427916fbc1`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 22분 28초, 러너 점유 시간 합은 38시간 10분 5초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46670211221)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500697658) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15502064675) · [Chromium](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500808234) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15509176293)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `5a3c719b36dab610d0def9fc5f68361a1393ae4f96b447d29cb3e4b9b24a6086`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500808234)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500508741) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500698531)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500808234) · [Article](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15502495403)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15502495403) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500698531) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500658684)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 12645바이트의 SHA-256은 `4c37227cc9b8567769617f03ed9fca65b162da3784222e21e6d326267e23593f`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15502495403)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500697658)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500697658) · [race](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500654105) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500842550)

같은 커밋에서 실패 작업 재실행 2회차의 실제 러너 작업 2개를 확인했다. 유지된 성공 작업은 최초 생산 회차의 원본과 대조했다. 러너 점유 시간에는 앞서 실패한 실행도 포함했다. Ubuntu 글꼴 다운로드 시간 초과로 첫 회차의 계정 브라우저 검사가 준비 단계에서 멈췄다. 재실행 원본에서 기본·사용자 지정·문서 계정의 SQLite 및 PostgreSQL 필수 관측 15개가 모두 실행되고 통과했다. [첫 회차 로그](https://github.com/progresshans/godj/actions/runs/46670211221/job/142723157791) · [재실행 원본](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15511175169)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15501720429) · [race](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15502141811) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46670211221/artifacts/15500257584)

커밋 `52112cca`, 체크아웃 `52112cca`, 트리 `30427916fbc1`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 15분 25초, 러너 점유 시간 합은 41시간 25분 32초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46687684488)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512190055) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512742547) · [Chromium](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510698795) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15515668372)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `5a3c719b36dab610d0def9fc5f68361a1393ae4f96b447d29cb3e4b9b24a6086`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510698795)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15509559075) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510298688)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510698795) · [Article](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512686653)

Article의 설치형 SDK에서 HEAD 6건(상태 200, 200, 400, 404, 404, 403)의 빈 본문과 세션 CSRF를 확인했다. OPTIONS 3건(200, 200, 403)의 허용 메서드와 익명 접근 결과를 고정 DRF 3.18의 실제 관측과 대조했다. [Chromium](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512686653) · [Linux DRF](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510298688) · [Apple Silicon DRF](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15509404270)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 12645바이트의 SHA-256은 `4c37227cc9b8567769617f03ed9fca65b162da3784222e21e6d326267e23593f`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512686653)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512190055)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15512190055) · [race](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15509409422) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15509783374)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15511172332) · [race](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510908471) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15510543665)


병합 커밋에서도 기본·사용자 지정·문서 계정을 SQLite와 PostgreSQL에서 시작한 뒤 다시 열었다. 필수 항목 15개의 시작과 통과, 전체 24개의 통과와 skip 0개를 원본에서 확인했다. [main 계정 브라우저 원본](https://github.com/progresshans/godj/actions/runs/46687684488/artifacts/15511189290)

## A2 브라우저 SDK의 날짜와 일정

Apple Silicon의 커밋 `dc575909`에서 Chromium 155.0.8059.12로 실행 중인 Helpdesk의 문서를 받아 생성기를 외부 프로젝트에 설치했다. 마감 달력·마감 미리보기·서비스 일정은 이전 `c92aa098`의 생성기가 날짜·시각 형식에서 거절한 연산이다. 같은 문서의 각 연산을 생성하고 성공한 연산을 함께 strict TypeScript로 컴파일했을 때 Helpdesk는 26/37에서 29/37이 됐고 Article v2는 11/11이었다. 새 생성기 tarball의 SHA-256은 `c5a11dbd6fa45de20106789dad9b7e101290979c2085572ec77a21bae713ac90`이다. [생성 도구](../../api/openapi/typescript/) · [컴파일에 사용한 문서](../../api/openapi/consumertest/testdata/client/specs/)

Helpdesk 앱에 설치한 SDK는 열두 연산을 포함한다. 일정 API에 보낸 요청 8건에서 정상 응답 5건, 잘못된 날짜·오프셋 없는 시각에 대한 400 두 건, 익명 요청의 403 한 건을 확인했다. `+09:00` 입력의 9자리 소수초는 UTC 6자리로 돌아왔다. 윤일 범위, `US/Eastern`의 날짜 그룹, 서비스 시작·종료의 1마이크로초 차이를 브라우저가 기록한 URL·상태와 재접속한 SQLite의 티켓 30개로 대조했다. 서비스 시작 하한을 적용한 결과는 26개였다. 두 앱의 Chromium과 독립 생성기 설치·실행은 89.604초 걸렸다. [외부 소비자](../../examples/helpdesk/testdata/browser/typescript_consumer.ts) · [브라우저 원본 검증](../../scripts/ci/helpdesk_browser.py)

생성된 클라이언트와 Go의 달력·시각 판독기에 날짜 678개와 시각 447개의 입력·출력, 시계 220개의 출력을 전달했다. 유효성 판정 2,470건이 일치했다. Python 3.12.13·3.13.15·3.14.10의 Django 6.1·DRF 3.18.0에서도 날짜·시각·시계 관측을 실행했다. DRF는 정각의 시각에서 소수초를 생략할 수 있고 GoDj의 응답은 UTC 6자리를 사용한다. 이 SDK의 Hosted 실행은 남아 있다. [Go 날짜](../../calendar/date.go) · [Go 시각](../../internal/temporal/datetime.go) · [설치한 SDK의 경계 검사](../../examples/helpdesk/testdata/browser/typescript_wire.mjs)

Helpdesk 문서의 Ticket 관련 여덟 연산에서 생성기가 처음 보고한 오류는 UUID 또는 정수 enum이다. Ticket의 JSON 숫자 원문과 바이너리 인코딩도 두 스키마를 지원할 때 함께 확인할 범위다. [Ticket 스키마](../../api/openapi/consumertest/testdata/client/specs/helpdesksession.json)

## 긴 체크아웃의 네이티브 소스 검증 main 통합

독립 네이티브 소스 검증 작업을 [PR #31](https://github.com/progresshans/godj/pull/31)에 통합했다.

커밋 `efa46a32`, 체크아웃 `75e7603b`, 트리 `bcb8a1d350bc`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 16분 29초, 러너 점유 시간 합은 37시간 9분 44초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46642392521)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15484649864) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15488755081) · [Chromium](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15487815148) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15492022862)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15487815148)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15486224556) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15487021784)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15487815148) · [Article](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15486796491)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 12417바이트의 SHA-256은 `e6f052147ad5e62991b476db3cc7f84b3aa1dd886e22bc73c090cd8ef9939aec`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15486796491)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15484649864)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15484649864) · [race](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15487148385) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15485699689)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15484878468) · [race](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15486693116) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15485099903)

커밋 `e6e85d32`, 체크아웃 `e6e85d32`, 트리 `bcb8a1d350bc`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 18분 56초, 러너 점유 시간 합은 41시간 29분 40초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46655414868)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492463979) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15493703595) · [Chromium](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492408845) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15500656364)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492408845)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15494775189) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15490634986)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492408845) · [Article](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15493105755)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 12417바이트의 SHA-256은 `e6f052147ad5e62991b476db3cc7f84b3aa1dd886e22bc73c090cd8ef9939aec`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15493105755)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492463979)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492463979) · [race](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15493791989) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15490959716)

Linux 세 모드의 원본에서 각각 소유자 2개의 의존성, 임베드 파일 변경 감지 6개, 긴 경로·잘린 레코드·파일 한도를 포함한 파서 검사 9개를 확인했다. [normal](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15492910184) · [race](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15494161514) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46655414868/artifacts/15493521711)

## 선행 PR의 실제 Article 문서에서 브라우저 메서드 생성

PR #31의 Chromium 작업이 실행 중인 Article에서 받은 v2 문서와 패키징한 생성기를 사용했다. 이전 패키지를 독립 npm 앱에 설치했을 때 목록·단건의 HEAD와 OPTIONS 네 연산이 각각 거절됐고 이전 출력은 보존됐다. 같은 잠금 파일로 제품 트리 `07c2a67939b2`의 생성기를 설치해 네 연산을 모두 생성했다. 앱이 선택한 8개 연산을 함께 생성한 소스가 공개 예제와 바이트 단위로 일치했고, 별도 소비자의 strict TypeScript 타입 검사도 통과했다. 생성과 타입 검사는 로컬에서 실행했다. [원격에서 받은 문서와 패키지](https://github.com/progresshans/godj/actions/runs/46642392521/artifacts/15486796491) · [소비자의 타입 검사](../../examples/article/testdata/browser/typescript_types.ts)

## A2 브라우저 SDK의 HEAD와 OPTIONS

Apple Silicon 커밋 `36ea7bd6`에서 설치한 생성기에 Article v2의 실제 문서 11개 연산을 각각 입력하고, 생성에 성공한 연산을 묶어 strict TypeScript로 컴파일했다. 이전 `41469d0e`에서는 7개가 성공했고 이 커밋에서는 11개가 성공했다. 새로 지원한 연산은 목록·단건의 HEAD와 OPTIONS다. Helpdesk는 두 버전 모두 37개 중 26개가 성공했다. 나머지 11개에서 생성기가 처음 보고한 오류는 날짜·시간 문자열 형식이나 정수 enum이었다. 실패 후 이전 출력도 보존됐다. [생성기](../../api/openapi/typescript/) · [두 앱의 입력 문서](../../api/openapi/consumertest/testdata/client/specs/)

같은 소스에서 Chromium 155.0.8059.12로 설치한 Article SDK 8개 연산과 Helpdesk SDK 9개 연산을 실행했다. Article의 실제 HEAD 6건은 목록·존재하는 행 200, 긴 검색어 400, 없는 페이지·행 404, 비로그인 403을 반환했고 모든 본문이 비어 있었다. 목록 HEAD에서 받은 CSRF 토큰으로 v2 Article을 생성했다. OPTIONS는 목록·존재하지 않는 단건에서 각각 네 개·여섯 개 메서드를 반환했다. 비로그인 응답은 403이었다. 브라우저의 요청 URL·상태를 SDK 결과와 대조했고 SQLite를 다시 열어 행 3개를 확인했다. 두 앱과 외부 생성기의 설치·실행 검증은 95.823초 걸렸다. [외부 소비자](../../examples/article/testdata/browser/typescript_consumer.ts) · [브라우저와 원본 검증](../../scripts/ci/article_browser.py)

Django 6.1·DRF 3.18.0의 모델 권한과 실제 세션으로 같은 메서드 9건을 관측했다. Python 3.12.13·3.13.15·3.14.10의 상태, 빈 HEAD 응답, 세션 CSRF 헤더 유무와 OPTIONS 메서드 목록이 일치했다. 같은 브랜치의 이전 `fcf2d5d8`에서는 네이티브 SQLite·PostgreSQL 17.10에서 메서드·필터 경계 6개씩과 실제 HTTP HEAD의 표현 헤더를 검증했다. 이 SDK 변경의 Hosted 검증은 남아 있다. [DRF 원본](../../api/viewset/testdata/article-methods-drf318.json) · [관측기](../../conformance/runners/django/model_viewset_reference.py)

## A2 외부 생성기와 Go SDK 설치의 main 통합

외부 앱의 생성기와 Go SDK 설치 작업을 [PR #30](https://github.com/progresshans/godj/pull/30)에 통합했다.

커밋 `9b7555e3`, 체크아웃 `6a1e43f4`, 트리 `da58fc3d984b`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 7분 22초, 러너 점유 시간 합은 37시간 31분 27초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46618831163)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474890483) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474003337) · [Chromium](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474057025) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15478646833)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474057025)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15472468924) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474556891)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474057025) · [Article](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15473218737)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 12417바이트의 SHA-256은 `e6f052147ad5e62991b476db3cc7f84b3aa1dd886e22bc73c090cd8ef9939aec`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15473218737)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474890483)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15474890483) · [race](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15472663193) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15471643418)

설치된 CLI가 입력 연산 목록을 출력 파일로 받으면 종료 코드 1을 반환했다. 연산 목록과 정상 생성물의 해시를 다시 대조했다. [설치형 CLI 원본](https://github.com/progresshans/godj/actions/runs/46618831163/artifacts/15473218737)

커밋 `677fae53`, 체크아웃 `677fae53`, 트리 `da58fc3d984b`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 13분 31초, 러너 점유 시간 합은 40시간 53분 58초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46630374441)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 116개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15478194192) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15483185103) · [Chromium](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15479058115) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15486345354)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15479058115)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15479504717) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15480061211)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15479058115) · [Article](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15480205256)

외부 앱에 생성기 tarball을 설치해 Helpdesk와 Article v2의 SDK를 다시 만들었다. 생성기를 개발 의존성에서 정리한 뒤 두 모듈을 로드했다. 생성기 12417바이트의 SHA-256은 `e6f052147ad5e62991b476db3cc7f84b3aa1dd886e22bc73c090cd8ef9939aec`이다. [설치 원본](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15480205256)

Go 소비자는 별도 모듈에서 example.com/godj-openapi-client@v0.0.0을 설치해 7개 프로필로 116개 HTTP·전송 검사를 실행했다. 모듈 체크섬은 h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=이다. [설치와 실행 원본](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15478194192)

세 Linux 모드에서 설치 또는 빌드한 외부 Go 클라이언트가 Article v2 연산 11개를 실제로 호출했다. 서버 요청 16건에서 메서드·경로·CSRF·429를 대조했고, 새 SQLite 연결에서 일괄 생성한 두 행을 읽었다. [normal](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15478194192) · [race](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15480196729) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15478729127)

설치된 CLI가 입력 연산 목록을 출력 파일로 받으면 종료 코드 1을 반환했다. 연산 목록과 정상 생성물의 해시를 다시 대조했다. [설치형 CLI 원본](https://github.com/progresshans/godj/actions/runs/46630374441/artifacts/15480205256)

## 체크아웃 경로와 네이티브 의존성 검증

Darwin/arm64에서 `e5290db0`의 같은 소스를 33자와 116자 경로에서 검사했다. 운영자 1,138개와 시스템 상태 1,026개 파일의 상대 경로 목록과 해시는 두 위치에서 각각 일치했다. 긴 경로에서 `go list` 출력은 169,848바이트와 151,490바이트였다. 기존 128 KiB 캡처는 두 목록을 모두 거절했다. 직전 main `ef6bf1af`에서도 같은 실패를 재현했다.

Go 1.26.5에서 수정 소스 `2eac6c2c`의 긴 체크아웃으로 실제 두 소유자와 경로 파서를 normal·race·CGO=0에서 실행해 모드마다 검사 11개를 확인했다. 짧은 체크아웃에서도 normal이 통과했다. 파서는 파일 한도에 도달해도 같은 파일을 다시 읽을 수 있고, 이후의 잘린 레코드·읽기 오류는 전체 검증을 실패시킨다. 세 임베드 파일의 소유 선언이 빠진 `74187f3b`에 파서 수정만 적용하자 두 소유자가 각각 누락된 세 파일의 이름을 보고했다. [경로 회귀 테스트](../../conformance/internal/sourceaudit/dependencies_test.go) · [운영자](../../conformance/projectoperatorproduct/attestation/dependencies_test.go) · [시스템 상태](../../conformance/systemstate/attestation/dependencies_test.go)

## A2 Article과 Helpdesk API 문서 화면의 main 통합

Article·Helpdesk API 문서 화면 작업을 [PR #29](https://github.com/progresshans/godj/pull/29)에 통합했다.

커밋 `e5290db0`, 체크아웃 `ed03522d`, 트리 `0442bde2e37b`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 8분 9초, 러너 점유 시간 합은 37시간 7분 45초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46594796758)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 113개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462080050) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462088138) · [Chromium](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462025766) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15465645530)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462025766)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15460919716) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462475118)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462025766) · [Article](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15461054576)

Linux 세 모드에서 두 실행 파일의 네이티브 의존성 감사와 HTML·CSS·JavaScript 각각의 변경 감지를 원본으로 확인했다. 모드마다 검사 8개가 통과했다. [normal](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15461352421) · [race](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462536555) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462260538)

커밋 `92c44227`, 체크아웃 `92c44227`, 트리 `0442bde2e37b`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 25분 41초, 러너 점유 시간 합은 41시간 0분 28초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46604429078)

관련 원본 19개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 113개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15465915870) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466718527) · [Chromium](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466225839) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15470504156)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466225839)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15465657954) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15465549567)

Helpdesk 문서가 게시한 연산 37개를 Chromium에서 읽고 카테고리 조회·CSRF 8건과 폼 쓰기 5건을 실제 DB 행과 대조했다. Article 문서와 설치형 클라이언트의 버전·생성 한도도 검증했다. [Helpdesk](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466225839) · [Article](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15465328981)

같은 커밋에서 실패 작업 재실행 2회차의 실제 러너 작업 2개를 확인했다. 유지된 성공 작업은 최초 생산 회차의 원본과 대조했다. 러너 점유 시간에는 앞서 실패한 실행도 포함했다. 첫 회차의 Linux 제품 CGO=0 작업은 GitHub가 setup-go 다운로드를 세 번 시도한 뒤 준비 단계에서 종료됐다. [러너 준비 로그](https://github.com/progresshans/godj/actions/runs/46604429078/job/142493565911) 재실행에서 필수 9개가 통과했다. PostgreSQL이 필요한 3개는 같은 커밋의 실제 DB 원본에서 run/pass를 확인했다. [재실행 원본](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15470313814) · [PostgreSQL 원본](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15467467870)

Linux 세 모드에서 두 실행 파일의 네이티브 의존성 감사와 HTML·CSS·JavaScript 각각의 변경 감지를 원본으로 확인했다. 모드마다 검사 8개가 통과했다. [normal](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466450936) · [race](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466673440) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46604429078/artifacts/15466461107)

## TypeScript 생성기에서 입력 파일 보존

Darwin/arm64의 독립 npm 프로젝트에 설치한 CLI로 검증했다. `17ebb274`에서 출력과 연산 목록을 같은 파일로 지정하자 종료 코드 0과 함께 46바이트 JSON 목록이 24,423바이트 TypeScript 모듈로 바뀌었다. `2c6e76d1`의 CLI는 같은 경로, 입력 또는 출력 쪽 심볼릭 링크, 하드 링크 네 경우를 모두 종료 코드 1로 거절했다. 목록의 바이트와 파일 연결을 확인했다. 다른 출력 파일로 생성하면 목록을 보존하고 수정 전 정상 실행과 같은 모듈을 만들었다.

[PR #29의 Article](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15461054576)과 [Helpdesk 원본](https://github.com/progresshans/godj/actions/runs/46594796758/artifacts/15462025766)에서 실제 OpenAPI 문서를 읽었다. 설치한 수정 CLI는 예제 SDK 두 개를 재생성하고 TypeScript를 컴파일했다. 생성기를 제거한 배포 프로젝트에서도 두 모듈을 불러왔다. Article의 연산 목록과 정상 생성물의 SHA-256을 충돌 거절 후 다시 대조했다. [OpenAPI 입력 회귀 검사](../../api/openapi/typescript/generator.test.mjs) · [설치 CLI의 연산 목록 회귀 검사](../../api/openapi/typescript/verify-generator-package.mjs)

## Article v2의 전체 Go SDK와 외부 앱

Apple Silicon에서 제품 커밋 `60569a3d`, 트리 `97d661a3e6cd`를 Go 1.26.5로 실행했다. 서비스가 게시한 Article v2 문서에는 11개 연산이 있다. 목록 GET만 선택하던 설정을 제거한 뒤 고정 ogen v1.24.0이 일곱 문서의 연산 120개를 모두 생성했다. 생성된 메서드의 operation ID와 HTTP 메서드·경로를 각 문서와 대조했다. 같은 SDK 형식의 파일 크기는 344,267바이트에서 354,188바이트로 증가했다. 외부 앱은 새 모듈 캐시에 `example.com/godj-openapi-client@v0.0.0`을 내려받아 링크했고, 모듈 체크섬은 `h1:CDgFYiPZbOrl/Tb6F4tvN0X4q+Hc09TtMRDggOoHcXQ=`이었다. [고정 생성 입력](../../api/openapi/consumertest/testdata/client/specs/articlev2session.json) · [독립 설치 검증](../../scripts/ci/go_sdk_module.py)

외부 앱의 검사 116개가 통과했다. Article v2 서버가 받은 실제 요청 16건에는 페이지 크기 2로 받은 1·2페이지의 GET, 목록·단건 HEAD와 OPTIONS, CSRF 거절 403, 단건·일괄 생성 201, 상세 조회·PATCH·PUT, 삭제 204와 삭제 뒤 조회 404가 포함됐다. PUT에서 `published`에는 기본값이 적용됐고 생략한 `summary`는 보존됐다. 기존 경로의 Go SDK로 같은 행을 읽었다. 기존 경로에서 계정의 한도를 소진하자 v2의 두 생성 경로 모두 429와 60초의 재시도 헤더를 돌려줬다. SQLite를 새 연결로 열어 기존 세 행과 일괄 생성한 6·7번 행, 각 행의 null·기본값을 대조했다. [외부 앱의 실제 호출](../../api/openapi/consumertest/testdata/client/cmd/consumer/article_version.go) · [서버의 요청 기록과 DB 검사](../../api/openapi/consumertest/article_version_test.go)

같은 커밋과 SDK로 PostgreSQL 17.5에서도 Article 세션의 16건을 실행했다. 로컬 전용 Go overlay가 테스트의 Article 세션 DB 생성·재연결만 PostgreSQL로 연결했다. 서버·모델·마이그레이션과 SDK는 같은 소스를 사용했다. 독립 psql 연결에서 전체 다섯 행과 두 새 행의 제목·불리언·summary·slug를 읽었다. 두 DB 실행의 v2 요청·저장 행 원본 SHA-256은 `cd4f05daae96a8126fe8ee23987ededaa37bd482b1d9cf1f9200c0d597d2fa19`으로 같았다. 초기 판독기(`3479b9d5`)는 첫 페이지 기록을 뺀 요청 15건도 통과시켰다. 현재 판독기는 응답 본문에서 관측한 두 페이지의 번호·크기, 메서드별 성공 횟수와 거절 응답을 대조한다. 한 페이지 누락·중복, 잘못된 자원 ID, 추가 호출, 429·재시도 헤더 누락, 저장값 변경 등 실제 원본을 바꾼 20개 사례를 모두 거절했다. [CI 원본 판독](../../scripts/ci/article_version_evidence.py) · [부정 사례](../../scripts/ci/test_article_version_evidence.py)

같은 Apple Silicon에서 동일한 문서를 고정 ogen 실행 파일로 생성했다. 설정별로 한 번 예열한 후 교대로 11회 측정한 중앙값은 목록 GET 하나가 32.411ms, 전체 11개 연산이 44.159ms였다. 생성된 Go 소스는 62,599바이트에서 292,535바이트가 됐다. Go 컴파일·링크와 Hosted CI 시간은 이 측정 범위에서 제외했다.

이 커밋의 Hosted 검증은 남아 있다. 기존 Linux normal·race·CGO=0 통합 작업이 각각 v2 서버 원본과 외부 소비자 결과를 검사하고, normal이 설치한 모듈과 실행 파일을 함께 검증한다. PostgreSQL의 기존 네이티브 버전 검사는 각 모드의 DB 작업이 담당한다. 위의 PostgreSQL SDK 직접 실행은 Apple Silicon의 로컬 결과다.

## Article을 fetch로 호출

Apple Silicon의 Go 1.26.5에서 제품 커밋 `a39b71d94`로 CLI를 빌드했다. 임시 SQLite에 `godj migrate`로 정의 11개를 적용하고 `createsuperuser`로 첫 계정을 만든 뒤 `runserver`에서 Article을 열었다. Chromium 155.0.8059.12에서 Admin에 로그인하고 README의 JavaScript를 그대로 실행했다. [시작 명령과 예제](../../README.md#sdk-없이-글-쓰고-읽기)

같은 세션에서 v2 OpenAPI는 200을 반환했고 목록 경로에 GET·HEAD·OPTIONS·POST가 있었다. 예제의 세 요청은 목록 HEAD 200, 생성 POST 201, `Location`의 `/api/v2/articles/1/` GET 200이었다. 서버를 종료한 뒤 SQLite를 읽기 전용으로 다시 열어 제목이 `HTTP로 만든 초안`이고 `published`가 거짓인 행 한 건을 확인했다. CSRF 헤더를 생략한 별도 POST는 403 `csrf_rejected`였고 행을 추가하지 않았다. 로그인하지 않은 클라이언트가 v2 문서를 요청했을 때는 403 `not_authenticated`였다.

[PR #55의 제품 커밋](https://github.com/progresshans/godj/commit/c720964f92fe955718df60c090d7db2bddb7764c)에서도 CLI를 새로 빌드했다. 별도 DB와 브라우저 세션에서 templ Admin으로 로그인한 뒤 [동일한 예제](https://github.com/progresshans/godj/blob/9ef1f0186907cd5e1e739358215e6bd98bd01e00/README.md#sdk-없이-글-쓰고-읽기)를 실행했다. 두 서버의 OpenAPI 버전과 메서드, 세 요청의 URL·상태, 로그인 누락과 CSRF 거절 응답, 종료 후 다시 읽은 DB 행이 일치했다.

## A2의 버전 의존성으로 설치한 Go SDK

Apple Silicon의 Go 1.26.5에서 커밋 `2b7f120b`, 트리 `52b401625b42`를 검증했다. 일곱 실제 API 문서와 고정 ogen 생성물을 대조하고, 생성 라이브러리·문서·고정 설정·의존성·라이선스를 담은 344,267바이트의 ZIP을 만들었다. ZIP의 SHA-256은 `72aaaf8e56fca773bf4b16241210c260261f30ca1b8b8faa4680305810152276`이다. 외부 앱은 새 모듈 캐시에서 `example.com/godj-openapi-client@v0.0.0`을 설치했다. Go가 기록한 모듈 체크섬 `h1:kRBn/AAHO4iM2t4D3kTM9p3cfNzbbrA+y+EHoStX1Uk=`이 소스와 일치했다. 이 버전은 로컬 프록시에서 사용했다. [배포 모듈의 출처](../../api/openapi/consumertest/testdata/client/NOTICE.md) · [설치와 검증](../../scripts/ci/go_sdk_module.py)

앱의 모듈 선언과 실행 파일의 빌드 정보에서 SDK 버전·체크섬을 대조했다. 설치용 프록시와 모듈 캐시를 정리한 뒤 그 실행 파일로 Article·Helpdesk·Identity·Account의 HTTP 및 전송 검사 113개를 실행하고 부모가 SQLite 행을 대조했다. HTTP 원본의 SHA-256은 `ed2b91bc297957e78154fffb5b64cebecec1ea7b0a6086f3c17231785e57719c`이다. 집중 검증은 54.423초 걸렸다. 같은 커밋의 `CGO_ENABLED=0` 직접 빌드도 47.830초에 같은 113개와 원본 해시를 확인했다. 두 실행 모두 원래 모듈 경로에서 일곱 라이브러리의 빌드 캐시를 재사용했다. [HTTP와 DB 검증](../../api/openapi/consumertest/consumer_test.go) · [실행 목록](../../api/openapi/consumertest/testdata/client-checks.txt)

Git 소스와 ZIP·빌드 정보·HTTP 원본을 독립 대조할 때 다른 트리, 수정한 소스, 라이선스 누락, 의존성 교체, 실행 파일 불일치, 검사 누락·중복을 포함한 12개 부정 대조가 모두 거부됐다. 새 캐시에서 고정 체크섬을 준 실제 `go mod download`는 정상 ZIP을 설치하고 생성 소스 한 파일의 바이트가 달라진 ZIP을 거부했다. 이번 설치 경로의 Linux Hosted 결과와 세 모드의 원격 원본은 후속 통합에서 확인한다.

## A2 생성기를 외부 프로젝트에 설치

Apple Silicon 커밋 `54162dfd`에서 Node 22.12.0/npm 10.9.0과 Node 24.11.1/npm 11.6.2로 생성기를 각각 패키징했다. 두 tarball은 12,290바이트였고 SHA-256은 `073ff272ccf93909462972d6536b5b7ac08ae18f310fccf2bca6ce856834c2e2`로 일치했다. 실제 npm 실행 파일을 외부 프로젝트에 개발 의존성으로 설치했다. 생성기와 타입 판독기, 런타임 소스, 사용 설명과 manifest를 담았다. 이전 `e3a6ff24`에서 검사한 tarball은 개발 검증 파일을 포함해 15,756바이트였다. [설치와 사용법](../../api/openapi/typescript/README.md#외부-typescript-프로젝트에서-사용) · [독립 설치 검사](../../api/openapi/typescript/verify-generator-package.mjs)

Chromium이 사용한 Helpdesk 문서로 아홉 연산을 명령줄에 직접 전달했고 Article v2 문서는 네 연산을 파일로 지정했다. 두 환경 모두 저장된 SDK 소스와 출력 바이트가 일치했다. 존재하지 않는 연산을 지정한 명령은 종료 코드 1을 반환하고 이전 출력을 보존했다. 두 SDK를 strict 타입으로 컴파일한 뒤 `npm prune --omit=dev`로 생성기를 제거했다. 배포 프로젝트에는 jsonc-parser 3.3.1이 남았고 두 ES 모듈의 request 함수를 실제로 로드했다. 독립 설치·생성·배포 확인은 각각 3.819초와 2.906초였다. [검증에 사용한 문서](../../api/openapi/consumertest/testdata/client/specs/) · [잠긴 런타임 설치](../../api/openapi/typescript/packaging.mjs)

같은 커밋에서 Helpdesk와 Article의 실제 Chromium·SQLite 검사도 다시 통과했다. Helpdesk는 문서 37개 연산·객체 범위와 쓰기 13건, 설치한 SDK의 읽기 8건·쓰기 10건을 확인했다. Article은 두 버전이 공유하는 생성 한도 및 재시도 헤더를 확인했다. 도구·브라우저 준비는 기존 Linux 일반 통합 작업을 사용한다. 이 커밋의 Hosted 결과는 아직 없다. [CI 실행 위치](../../.github/workflows/ci.yml)

## A2 Article 경로 버전의 main 통합

Article API 경로 버전 작업을 [PR #28](https://github.com/progresshans/godj/pull/28)에 통합했다.

커밋 `f77b1ab3`, 체크아웃 `317544a2`, 트리 `2c8307f32a47`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 7분 43초, 러너 점유 시간 합은 37시간 9분 31초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46574063281)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 113개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15451883774) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15453711111) · [Chromium](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15452547510) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15455422519)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15452547510)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15452880021) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15452164641)

기존·v1·v2의 페이지와 문서, 경로 역변환, 버전 간 생성 한도를 확인했다. Linux 세 모드 각각에서 경로 등록 검사 2개와 SQLite·PostgreSQL의 버전 상위·하위 테스트 22개가 통과했다. 두 사이트에서 익명 문서 403, v1 생성 201, v2 조회 200, 제한 429와 60초 재시도, 인증 문서 200을 관찰했다. 실제 v2 문서는 외부 Go SDK의 생성 입력과 일치했다. Linux와 Apple Silicon은 고정 DRF에서 세 경로의 페이지와 지원하지 않는 두 버전을 대조했다. [두 사이트와 SDK](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15451883774) · [DB 실행](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15453711111) · [DRF](https://github.com/progresshans/godj/actions/runs/46574063281/artifacts/15451433247)

커밋 `ef6bf1af`, 체크아웃 `ef6bf1af`, 트리 `2c8307f32a47`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 16분 26초, 러너 점유 시간 합은 40시간 53분 18초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46582321183)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 113개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15454604319) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15457159304) · [Chromium](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15456575241) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15459263302)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15456575241)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15456432189) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15455983030)

기존·v1·v2의 페이지와 문서, 경로 역변환, 버전 간 생성 한도를 확인했다. Linux 세 모드 각각에서 경로 등록 검사 2개와 SQLite·PostgreSQL의 버전 상위·하위 테스트 22개가 통과했다. 두 사이트에서 익명 문서 403, v1 생성 201, v2 조회 200, 제한 429와 60초 재시도, 인증 문서 200을 관찰했다. 실제 v2 문서는 외부 Go SDK의 생성 입력과 일치했다. Linux와 Apple Silicon은 고정 DRF에서 세 경로의 페이지와 지원하지 않는 두 버전을 대조했다. [두 사이트와 SDK](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15454604319) · [DB 실행](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15457159304) · [DRF](https://github.com/progresshans/godj/actions/runs/46582321183/artifacts/15456695105)

## Helpdesk 문서 화면과 객체 범위

Apple Silicon 커밋 `8c3ba023`에서 Chromium 155.0.8059.12이 로그인한 Helpdesk의 `/docs/api/`를 열었다. 화면은 `/api/openapi.json`에서 37개 연산을 읽었다. 그 HTTP 응답을 입력으로 독립 TypeScript 패키지를 생성하고 설치했다. 문서 SHA-256은 `c8af881febad645ac12f0534e424a5e4b1c72a4b119f766a579099ab891e47a7`, tarball SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`다. [공개 경로](../../examples/helpdesk/api_documentation.go) · [설치와 브라우저 실행](../../scripts/ci/helpdesk_browser.py)

읽기 DB에서 화면과 일반 API를 통해 HTTP 관측 8건을 대조했다. 선택 카테고리의 레이블 25개가 목록에 있었고 ID 1의 조회는 200이었다. 별도 카테고리의 실제 ID 26을 조회하거나 올바른 CSRF로 수정하면 두 경로에서 404였다. CSRF를 생략한 수정은 403이었다. 다른 쓰기 DB에서 화면이 ID 5를 생성·수정한 뒤 직접 조회로 새 이름을 읽고 삭제했다. 쓰기 관측은 5건이다. 서버 종료 후 새 SQLite 연결로 읽기 DB의 26개 레이블·27개 연결, 쓰기 DB에서 ID 5와 SDK가 삭제한 ID 3의 부재, SDK가 확보한 ID 4와 그 감사 기록을 확인했다. 설치형 SDK의 읽기 8건·쓰기 10건·전송 검사 8건도 통과했다. Helpdesk 브라우저 검증은 56.863초였고 원본 기록 SHA-256은 `2d5d21880ae17ad3e54d8d030b25f437a9c60def5933d8e2519c9c4e74114127`다. [실제 요청](../../examples/helpdesk/testdata/browser/explorer_probe.js) · [네이티브 행과 대조하는 검증기](../../scripts/ci/helpdesk_explorer.py)

고정한 Python 3.14.10·Django 6.1·DRF 3.18.0의 SQLite ORM에서 기존 행 두 개 중 한 행만 보이는 queryset을 사용했다. JSON·HTML 상세의 200/404, 선택 행의 PATCH 200과 외부 행의 PATCH 404, 토큰을 생략한 403을 관측하고 두 행의 최종 이름을 읽었다. 참조 SHA-256은 `61d8a1fec4fceb78c272b276301147346d1a56bdfdb47e7c014bb8b1dfb7614b`다. Go는 SQLite와 PostgreSQL 17.10 양쪽에서 보호된 페이지·문서, 같은 모델의 두 카테고리와 새 연결의 행을 확인했다. Go 이벤트 SHA-256은 `b2927a1b1053d582d830f1f93bf02e591a7caafffffcc61ab9437aad9747db33`다. PostgreSQL 검증은 HTTP 핸들러를 직접 실행했고 Chromium은 SQLite 앱을 사용했다. [DRF 관측기](../../conformance/runners/django/browsable_reference.py) · [관측 원본](../../api/openapi/browse/testdata/object-scope-drf318.json) · [두 DB의 HTTP 검사](../../examples/helpdesk/api_documentation_test.go)

같은 소스에서 Article의 양쪽 계정 양식, v1·v2 페이지, 실제 SDK의 429와 재시도 헤더, 재접속한 SQLite 행도 다시 확인했다. 두 SDK는 런타임 패키지의 레지스트리 메타데이터가 없는 캐시로 설치했다. Article 패키지 SHA-256은 `db01897dc3b87f1b3e5d09726b15ef5d035b85c4ac1146d5ad728a1c6a7bf741`다. 이 브랜치의 Hosted CI와 main 통합은 남아 있다. [Article의 브라우저·DB 검증기](../../scripts/ci/article_browser.py)

## A2의 버전별 문서 화면과 브라우저 클라이언트

제품 커밋 `3b71d79f`, 트리 `343f97cf0c67`를 Apple Silicon·Go 1.26.5에서 실행했다. Chromium 155.0.8059.12의 Article 화면은 로그인한 읽기 계정의 생성 양식을 숨겼으며 정상 CSRF 토큰을 가진 직접 POST도 403이었다. 쓰기 계정은 양식에서 201, 두 계정 모두 토큰 없이 403을 받았다. CPython 3.14.10·Django 6.1·DRF 3.18.0의 직접 실행과 일치했다. 문서의 연산 11개, 생성 응답의 위치와 다음·이전 페이지로 가는 실제 GET 세 건, 데스크톱과 모바일 화면도 확인했다. [고정 DRF 원본](../../api/openapi/browse/testdata/session-forms-drf318.json) · [실제 브라우저와 SQLite](../../examples/article/internal/siteapp/explorer_browser_test.go)

v1 화면이 만든 ID 4를 독립 브라우저 앱에 설치한 v2 TypeScript 클라이언트로 읽었다. 클라이언트가 ID 5를 생성한 뒤 v2의 두 페이지를 조회했다. v2 클라이언트의 일괄 생성, v2 화면의 단건 생성과 v1 화면의 일괄 생성은 모두 429와 `Retry-After: 60`을 받았다. 다시 연 SQLite에 남은 세 행의 ID·제목·수정 상태를 대조했다. 실제 문서로 만든 tarball은 8,571바이트, SHA-256 `db01897dc3b87f1b3e5d09726b15ef5d035b85c4ac1146d5ad728a1c6a7bf741`였다. 브라우저 기록 SHA-256은 `8be703dd4a5fcb338baf9ea07647aeb9a66c0bbe77cbb61c746398416110b3de`다. [설치형 패키지](../../examples/article/browser-client/README.md) · [네이티브 버전 검증](../../examples/article/testdata/browser/version_client_probe.js)

같은 소스에서 OpenAPI·문서 브라우저 테스트와 하위 테스트 177개, 사이트 구성 2개, SQLite·PostgreSQL 17.10 버전 테스트와 하위 테스트 24개가 통과했다. 독립 Go 클라이언트는 113개의 실제 검사를 수행했다. 공유한 패키징 검증기로 기존 Helpdesk의 아홉 연산을 설치해 브라우저 읽기 8개·쓰기 10개와 전송 검사 8개를 확인했다. 양쪽 패키지의 manifest·README·모듈·타입 선언을 tarball과 대조했다. 이 소스의 Hosted Linux·macOS 실행과 main 통합은 아직 미검증이다. [공유 패키지 판독기](../../scripts/ci/browser_client_package.py) · [브라우저 실행 판독기](../../scripts/ci/article_browser.py)

## A2 Article 생성 요청 제한의 main 통합

Article 생성 요청 제한 작업을 [PR #27](https://github.com/progresshans/godj/pull/27)에 통합했다.

커밋 `84c7b9e2`, 체크아웃 `64cb34fe`, 트리 `c0f0e088fed5`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 13분 39초, 러너 점유 시간 합은 37시간 8분 44초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46555460489)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 112개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15442239032) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15444512256) · [Chromium](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15444051144) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15447866057)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15444051144)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15443773183) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15442634533)

요청 제한에 해당하는 Go 검사 3개와 SQLite·PostgreSQL 상위·하위 실행 26개가 Linux normal·race·CGO=0에서 각각 통과했다. 고정 DRF의 요청 10건을 Linux와 Apple Silicon에서 다시 관찰했다. 각 모드의 외부 Go 검사 112개에는 Bearer 단건 생성과 Session 일괄 생성이 같은 한도를 사용하고 429와 재시도 헤더를 돌려주는 흐름이 포함됐다. [DB 실행](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15444512256) · [DRF 관측](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15442634533) · [Go 소비자](https://github.com/progresshans/godj/actions/runs/46555460489/artifacts/15442239032)

커밋 `1ad13760`, 체크아웃 `1ad13760`, 트리 `c0f0e088fed5`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 14분 5초, 러너 점유 시간 합은 41시간 40분 11초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46564926728)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 112개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15448315418) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15449636602) · [Chromium](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15446844681) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15452071267)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15446844681)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15448530642) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15448647046)

요청 제한에 해당하는 Go 검사 3개와 SQLite·PostgreSQL 상위·하위 실행 26개가 Linux normal·race·CGO=0에서 각각 통과했다. 고정 DRF의 요청 10건을 Linux와 Apple Silicon에서 다시 관찰했다. 각 모드의 외부 Go 검사 112개에는 Bearer 단건 생성과 Session 일괄 생성이 같은 한도를 사용하고 429와 재시도 헤더를 돌려주는 흐름이 포함됐다. [DB 실행](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15449636602) · [DRF 관측](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15448647046) · [Go 소비자](https://github.com/progresshans/godj/actions/runs/46564926728/artifacts/15448315418)

## A2의 Article 경로 버전

Apple Silicon과 Go 1.26.5에서 제품 커밋 `222c7f4e`, 트리 `8ed57c751fe6`을 실행했다. 경로·요청 제한·모델 라우터 7개, Article API 56개, 사이트 2개가 통과했다. SQLite와 PostgreSQL 17.10에서 버전과 요청 제한 테스트·하위 테스트 50개가 실제로 시작해 통과했다. v1에서 만든 행을 v2에서 읽고, 남은 한 자리를 놓고 두 버전으로 여덟 요청을 보냈을 때 한 행만 더 저장됨을 확인했다. 두 DB의 Go 이벤트 SHA-256은 `2b8a13d5317dcd6c4e6eaee0065aa81cc98d1770cfa0443a63ce3b0728cb8182`다. [네이티브 DB와 링크](../../examples/article/versioned_api_test.go) · [계정별 동시 실행](../../examples/article/creation_throttle_test.go)

두 사이트가 같은 SQLite 파일을 따로 열고 하나의 Go 프로세스 안에서 같은 한도 함수를 사용했다. 익명 문서 요청 403, 첫 사이트의 생성 201, 둘째 사이트의 조회 200, 일괄 생성 429와 60초 재시도, 인증된 문서 200을 확인했다. 실제 v2 문서의 SHA-256 `d33977bb49688cd27fae1bc0267148384efef4fb4d515a22f776807dbbfcb618`은 독립 Go 클라이언트의 생성 입력과 일치했다. 일곱 프로필을 다시 생성하고 소비자 검사 113개를 실행했다. v2 SDK로 목록 두 페이지를 읽고 행 ID와 CSRF 헤더를 대조했다. [사이트의 HTTP 실행](../../examples/article/internal/siteapp/version_api_test.go) · [독립 소비자](../../api/openapi/consumertest/testdata/client/cmd/consumer/article_version.go) · [원본 판독](../../scripts/ci/article_version_evidence.py)

CPython 3.14.10, Django 6.1, DRF 3.18.0에서 실제 페이지·역방향 링크·두 버전의 쓰기 관측을 재생성했다. 고정 결과 SHA-256 `ebd043d7cdbaf3a913be3d3371170248e4aae5f1061a4ba4d185ec45705e90db`와 바이트 단위로 일치했다. 이 제품 커밋의 Hosted Linux 및 macOS 검사와 브라우저의 버전별 요청은 미검증이다. [DRF 실행 원본](../../examples/article/apiapp/testdata/path-versions-drf318.json) · [DRF 경로 버전](https://www.django-rest-framework.org/api-guide/versioning/)

## A2 모델 라우터의 main 통합

모델 라우터를 [PR #26](https://github.com/progresshans/godj/pull/26)에 통합했다.

커밋 `7352f8ee`, 체크아웃 `b5aa1330`, 트리 `9d5dfde4d4d7`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 8분 57초, 러너 점유 시간 합은 37시간 1분 30초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46534153252)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 111개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15433457140) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15435981304) · [Chromium](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15434890738) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15437591909)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15434890738)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15434915575) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46534153252/artifacts/15433458147)

커밋 `3afc06c5`, 체크아웃 `3afc06c5`, 트리 `9d5dfde4d4d7`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 20분 31초, 러너 점유 시간 합은 40시간 36분 38초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46544457110)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 111개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15438347962) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15438714776) · [Chromium](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15439365762) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15442398163)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15439365762)

모델 라우터·입력·응답 선언 5개와 Article·Helpdesk의 네이티브 DB 실행 38개를 각 Linux 모드에서 확인했다. Linux와 Apple Silicon의 고정 DRF에서 라우터·필터 관측 2개를 대조했다. [Go 실행](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15438733006) · [DRF 원본](https://github.com/progresshans/godj/actions/runs/46544457110/artifacts/15438519033)

## A2의 Article 생성 요청 제한

로컬 커밋 `8c267afa`, 트리 `fef62e026eb9`를 Apple Silicon·Go 1.26.5에서 검증했다. 계정 및 endpoint 검사 3개와 Article API 패키지 검사 55개가 통과했다. 64개 동시 호출은 설정한 7개만 승인했다. 용량 포화와 저장소 오류, 취소, 서로 다른 자격 증명 도메인의 같은 계정 ID도 확인했다. [계정별 한도](../../api/throttle_test.go) · [HTTP admission](../../api/endpoint/throttle_test.go)

CPython 3.14.10, Django 6.1, DRF 3.18.0에서 실제 POST 10개의 상태·재시도 헤더·저장된 행을 관측했다. SQLite와 PostgreSQL 17.10의 Go 앱은 같은 시각에 단건·일괄 생성 요청을 실행해 관측값과 대조했다. 각각 남은 한 자리에서 두 경로로 동시 요청 12개를 보내 한 행만 더 저장되는지 확인했다. 두 DB에서 시작·성공한 테스트와 하위 테스트는 합계 28개다. DRF 원본 SHA-256은 `c494c0cde19b53ba665809f608a9bf39fa9e44ec14e86d01a04c1c7af2ca6775`, Go DB 이벤트는 `7f2c75565be20cba8520e9e6e7dc08ec9edf8291269c6a006b06af669f4efc75`다. [DRF 관측](../../examples/article/apiapp/testdata/creation-throttle-drf318.json) · [네이티브 HTTP·DB 검사](../../examples/article/creation_throttle_test.go) · [DRF 요청 제한](https://www.django-rest-framework.org/api-guide/throttling/)

고정한 ogen 1.24.0으로 여섯 문서의 Go 클라이언트를 다시 생성해 저장된 파일을 대조했다. 독립 모듈의 실제 HTTP 검사 112개가 통과했다. 같은 계정의 Bearer 단건 및 Session 일괄 요청에서 429, `Retry-After: 60`, `Cache-Control: no-store`, JSON 코드 `throttled`를 읽었고 DB 행 수를 대조했다. 소비자 실행 기록의 SHA-256은 `99288f1794beb6e1f5e6142f720daa759f13abda5c3506e5632785a19b859927`다. 이 요청 제한 변경의 Hosted 검증은 대기 중이다. [외부 소비자](../../api/openapi/consumertest/testdata/client/cmd/consumer/article_throttle.go) · [원본 생산 작업](../../api/openapi/consumertest/consumer_test.go)

## A2 브라우저 TypeScript SDK의 main 통합

Helpdesk SDK를 [PR #25](https://github.com/progresshans/godj/pull/25)로 통합했다.

커밋 `b0cdbeea`, 체크아웃 `78a5930c`, 트리 `2d81563e4a1c`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 17분 9초, 러너 점유 시간 합은 37시간 59분 27초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46508230743)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 111개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46508230743/artifacts/15422691952) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46508230743/artifacts/15421944860) · [Chromium](https://github.com/progresshans/godj/actions/runs/46508230743/artifacts/15422357699) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46508230743/artifacts/15426998098)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `aac69ec83b62f8c874da2094f0269bc8825d3ce363ae939c5d9c5baf958eb9e0`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46508230743/artifacts/15422357699)

커밋 `57d75ad2`, 체크아웃 `57d75ad2`, 트리 `2d81563e4a1c`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 13분 13초, 러너 점유 시간 합은 40시간 40분 52초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46521912817)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 111개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46521912817/artifacts/15427788185) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46521912817/artifacts/15430131914) · [Chromium](https://github.com/progresshans/godj/actions/runs/46521912817/artifacts/15428871543) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46521912817/artifacts/15431054395)

Chromium 155.0.8059.12에서 설치한 TypeScript 패키지의 연산 9개, 브라우저 읽기 8개와 쓰기 10개, 전송 검사 8개를 확인했다. 배포 파일의 SHA-256은 `aac69ec83b62f8c874da2094f0269bc8825d3ce363ae939c5d9c5baf958eb9e0`이다. [브라우저 원본](https://github.com/progresshans/godj/actions/runs/46521912817/artifacts/15428871543)

## A2의 모델 API 경로 등록

Apple Silicon의 Go 1.26.5와 SQLite에서 `73fec013`의 라우터 2개, Article HTTP·인증·OpenAPI 16개, Helpdesk 레이블 141개의 Go 테스트·하위 테스트가 모두 시작해 통과했다. 인증 어댑터가 실패하거나 nil handler를 돌려주는 구성, 객체 범위, 조회와 본문 검사의 순서, 확보 명령의 동시 요청과 감사 기록, 부분 수정 및 204 응답을 확인했다. 해당 소스의 Hosted Linux·PostgreSQL 검증은 대기 중이다. [라우터](../../api/viewset/router_test.go) · [Article 인증과 CRUD](../../examples/article/apiapp/apiapp_test.go) · [Helpdesk SQLite](../../examples/helpdesk/app_test.go)

CPython 3.14.10, Django 6.1, DRF 3.18.0의 SQLite 앱에서 `SimpleRouter`, URL reverse, 권한과 14개의 실제 요청 결과를 관측했다. 다섯 경로에서 모델 CRUD 및 컬렉션·단건 업무 action의 메서드를 비교한다. 저장한 JSON의 SHA-256은 `fc14373717772ae4c61177c6e6cc62b188a6f7b2796b92abc2c0d427baa36009`다. [관측기](../../conformance/runners/django/model_viewset_reference.py) · [실제 응답과 DB 행](../../api/viewset/testdata/router-drf318.json)

두 모델의 CRUD를 등록한 `8133667e`에서 Apple Silicon과 Go 1.26.5로 입력 매개변수 2개, 라우터 2개, 응답 헤더 1개, Article API 패키지 55개 검사를 실행했다. SQLite와 PostgreSQL 17.10에서 시작과 성공을 대조한 테스트·하위 테스트는 Article 32개와 Helpdesk 282개다. 두 DB에서 Article의 HEAD가 GET과 같은 길이를 돌려주고, OPTIONS가 실제 허용 메서드를 보고하며, 필터와 페이지 오류가 행을 바꾸지 않는지 확인했다. 고정한 DRF 앱의 11개 쿼리 결과 SHA-256은 `3354250860f7743ddfc1b414ba02b6a3e708e344bfd592b72f6cea26504e7cf8`다. 외부 Go 모듈은 실행 중인 앱들을 호출해 필수 검사 111개를 마쳤다. 실행 기록의 SHA-256은 `9a95959c2b08d9ee033189242a971d6ee09bb7717362b3ea19ed23f58998c09c`다. [DRF 필터 결과](../../api/viewset/testdata/article-filters-drf318.json) · [외부 소비자](../../api/openapi/consumertest/consumer_test.go)

같은 커밋에서 브라우저 검증기는 실행 중인 Helpdesk 문서로 생성한 TypeScript와 저장된 소스의 차이를 발견했다. 클라이언트를 다시 생성한 `44fcd0ac`에서는 Chromium 155.0.8059.12로 읽기 8건, 쓰기 10건을 새 SQLite DB와 실제 세션에서 확인했다. 전송 검사 8건이 통과했고, 다시 연 쓰기 DB에는 확보한 레이블 ID 4가 남고 삭제한 ID 3은 사라졌다. 설치한 패키지 SHA-256은 `07c1d7a8b2bd765f3a553e49cb54b9c694ecaeeb3d828da83c05084b9a774e4e`, 48개 파일 해시를 담은 브라우저 실행 기록은 `57633f886046b5da948d59acfedd7c204e2f58e739f627152047528158a71b73`다. 모델 라우터의 Hosted 결과는 아직 없다. [브라우저 검증기](../../scripts/ci/helpdesk_browser.py) · [실제 HTTP 호출](../../examples/helpdesk/testdata/browser/typescript_consumer.ts)

## A2 브라우저 SDK의 빈 npm 캐시 검증

[PR #25](https://github.com/progresshans/godj/pull/25)의 제출 `c239c939`에서 Linux 일반 통합 작업이 실패했다. Node 22.23.5가 SDK tarball을 만든 뒤 독립 앱에 오프라인 설치할 때 `jsonc-parser`의 레지스트리 메타데이터를 찾지 못했다. 이 실행은 브라우저 검증을 통과하지 못했다. [실패한 작업](https://github.com/progresshans/godj/actions/runs/46505129603/job/142153352215) · [패키징 로그 원본](https://github.com/progresshans/godj/actions/runs/46505129603/artifacts/15419859579)

Apple Silicon에서 Node 22.12.0/npm 10.9.0과 Node 24.11.1/npm 11.6.2 각각 빈 캐시에 잠긴 도구를 준비했다. 두 환경에서 기존 검증기는 같은 오류를 냈다. 수정한 검증기는 SDK 잠금 파일의 런타임 tarball 주소와 무결성 값을 독립 앱의 잠금 파일에 전달했다. npm은 패키지 본문에서 의존성을 찾아 오프라인 설치했고 아홉 연산과 전송 검사 여덟 개를 포함한 독립 번들을 만들었다. 설치한 두 tarball의 SHA-256은 `aac69ec83b62f8c874da2094f0269bc8825d3ce363ae939c5d9c5baf958eb9e0`였다. tarball의 런타임 의존성 선언을 뺀 대조군은 두 환경에서 모두 실행에 실패했다. [패키징 검증기](../../api/openapi/typescript/verify-client.mjs) · [SDK 잠금 파일](../../examples/helpdesk/browser-client/package-lock.json)

## A2 선택적 응답의 main 통합

Helpdesk의 선택적 필드와 네이티브 소비자를 [PR #24](https://github.com/progresshans/godj/pull/24)로 통합했다.

커밋 `97cc4a55`, 체크아웃 `f5c29e01`, 트리 `e768810a084e`의 pr 검사 131개가 통과했다. Linux 124개와 macOS 7개였고, 실제 경과 시간은 1시간 12분 35초, 러너 점유 시간 합은 38시간 41분 40초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46477560809)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 111개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46477560809/artifacts/15406952722) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46477560809/artifacts/15408847278) · [Chromium](https://github.com/progresshans/godj/actions/runs/46477560809/artifacts/15406057950) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46477560809/artifacts/15411507703)

커밋 `5ff58325`, 체크아웃 `5ff58325`, 트리 `e768810a084e`의 full 검사 140개가 통과했다. Linux 124개와 macOS 16개였고, 실제 경과 시간은 1시간 15분 37초, 러너 점유 시간 합은 41시간 18분 14초였다. [원격 실행](https://github.com/progresshans/godj/actions/runs/46490984722)

관련 원본 15개의 출처·해시를 대조했다. 세 Linux 모드에서 외부 Go 소비자 검사 각 111개와 SQLite·PostgreSQL의 레이블 페이지 검사를 확인했다. Linux와 Apple Silicon의 Python 관측, 실제 Chromium 레이블 검사 38개도 통과했다. [Go 소비자](https://github.com/progresshans/godj/actions/runs/46490984722/artifacts/15413425378) · [DB 이벤트](https://github.com/progresshans/godj/actions/runs/46490984722/artifacts/15413659959) · [Chromium](https://github.com/progresshans/godj/actions/runs/46490984722/artifacts/15411228950) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46490984722/artifacts/15419468185)

## A2의 브라우저 클라이언트로 레이블 쓰기

Apple Silicon의 깨끗한 커밋 `168aabd2`에서 CI와 같은 Helpdesk 브라우저 검증기를 실행했다. Go 1.26.5로 fixture를 컴파일하고, 실행 중인 앱의 OpenAPI로 아홉 연산의 ES 모듈·타입 선언을 생성했다. 독립 앱에 설치한 tarball은 11,919바이트였고 SHA-256은 `aac69ec83b62f8c874da2094f0269bc8825d3ce363ae939c5d9c5baf958eb9e0`였다. Node 24.11.1·TypeScript 5.9.3에서 strict 타입 확인과 전송 검사 8개가 통과했다. 생성기 테스트는 실제 loopback HTTP 서버에서 양쪽 int64 경계, 배열의 null, 음의 0이 전송된 원문도 대조했다. [설치와 빌드](../../api/openapi/typescript/verify-client.mjs) · [전송 검사](../../api/openapi/typescript/generator.test.mjs)

Chromium 155.0.8059.12에서 독립 앱의 읽기 8개와 기존 읽기 화면의 237개 검사를 실행했다. 읽기 DB의 스냅샷을 대조하고 서버를 닫은 뒤 새 DB·새 세션에서 쓰기 10개를 확인했다. 잘못된 CSRF와 빈 이름은 403·400이었다. 생성한 ID 3을 PATCH·PUT·삭제하고 다시 조회해 404를 받았다. 확보 명령은 기존 레이블에 200, 새 ID 4에 201을 반환했다. 다시 연 SQLite에는 기존 레이블 두 개와 ID 4만 있었고, 해당 계정·도메인 소유의 add 감사 기록이 한 개였다. [브라우저 호출](../../examples/helpdesk/testdata/browser/typescript_consumer.ts) · [새 DB 연결](../../examples/helpdesk/testdata/browser/client.go)

초기 브라우저 실행에서는 실제 204 응답에도 빈 스트림이 존재해 클라이언트가 성공한 삭제를 오류로 보고했다. 응답 바이트가 0인지 검사하도록 수정하고 두 DB를 새로 만들어 재실행했다. 최종 receipt의 파일 해시 48개, Git 트리 `565de5fd842426184986bcb88fd8b602180a3bfa`, 실제 문서·패키지·번들을 대조했다. receipt SHA-256은 `57f581c0768ca2cf9c507149a51974c1553b499d5326f0af4b0b19d791790a4a`다. Linux Hosted 검증과 이 변경의 main 통합은 대기 중이다. [검증기](../../scripts/ci/helpdesk_browser.py)

## A2의 TypeScript 읽기 클라이언트

Apple Silicon의 Node 24.11.1·npm 11.6.2에서 `1bd1ad89`의 Helpdesk OpenAPI 스냅샷으로 두 읽기 연산을 생성했다. 생성기의 정수 한계 보존, 결정성, 잘못된 문서에서 기존 파일 보존 검사가 통과했다. TypeScript 5.9.3으로 패키지를 컴파일하고 7,846바이트 tarball을 독립 앱에 오프라인 설치했다. 설치한 패키지와 배포 파일의 SHA-256이 일치했고, strict 타입 확인, 브라우저 번들 빌드, 여섯 응답·요청 검사가 통과했다. 응답 검사에는 int64 양 끝, 생략과 null, Decimal의 자릿수·지수 경계, 정규 Duration, 잘린 UTF-8과 취소가 포함된다. [패키지 검증](../../api/openapi/typescript/verify-client.mjs) · [실행한 응답 검사](../../examples/helpdesk/testdata/browser/typescript_wire.mjs)

스냅샷의 SHA-256은 `b62ad88b0696d7325f0797c72a917740f4e2967ee6b7b6243cbeb6cf3375682d`, 설치한 tarball은 `ba567af39df51e637232a82a98f02dcff108727183000a61e5da6be168015eec`다. 실제 Helpdesk 세션·DB로 실행하는 Chromium 검증과 이 변경의 Hosted 결과는 대기 중이다. [브라우저 호출](../../examples/helpdesk/testdata/browser/typescript_probe.js) · [실제 소비자](../../examples/helpdesk/testdata/browser/typescript_consumer.ts)

## A2의 선택적 응답 필드

Apple Silicon에서 구현 커밋 `18ef026f`의 Go 1.26.5 테스트 4개를 실행했다. 생략·명시적 null·빈 값·거짓·정수 경계, 제외한 getter의 미실행, 동시 요청의 독립성과 오류·취소 시 응답 처리를 확인했다. CPython 3.14.10, Django 6.1, DRF 3.18.0에서 관측기를 다시 실행해 저장된 세 응답 원문과 의존성 소스 해시를 대조했다. Go JSON 실행 로그의 SHA-256은 `858999c9a8c174efa6554ef2814dffe2a0fc9dac1210d12c8cb77e1a89ffbbbd`다. [출력 검사](../../api/output/optional_test.go) · [직렬화 경계](../../serializers/filtered_projection_test.go) · [DRF 원본](../../api/output/testdata/field-presence-drf318.json)

## M1의 main 통합 검증

[PR #23](https://github.com/progresshans/godj/pull/23)의 head `9dec8f31`에서 PR 검사 131개가 통과했다. 같은 소스 트리 `9e221bc11403`를 병합한 main 커밋 `1f3445f2`에서는 full 검사 140개가 첫 시도에 모두 통과했다. Linux 124개와 macOS 16개가 실행됐다. 워크플로 생성부터 마지막 작업 종료까지 1시간 13분 31초, 각 작업의 러너 점유 시간 합은 40시간 36분 39초였다. [PR 실행](https://github.com/progresshans/godj/actions/runs/46448027365) · [main full](https://github.com/progresshans/godj/actions/runs/46463259819) · [플랫폼 집계](https://github.com/progresshans/godj/actions/runs/46463259819/artifacts/15405143216)

원본 31개의 실행 출처와 SHA-256을 대조했다. 그중 M1 수용 조건을 담당한 16개에서 16개 환경·담당 작업별로 지정한 테스트의 시작과 성공 601건을 확인했다. Linux amd64·arm64의 SQLite 세 모드와 Apple Silicon 일반 모드, PostgreSQL 세 모드에서 기존 행·키·제약의 변경, 같은 마이그레이션에서 이름 변경 전후의 역사 모델 조회, 실패·재접속·역방향을 확인했다. [SQLite 이벤트](https://github.com/progresshans/godj/actions/runs/46463259819/artifacts/15401978904) · [PostgreSQL과 Django 관측](https://github.com/progresshans/godj/actions/runs/46463259819/artifacts/15400163926) · [독립 관측 비교](https://github.com/progresshans/godj/actions/runs/46463259819/artifacts/15406470709)

SQLite 외부 CLI를 실행한 9개 작업에서 읽기 전용 계획·새 프로세스의 재계산과 재개를 포함해 필수 이름 15개를 확인했다. 작업 로그에 남은 해당 패키지의 성공은 합계 333건, skip은 0건이다. SQLite 작성기와 PostgreSQL CLI에서도 실제 행·이력을 갱신하는 테스트의 시작·성공 원본을 대조했다. [SQLite CLI 작업](https://github.com/progresshans/godj/actions/runs/46463259819/job/142005072491) · [SQLite 작성기 원본](https://github.com/progresshans/godj/actions/runs/46463259819/artifacts/15401250546) · [PostgreSQL CLI 원본](https://github.com/progresshans/godj/actions/runs/46463259819/artifacts/15399663153) · [M1 수용 조건](../../work/0139-authored-migrations.md#수용-결과)

## M1의 이름 변경 전후 역사 모델

Apple Silicon에서 CPython 3.14.10·Django 6.1을 SQLite 3.53.1과 PostgreSQL 17.10에 각각 연결했다. 물리 테이블 이름 변경, 고정 테이블에서의 SQL 갱신, 같은 테이블의 상태 전용 모델 이름 변경을 적용·역적용했다. 두 DB에서 세 방식 각각의 초기 상태, 정방향 실패, 적용, 역방향 실패, 역적용, 재적용을 기록했다. 원래 키, 물리 PK·고유·외래 키, 다른 앱과의 조인 행, 한쪽 구간에서만 실행한 외래 키 읽기가 일치했다. [Django 관측기](../../conformance/runners/django/migration_data_fixture/authored_model_rename.py) · [18개 시점](../../internal/migrationdefaulttest/testdata/authored-rename-django61.json)

로컬 Go 제품에서 SQLite와 CI 이미지의 PostgreSQL 17.10으로 같은 결과를 대조했다. 콜백이 다 끝난 뒤 참조 테이블이 사라지면 전체를 롤백했고, A→B→A에서도 중간의 이름과 행을 읽었다. 다른 앱이 자동 다대다 중간 테이블의 행을 참조하는 경우와 자기참조·명시적 중간 테이블도 두 DB에서 적용·역적용했다. 외부 SQLite CLI에서는 수동 SQL과 상태 전용 변경을 각각 실행했다. 외부 PostgreSQL CLI에서는 양방향 미리보기, 한 테이블 위의 두 이름을 사용한 실제 갱신, 재실행의 무동작과 역적용 뒤의 행·적용 이력·revision을 확인했다. [네이티브 테스트](../../internal/migrationdefaulttest/authored_rename.go) · [관계와 중간 테이블](../../internal/migrationdefaulttest/model_rename.go) · [SQLite CLI](../../conformance/migrationwriterproduct/catalog_checkpoints_unix_test.go) · [PostgreSQL CLI](../../conformance/projectmigratetargetproduct/postgres_unix_test.go)

로컬에서 실행한 관계 보존 경로와 외부 CLI는 다음 커밋에 포함돼 있다. 최신 main 위로 옮긴 각 커밋의 Git 트리를 원본과 대조했다. 이 로컬 실행과 PR·main에서 새로 실행한 결과는 각각의 소스에서 추적한다. [관계 보존 구현](https://github.com/progresshans/godj/commit/66045df5d29df7dfd98d80acdbf2f0219fb0a30d) · [양 DB의 공개 명령](https://github.com/progresshans/godj/commit/54e49981917e923c665b695d7522637851ee6dcf)

## M1의 트랜잭션 중간 스키마 확인

Apple Silicon에서 고정 CPython 3.14.10·Django 6.1을 SQLite 3.53.1과 PostgreSQL 17.10에 연결했다. 수동 DDL 앞뒤의 모델 필드 추가, 같은 트랜잭션의 행 갱신, 정방향·역방향 끝의 실패, 중첩된 분리 연산의 적용·역적용을 실행했다. 두 DB가 기록한 여덟 시점의 열·행·모델 상태가 일치했다. [관측기](../../conformance/runners/django/migration_data_fixture/mixed_state.py) · [관측값](../../internal/migrationdefaulttest/testdata/mixed-state-django61.json)

로컬 Go 제품은 SQLite와 CI 이미지의 PostgreSQL 17.10에서 같은 값을 확인했다. 새 열을 만드는 SQL이 틀렸을 때의 콜백 차단, 중간 취소와 양방향 실패 뒤 recorder·revision 보존, 다시 열린 DB의 열과 행, 지연 외래 키의 정상 커밋과 미충족 시 롤백도 검사했다. 실제 외부 프로젝트 CLI에서 양방향 SQL 출력, 적용·역적용 후 다시 연 SQLite의 열과 행을 확인했다. [제품 소스](https://github.com/progresshans/godj/commit/832775a1f2f903add175887df9f3c668251d5925) · [양 DB 테스트](../../internal/migrationdefaulttest/catalog_phases.go) · [외부 프로젝트 테스트](../../conformance/migrationwriterproduct/catalog_checkpoints_unix_test.go)

[PR #22](https://github.com/progresshans/godj/pull/22)의 제출 `e644fccd`와 병합 커밋 `354f83e9`의 트리는 같다. PR 실행 46411114753에서 Linux 124개와 macOS 7개 작업이 모두 통과했다. 전체 경과 시간은 1시간 18분 17초, 러너 점유 시간 합은 38시간 31분 55초였다. 관련 원본 17개의 출처와 해시, 필수 테스트 실행 78건을 대조했다. [SQLite](https://github.com/progresshans/godj/actions/runs/46411114753/artifacts/15376747860) · [PostgreSQL과 두 Django 관측](https://github.com/progresshans/godj/actions/runs/46411114753/artifacts/15376301008) · [외부 CLI](https://github.com/progresshans/godj/actions/runs/46411114753/artifacts/15375322022) · [main full 실행](https://github.com/progresshans/godj/actions/runs/46423708029)

병합 커밋의 main full 첫 시도에서는 macOS 26 race의 `missing-generated-file`이 2분 후 중단됐다. 같은 검사에 이전 두 main 실행에서는 각각 85.8초·89.46초가 걸렸다. 이번 첫 시도는 중단 전 컴파일 단계를 기록하지 않았다. 재현 원본을 기준으로 세 거부 사례를 각각 필수 관측에 넣고 선언 빌드 준비 진단을 연결했다. [실패 작업](https://github.com/progresshans/godj/actions/runs/46423708029/job/141865231499) · [실패 원본](https://github.com/progresshans/godj/actions/runs/46423708029/artifacts/15384307985) · [같은 커밋의 재실행](https://github.com/progresshans/godj/actions/runs/46423708029/attempts/2)

## M1의 물리 변경과 역사 상태

`SeparateDatabaseAndState`의 기준 결과는 Apple Silicon에서 CPython 3.14.10·Django 6.1·SQLite 3.53.1로 생성했다. 직접 작성한 물리 DDL과 역사 `AddField`가 한 열을 만들고, 후속 데이터 작업이 논리 필드로 실제 행을 갱신했다. 중간 오류·재접속, 적용·역적용·재적용의 열 목록, 모델 필드와 물리 이름, 실제 행을 여섯 시점에서 기록했다. [실제 Django 관측기](../../conformance/runners/django/migration_data_fixture/separate_state.py) · [관측 결과](../../internal/migrationdefaulttest/testdata/separate-state-django61.json)

[제품 커밋 `51e882dd`](https://github.com/progresshans/godj/commit/51e882dd1d915d5ff2ad27b6f3097b69dacad895)의 [Go 제품 소비자](../../internal/migrationdefaulttest/separate_state.go)에서 같은 관측값, 실패 전후의 recorder·revision, 이미 반영한 SQL과 상태 정의의 해시를 검사한다. [외부 프로젝트](../../conformance/migrationwriterproduct/external_project_unix_test.go)에서 양방향 SQL과 독립 CLI 실행을 검사한다. 로컬 SQLite 및 CI와 같은 이미지의 PostgreSQL 17.10에서 실패 후 복원, 물리 모델 생성·역적용, 상태 전용 채택과 DB 전용 FK 의존성을 확인했다. [첫 PostgreSQL race 실행](https://github.com/progresshans/godj/actions/runs/46386295911/job/141737479168)의 열 추가 직후 `SQLSTATE 0A000`을 같은 버전에서 재현했다. 원본 열 목록을 조회하는 공통 도우미가 현재 결과 형식을 다시 읽도록 연결한 뒤 PostgreSQL의 세 시나리오가 통과했다. 별도 CPython 3.14.10·Django 6.1 실행에서도 두 DB의 여섯 시점 결과와 소스 해시가 일치했다. [PR #21](https://github.com/progresshans/godj/pull/21)의 제출 `1229859a`에서 Linux 124개와 macOS 7개가 통과했다. 아카이브 17개의 해시와 필수 실행 63건, 양 DB의 Django 원본을 대조했다. [PR 실행](https://github.com/progresshans/godj/actions/runs/46390144838) · [병합 커밋의 main full 실행](https://github.com/progresshans/godj/actions/runs/46401610801)

병합 커밋 `16718f97`의 main full은 Linux 124개와 macOS 16개가 모두 통과했다. 생성부터 마지막 작업 종료까지 1시간 20분 52초, 작업별 점유 시간의 합은 40시간 44분 21초였다. 관련 파일 18개의 출처·해시와 필수 69건의 실행을 대조했다. [macOS SQLite](https://github.com/progresshans/godj/actions/runs/46401610801/artifacts/15375215385) · [양 DB Django 관측](https://github.com/progresshans/godj/actions/runs/46401610801/artifacts/15372261649) · [플랫폼 집계](https://github.com/progresshans/godj/actions/runs/46401610801/artifacts/15374654051)

## M1의 명시적 SQL

기준 `main@cad77e68`은 PR #1 병합 커밋이다. 이 커밋의 [main push full 실행](https://github.com/progresshans/godj/actions/runs/46349855300)에서 Linux 124개·macOS 16개와 [최종 집계](https://github.com/progresshans/godj/actions/runs/46349855300/job/141645009348)가 통과했다. M1의 새 실행은 이 기준 이후의 제품 소스에서 확인한다.

[RunSQL 제품 소스](https://github.com/progresshans/godj/commit/9bb619c2f2bc9234de9d5f6d04116fc1a77a7a98)에 포함된 [공유 관측값](../../internal/migrationdefaulttest/testdata/run-sql-django61.json)은 macOS ARM64에서 CPython 3.14.10·Django 6.1·SQLite 3.53.1로 실제 생성했다. 기존 행, 두 번째 SQL 실패와 롤백, 재접속 후 적용, 역방향 무동작, 역적용, 비가역 거부의 여섯 상태를 보관한다. Python 관측 원본은 CI에서 SQLite와 PostgreSQL 17.10으로 각각 생성한다. [고정 Django 관측기](../../conformance/runners/django/migration_data_fixture/run_sql.py) · [양 DB 원본 판독기](../../scripts/ci/migration_data_reference.py)

[Go 양 DB 테스트](../../internal/migrationdefaulttest/run_sql.go)는 같은 여섯 결과와 GoDj의 recorder·revision·정의 해시를 읽는다. [외부 프로젝트 테스트](../../conformance/migrationwriterproduct/external_project_unix_test.go)는 공개 `sqlmigrate`의 두 방향 출력과 읽기 전용 동작, 별도 `migrate` 호출 뒤의 물리 테이블을 확인한다. [PR #20](https://github.com/progresshans/godj/pull/20)의 `7270f319`에서 Linux 124개와 macOS 7개가 통과했다. 17개 검증 파일에서 이 기능의 필수 실행 27건과 소스 식별자를 대조했다. [PR 실행](https://github.com/progresshans/godj/actions/runs/46367679494) · [병합 커밋의 main full 실행](https://github.com/progresshans/godj/actions/runs/46377596481)

## a665d0a3 초기 통합 후보와 I1 수용

2026-11-30에 PR #1 제출 `a665d0a3d88e3fc34f88dfd68ad8b1ccb9e10d23`과 base `f8a5e20c0211a81ee7d3ef002f2f34bcbbb6c821`을 대조했다. [full 46149649137, 시도 1](https://github.com/progresshans/godj/actions/runs/46149649137)의 실제 PR checkout은 `f2761fb28824942a65812a5351a5fef3e626c20f`다. 두 부모를 확인했고 제출과 checkout의 Git tree는 `9ef15f4d044911f0278f59842868f9517c18868a`로 같았다. Linux 124개·macOS 16개가 성공했고 실행 생성부터 마지막 job 종료까지 1시간 9분 48초가 걸렸다. [CI result](https://github.com/progresshans/godj/actions/runs/46149649137/job/141011069395)

GitHub에서 제품 원본 19개와 플랫폼·Python 원본 8개를 받아 업로드 ID·SHA-256·작업 ID·회차를 확인했다. 저장소의 `project_reference.verify_all`과 `native_receipts.verify`가 반환한 결과는 게시된 두 집계 JSON과 일치했다. 계약은 `platform-obligations-v5`, 프로필은 `full`이다. CPython 3.14.10의 Django/DRF 의미 관측 311개와 제품 좌표 9개를 포함한다. [제품 비교](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266577571) · [플랫폼 집계](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15267487832)

| 소비자 | 직접 대조한 환경과 결과 |
|---|---|
| 역할 선언과 생성 binding | Linux amd64 일반 모드에서 Schema IR의 역할 검사 6개와 잘못된 선언 23개, 서로 다른 정책의 생성물을 섞은 앱의 컴파일 거부가 통과했다. [IR 이벤트](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266050328) · [생성 앱](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266538047) |
| 첫 계정과 선택 저장소 | SQLite는 Linux amd64·arm64, PostgreSQL 17.10은 Linux amd64에서 각각 일반·race·CGO=0을 실행했다. 아홉 좌표마다 기본 1종·사용자 정의 6종의 첫 계정과 Admin 변경을 자식 출력·부모 해시로 대조했다. 선택 계정 저장소의 필수 항목 2,219개도 좌표별로 통과했다. 권한 회수·revision, reset/login 경합, host 삭제·감사 실패·결과 불명과 재접속을 포함한다. [SQLite 첫 계정](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266440091) · [PostgreSQL 첫 계정](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265496661) · [SQLite 저장소](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265914081) · [PostgreSQL 저장소](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265978462) |
| 채운 DB의 모델 전환 | 같은 아홉 좌표에서 별도 프로세스의 수명 전체, signed key, 두 단계의 원본 변경·응답 유실을 확인했다. 자식마다 상위 검사와 여섯 사례가 각각 한 번 시작·성공했다. 생성 앱은 대응표·이전 세션 퇴역·감사·host FK/중간 행을 재접속 뒤 읽는다. 일반 모드 양 DB에서 같은 key·principal·hash를 재사용한 다른 모델·세대의 reset 거부도 대조했다. [SQLite ARM64 race](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266873227) · [PostgreSQL race](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266560623) · [reset 원본](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266347512) |
| 새 앱과 독립 기준 | Linux amd64 일반 모드에서 공개 CLI로 만든 User·Member·필수 문서 Member를 양 DB로 기동하고 재시작했다. Chromium 155.0.8059.12, 독립 HTTP·SQL·파일 읽기를 사용한 테스트 24개가 통과했고 필수 목록 15개가 모두 포함됐다. skip은 0개였다. 기본·Member의 권한 회수/복원, 비밀번호 변경·reset·비활성화·삭제와 필수 문서의 한도 거부·게시·교체·보고 실패를 각 소비자에서 확인했다. Django 6.1 계정 관측 9종 × 두 DB의 실제 캡처 18개도 비교 기록의 해시와 일치했다. [브라우저 이벤트](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265661670) · [Django 관측](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265496661) |

macOS 26 Apple Silicon은 세 모드에서 첫 계정 Custom 13개·Default 2개 하위 사례와 생성 앱의 독립 클라이언트·파일·SQLite를 직접 실행했다. macOS 15 Intel 일반 모드는 공개 설치·첫 계정·HTTP·재시작, CGO=0은 생성 runner·서버·명령과 SQLite 저장·재접속을 확인했다. Darwin 양 아키텍처의 Linux 교차 빌드는 컴파일·링크 근거다. Mac의 양 DB 전체 전환·Chromium 전체 흐름은 직접 미검증이다. I1-02·07·08의 과거 플랫폼 대기는 현행 분담 및 위 원본과 대조했다. [ARM64 일반](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15267167130) · [race](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15267167572) · [CGO=0](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15266628359) · [Intel 일반](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265342229) · [Intel CGO=0](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265133957) · [교차 빌드](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265331206)

M1은 기존 [필드 이름 변경](#m1-필드-이름-변경과-역사-데이터-대조)·[역방향 SQL](#m1-역방향-sql-표시)·[모델 삭제](#m1-모델-삭제와-빈-테이블-복원)·[모델 이름 변경](#m1-모델-이름-변경과-관계-보존)의 수용 기록을 사용했다. 이번 대조에서도 양 DB 일반 모드의 모델 이름 변경 후 참조 보존과 삭제 후 빈 테이블 복원 이벤트가 통과했다. [SQLite](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265914081) · [PostgreSQL](https://github.com/progresshans/godj/actions/runs/46149649137/artifacts/15265978462)

[I1 요구별 판정](../../work/0138-custom-account-lifecycle.md#요구와-실제-소비자)은 이 제품 소스에 적용한다. 같은 트리의 별도 PR에서도 일반·공용 Unix 프로필이 각각 성공했다. [일반 PR 46155714676, 시도 1](https://github.com/progresshans/godj/actions/runs/46155714676) · [공용 Unix 46162496036, 시도 1](https://github.com/progresshans/godj/actions/runs/46162496036)

## Python 3.14.10 기준 이전

검토 당시 Mac race 작업의 정상 platform.json은 이전·새 판독기가 모두 통과했다. 선택된 PTY 테스트의 새 하위 항목을 run→skip으로 바꾼 복사본은 이전 판독기가 받아들였고 새 판독기는 해당 항목 이름을 보고하며 거부했다. [원본 제품 작업](https://github.com/progresshans/godj/actions/runs/46073634327/job/140756222841)

같은 macOS 26에서 기존 Python 3.14.3·uv 0.10.12·고정 oracle 재생도 먼저 통과했다. [이전 환경 대조](https://github.com/progresshans/godj/actions/runs/46117519386/job/140894585759)

제출 `ebc0857f`의 원격 이전 작업에서 macOS 26.7.2 ARM64와 Ubuntu 24.04 x64에 uv 0.13.6의 표준 CPython 3.14.10을 설치했다. 두 배포에서 SQLite 3.53.1과 source ID `2026-05-05 10:34:17 c88b22011a54b4f6fbd149e9f8e4de77658ce58143a1af0e3785e4e6475127e9`를 관측했다. Django 6.1, DRF 3.18.0, asgiref 3.12.1, sqlparse 0.5.5, psycopg 3.3.6, Pillow 12.3.0을 유지했다. 네 프로젝트에서 실제 frozen 설치를 확인했고, 두 호스트의 각 잠금 파일은 바이트 단위로 같았다. [Linux 환경과 잠금](https://github.com/progresshans/godj/actions/runs/46117519430/artifacts/15252057604) · [Darwin 환경과 후보 원본](https://github.com/progresshans/godj/actions/runs/46117519430/artifacts/15252302632)

기존 `1ef2a940`의 봉인된 profile·oracle·manifest를 대조했다. 새 Mac에서 Django 24개·DRF 3개 oracle를 별도 디렉터리에 생성하고 다시 `--check`로 확인했다. 두 호스트의 311개 의미 관측은 1,083,882바이트이고 SHA-256은 `b0189a057b16e3f0e2a6dcdf050382412ed383a63724dac1acb472d9b5731a21`이다. 계약 ID·순서·phase·status·결과·오류·DB 상태·metrics는 기존 관측과 같았다. 승격한 현재 관측과 합성 baseline은 환경 및 잠금 envelope만 바뀌었다. annotation의 과거 observer와 fixture, Django 원본 출처와 기존 실행 기록은 당시의 해시를 사용한다. [이전 실행](https://github.com/progresshans/godj/actions/runs/46117519430)

## PR 1 full CI 후속 최적화

같은 PR의 자동 full 실행을 제출 head·실제 checkout·트리와 대조했다. 러너 시간은 GitHub job의 시작부터 완료까지를 합산했다. 전체 경과 시간에는 대기가 포함된다.

| 실행 | head / checkout / tree | 계약·회차 | 전체 경과 | Linux 합계 | macOS 합계 |
|---|---|---|---:|---:|---:|
| [검토 기준](https://github.com/progresshans/godj/actions/runs/45780889275) | `8452e9d4 / 5d0b541a / c8e85356` | v2 · 1 | 1:36:32 | 36:35:37 | 5:29:51 |
| [관찰 CLI·Darwin 빌드 캐시](https://github.com/progresshans/godj/actions/runs/46027695666) | `346853c6 / c2bd93b1 / 30013cf0` | v2 · 1 | 1:36:33 | 36:48:23 | 5:24:00 |
| [PostgreSQL 검사·캡처 분리](https://github.com/progresshans/godj/actions/runs/46041421514) | `803b5f66 / 6ca803b0 / e64296ec` | v3 · 1 | 1:31:31 | 35:40:52 | 5:37:01 |
| [모드별 첫 재배치·캐시 첫 저장](https://github.com/progresshans/godj/actions/runs/46053077506) | `2557f3cf / fc589c28 / fcd8de58` | v3 · 1 | 1:31:10 | 35:35:43 | 5:13:46 |
| [네이티브 분담·SQLite 동시 실행](https://github.com/progresshans/godj/actions/runs/46063926120) | `34deae1c / 58810574 / 589ceec0` | v4 · 1 · 실패 | 1:27:25 | 34:53:08 | 3:23:27 |

검토 기준과 관찰 CLI 변경은 각각 Linux 125개·macOS 16개 작업이 통과했다. 관찰 CLI 변경에서 마지막 Linux ARM64 race runtime은 준비 가능 시점부터 45분 8초 기다렸고, 50분 24초 실행됐다. 제품 원본 19개와 독립 플랫폼 원본 6개는 성공 job·실행 회차·archive ID·SHA-256을 다시 대조했다. [최종 집계](https://github.com/progresshans/godj/actions/runs/46027695666/job/140648817947) · [ARM64 runtime](https://github.com/progresshans/godj/actions/runs/46027695666/job/140603307823)

Apple Silicon 세 모드에서 FirstAccount 사용자 정의 fixture별로 관찰 CLI를 한 번 빌드하고 관찰 프로세스를 40회, 공개 명령을 14회 실행했다. 기본 fixture는 각각 1·6·2회다. 여섯 root의 합계는 1,111.37초에서 1,022.92초로 줄었다. 일반 모드 사용자 정의 root는 227.22→174.49초, 기본 root는 67.73→69.48초였다. CGO=0에서는 두 root 모두 늘었다. 로컬 ARM64 일반 모드의 기본 시나리오 두 개에서는 관찰 명령 준비 합이 6.275→3.374초, 실제 관찰 실행 합이 0.836→0.560초였다. [플랫폼 원본 선택](https://github.com/progresshans/godj/actions/runs/46027695666/artifacts/15220400773)

Darwin cross-compile의 첫 대상 캐시는 비어 있었다. 280개 패키지를 대상별로 다시 검사했다. amd64 빌드·링크 검증은 310.2·432.1초, arm64는 312.9·438.3초였다. 캐시 2.34GB의 저장에 38초가 들었다. [빌드·전송 로그](https://github.com/progresshans/godj/actions/runs/46027695666/job/140603305565)

다음 제출 `803b5f66`에서 같은 2.34GB를 복원하는 데 72초가 걸렸다. 두 대상의 280개 패키지에 대한 검사 단계는 1,494→203초, 설정·전송·업로드를 포함한 작업은 1,565→310초였다. amd64 빌드·링크 검증은 23.4·78.2초, arm64는 20.8·79.0초였다. 이 실행은 기존 캐시를 다시 저장하지 않았다. [캐시 복원과 실제 링크](https://github.com/progresshans/godj/actions/runs/46041421514/job/140649909688)

PostgreSQL 37개 작업이 통과했다. normal/core와 normal/operator-target의 성공 회차·job ID·업로드 직후 archive ID·SHA-256과 두 원본의 내부 provenance를 재확인했다. 두 번째 증거가 준비된 뒤 1초 만에 참조 작업이 생성됐고 러너 대기는 16분 24초였다. 실제 conformance 시작은 마지막 PostgreSQL 작업 완료보다 10분 1초 빨랐다. [시스템 상태 원본](https://github.com/progresshans/godj/actions/runs/46041421514/artifacts/15220874937) · [운영자 원본](https://github.com/progresshans/godj/actions/runs/46041421514/artifacts/15221525609) · [소비 작업](https://github.com/progresshans/godj/actions/runs/46041421514/job/140661916393)

이 소스의 full에서 Linux 125개·macOS 16개의 작업이 모두 성공했다. Linux 두 아키텍처의 세 모드마다 전체 생성 소비자 root 134개와 필수 항목 432개, 이관된 SQLite 56개의 실행을 원본에서 대조했다. [최종 집계](https://github.com/progresshans/godj/actions/runs/46041421514/job/140687977521) · [독립 제품 비교](https://github.com/progresshans/godj/actions/runs/46041421514/artifacts/15224963058)

각 모드의 PostgreSQL 계정 작업 5개에서 13개 part·19개 root·133개 필수 항목을 확인했다. 이관 전 189개 중 56개는 동일한 독립 fixture의 SQLite 경로였고, PostgreSQL counterpart 56개는 모두 실행됐다. 별도로 준비한 생성 바이너리 세 개의 실제 계정 시나리오 프로세스는 PostgreSQL 11회였으며 각 바이너리·PID·모드를 대조했다. [DB별 대응 목록](../../scripts/ci/account-database-owners.txt)

생성 계정 fixture 세 개의 프로그램 내부 계측을 합산하면 PostgreSQL race에서 준비는 1,072.792→1,061.816초, 시나리오 본문은 1,938.710→952.758초였다. 일반·CGO=0 본문은 각각 387.204→329.601초, 390.362→329.577초였다. 이 두 모드의 준비 시간은 각각 32.055초, 60.261초 늘었다. 준비는 생성 바이너리를 만드는 시간이고 본문은 DB별 자식 프로세스의 경과 시간이다. [변경 전 실행](https://github.com/progresshans/godj/actions/runs/46027695666) · [변경 후 실행](https://github.com/progresshans/godj/actions/runs/46041421514)

| 모드 | 기존 배치 실측 `803b5f66` | 첫 재배치 예측 | 첫 재배치 실측 `2557f3cf` | 두 실행의 비용을 최종 배치에 대입한 값 |
|---|---:|---:|---:|---:|
| 일반 | 13분 12초 | 12분 42초 | 12분 08초 | 12분 42초 / 12분 08초 |
| race | 37분 32초 | 29분 00초 | 37분 33초 | 29분 19초 / 30분 47초 |
| CGO=0 | 14분 59초 | 13분 04초 | 15분 43초 | 13분 08초 / 12분 29초 |

값은 모드별로 가장 긴 작업의 part 실행 합이다. 첫 재배치는 직전 실행의 시간만으로 계획했다. 다음 실행의 race 작업 하나에서 target-references·profiles·transition-through 세 구간이 각각 760→1,034초, 588→784초, 323→435초로 늘었다. 최종 배치는 각 구간에 대해 두 번째까지 관측한 값 중 긴 쪽을 사용한다. 마지막 열은 두 실행의 실제 시간을 각각 고정한 시뮬레이션이다. 각 모드의 13개 part 배정이 정확히 한 번이고 작업당 최대 세 개임을 대조했다. 새 part의 가중치는 해당 모드 측정값의 중간값이다. [실제 race 작업](https://github.com/progresshans/godj/actions/runs/46053077506/job/140689022463) · [PostgreSQL 배정 코드](../../scripts/ci/postgres_shards.py)

Linux/x64 race의 기존 21개 생성 소비자 part 중 같은 세 part를 처리한 작업이 `803b5f66`에서 46분 52초, `2557f3cf`에서 47분 42초를 기록했다. 각 값은 세 part의 step 합이다. 앞선 제출에서 등록 root가 133개에서 134개로 바뀌자 일반 소비자 그룹 다섯 개는 각 그룹의 기존 root 하나씩만 같은 위치에 남았다. 이에 전용 root는 이름별 실측을 사용하고 일반 그룹에는 공통 가중치를 적용했다. 네 full 실행의 part 시간을 해당 실행의 중간값으로 정규화했다.

이 가중치로 기존 일곱 러너에 재배치한 계산에서 위 두 실행의 최장 합은 각각 40분 47초·39분 34초였다. 검토 기준 `8452e9d4` 비용에 대입하면 7초 늘어난다. 각 모드·프로필에서 원래 part의 테스트 집합·환경·제한을 대조했다. 배치 계산에는 기존 step 시간을 사용하고 러너 대기는 원격 실행에서 별도로 측정한다. [첫 실행 원본](https://github.com/progresshans/godj/actions/runs/46041421514/job/140649911583) · [반복 실행 원본](https://github.com/progresshans/godj/actions/runs/46053077506/job/140689023043)

공통 Go runner 이관 전 `346853c6`의 Linux/arm64와 Darwin/arm64 원본을 모드별로 대조했다. 세 모드 각각에서 같은 159개 root와 405개 root·child 통과 항목을 확인했다. Go 소스·테스트·embed 파일 선택이 갈리면 해당 Mac 작업이 직접 실행하도록 했다. 같은 파일에서 호스트별 동작이 달라질 가능성은 [현재 검증 범위](../TESTING.md#원격-ci-실행-범위)에 기록했다. [Linux race 원본](https://github.com/progresshans/godj/actions/runs/46027695666/artifacts/15215117854) · [Darwin race 원본](https://github.com/progresshans/godj/actions/runs/46027695666/artifacts/15216197862)

Linux SQLite credential race는 첫 단계 case 191개를 등록하고, DB를 쓰는 시나리오는 각 fixture에서 독립 DB를 연다. 기존 두 full에서 job 시작부터 SQLite 패키지 본문 시작까지 x64는 382·255초, ARM64는 228·222초였다. 새 러너마다 이 준비를 반복한다고 가정하면 두 아키텍처에 2개씩 추가하는 안은 약 16~20 runner분, 3개씩 추가하는 안은 약 24~30 runner분이 더 든다. 이 값은 배치 비교 추정이다. 구현은 기존 runtime 작업 안에서 세 묶음을 실행해 컴파일과 환경 준비를 공유한다. [x64 원본](https://github.com/progresshans/godj/actions/runs/46027695666/job/140603307872) · [ARM64 원본](https://github.com/progresshans/godj/actions/runs/46027695666/job/140603307823)

모듈 저장소와 Go 빌드 객체를 별도로 저장한 두 시범 작업의 첫 실행을 비교했다. 반복 소스 커밋은 같은 도구·잠금 파일·작업 종류의 캐시를 복원한다. 아래 실행은 각 전용 키가 비어 있던 경우다. [같은 소스 최종 집계](https://github.com/progresshans/godj/actions/runs/46053077506/job/140723700032)

| 작업 | 기존 공유 캐시 작업 전체 | 전용 캐시 첫 작업 전체 | 모듈 / 빌드 저장량 | 저장 시간 |
|---|---:|---:|---:|---:|
| [Linux ARM64 계정 race](https://github.com/progresshans/godj/actions/runs/46053077506/job/140689022898) | 32분 26초 | 33분 54초 | 125.5 / 600.8 MB | 17초 |
| [Apple Silicon 일반 runtime](https://github.com/progresshans/godj/actions/runs/46053077506/job/140689022989) | 17분 07초 | 20분 25초 | 125.9 / 776.9 MB | 33초 |

`34deae1c`의 같은 두 작업은 모듈과 빌드 객체를 복원했다. Linux ARM64는 복원 3초·18초, 실행 준비 4초, 검사 본문 970초, 전체 16분 52초였다. Apple Silicon은 복원 6초·23초, 실행 준비 5초, 본문 296초, 전체 6분 2초였다. 두 작업 모두 캐시 재업로드가 없었다. Linux 전체는 기존 공유 캐시보다 15분 34초, Mac 전체는 11분 5초 짧았다. [Linux ARM64](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724667477) · [Apple Silicon](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724667423)

이 실행의 PostgreSQL 계정 작업 15개에서 각 모드의 13개 part가 통과했다. 가장 긴 작업의 part 시간 합은 일반 1,061초, race 1,477초, CGO=0 1,006초였다. 직전 실행은 각각 728초, 2,253초, 943초였다. 이번에 관측한 part 시간을 고정해 직전 배치에 대입하면 1,061·1,725·948초다. 마지막 세 값은 재배치 추정이며, 특히 CGO=0의 개선은 확인되지 않았다. [실행별 작업과 단계](https://github.com/progresshans/godj/actions/runs/46063926120)

같은 제출에서 Linux와 Darwin의 Python 원본은 동일한 409개 case를 발견했다. Linux는 405개를 통과했고 고정 환경 전용 4개를 skip했다. Darwin exact는 이 4개를 포함한 166개를 실행해 전부 통과했다. 공통 243개는 Linux에서 실행됐다. Python 본문은 `2557f3cf`에서 1,018.976초, 이번 실행에서 577.409초였다. 고정 oracle도 별도로 재생했다. [Darwin exact](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724665470)

Linux race의 SQLite credential 원본 두 개에서 case 191개·필수 run/pass 항목 2,219개와 60·63·68개 묶음의 합집합을 대조했다. 직전 실행 대비 x64 root는 1,603.79→764.71초, ARM64 root는 2,075.72→706.28초였다. 새 실행에서 세 묶음의 실측 경과는 x64 764.7·710.2·680.6초, ARM64 688.3·663.5·706.3초다. 각 묶음은 같은 러너의 같은 바이너리에서 동시에 실행됐다. [x64 runtime](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724667090) · [ARM64 runtime](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724667083)

Linux x64 race에서는 같은 21개 part를 일곱 작업에 배치했다. 가장 긴 작업의 part 시간 합은 직전 47분 42초에서 42분 51초로 줄었다. [최장 작업](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724667340)

중간 제출 전체는 138개 성공, 제품 작업과 최종 집계 실패, 제품 비교 한 개 skip으로 종료됐다. 표의 시간에는 실패한 작업을 포함했다. Apple Silicon race의 외부 CLI 테스트는 `go mod tidy`가 `golang.org/x/tools@v0.49.0` 체크섬을 조회할 때 TLS handshake timeout으로 실패했다. 검증된 모듈 캐시와 접속이 닫힌 체크섬 서버를 사용한 로컬 Darwin ARM64 race에서 실패를 재현했다. 임시 프로젝트를 준비할 때마다 저장소 `go.sum`으로 시작하도록 고치자 같은 조건에서 실제 cross-app 생성·SQLite 이관·재기동 테스트가 통과했다. 임시 체크섬 한 개를 변조한 대조 실험은 원격 실패와 같은 두 번째 준비 단계에서 `checksum mismatch`로 실패했다. [원격 실패 로그](https://github.com/progresshans/godj/actions/runs/46063926120/job/140724665940)

## 플랫폼별 검증 의무

기존 `e8555cf8`의 177개 작업은 첫 시도에 통과했다. macOS 53개 작업의 러너 시간 합계는 36시간 9분 52초, 워크플로 생성부터 최종 집계 완료까지는 7시간 35분 45초다. [기준 실행](https://github.com/progresshans/godj/actions/runs/45674268509)

새 계약은 Linux 여섯 제품 좌표와 전체 관계 분할을 유지한다. 시작 커밋의 Linux 관계 48개 행과 제품 6개 행에 대해 실행 순서·분할·환경·시간 제한을 대조했다. 로컬 Apple Silicon CGO=0에서 실제 생성 SDK·파일 수명·child 모드를 실행했다. Intel용 설치·HTTP·재시작·CGO=0 시나리오는 로컬 ARM64에서도 실행했다. 원격 Intel과 전체 계약의 증거는 해당 PR 커밋의 최종 집계 및 플랫폼 원본에 연결된다. [검증 기준](../TESTING.md#원격-ci-실행-범위) · [PR #1 검사](https://github.com/progresshans/godj/pull/1/checks)

로컬 Apple Silicon의 SQLite에서 계정 fixture 3개의 기존 실행과 바이너리 재사용 실행을 대조했다. 이전 `go test` 호출 11회는 준비 3회와 별개의 자식 PID 11개로 바뀌었다. 분기별 원본에서 같은 388개 root·child 통과 이벤트를 확인했다. 동일 호스트에서 캐시를 채운 뒤 같은 세 root를 다시 실행했다. 이전 자식 시작 전 준비 합은 33.06초, 새 바이너리 세 개의 준비 합은 19.90초였다. 세 root의 총 실행 시간은 118.79초에서 117.10초였다. 두 DB·다른 아키텍처의 결과는 해당 후보의 원격 실행에서 확인한다.

중간 후보 `32080168`에서 Linux의 Darwin 두 아키텍처 교차 컴파일과 Intel의 일반·CGO=0 호환성 작업이 통과했다. 같은 후보의 Linux runtime은 이전 Intel 전수 행렬을 요구한 Go 검증에서 실패했다. 이 실패를 로컬 CGO=0에서 재현한 뒤, 각 Linux 좌표의 runtime·생성 분할과 Apple Silicon·Intel 각 작업의 실행 책임을 따로 확인하도록 수정했다. [교차 컴파일](https://github.com/progresshans/godj/actions/runs/45773363688/job/139751411331) · [Intel 일반](https://github.com/progresshans/godj/actions/runs/45773363688/job/139751411400) · [Intel CGO=0](https://github.com/progresshans/godj/actions/runs/45773363688/job/139751411382) · [Linux CGO=0 실패 기록](https://github.com/progresshans/godj/actions/runs/45773363688/job/139751412721)

## 통합 CI에서 확인한 Mac 실행 제한

`f79ab659`의 #1 전체 계획은 Linux 124개·macOS 53개다. Linux의 두 아키텍처와 세 모드에서 생성 소비자 42개 러너의 원본을 제출 소스와 대조했다. 각 조합이 상위 테스트 131개와 필수 항목 429개를 실행했다. PostgreSQL 계정 러너 15개의 원본에서도 모드마다 13개 묶음·상위 테스트 19개·필수 항목 189개의 실행과 통과를 확인했다. [워크플로 실행](https://github.com/progresshans/godj/actions/runs/45581362600)

Intel Mac race에서 Notes reload는 통과했고, Article은 실제 비밀번호를 포함한 계정 생성 POST가 응답 헤더를 기다리다 5초 제한에 닿았다. 해당 요청에 로그인과 같은 30초 제한을 사용한다. 새 회귀 검사는 세션 쿠키, CSRF 전파, 계정 생성 POST 한 번과 이어지는 일반 요청의 별도 제한을 검증한다. 로컬 Darwin arm64 race에서 이전 5초 정책으로 회귀 검사의 실패를 재현했고 변경한 정책으로 통과했다. [Intel 실행 원본](https://github.com/progresshans/godj/actions/runs/45581362600/artifacts/15008322545)

같은 Intel race의 고정 모듈 검사는 두 번째 버전의 독립 실행 파일 세 개와 서버 기동을 확인하고, 약 39분 19초에 시작한 저장 데이터 조회 중 누적 40분에 닿았다. 고정 버전의 `go install`과 직접 빌드에도 `-trimpath`를 전달한다. 로컬 파일 프록시의 같은 모듈과 별개 모듈 캐시 두 곳으로 시험해 race 빌드 ID가 기존 플래그에서는 달랐고 변경 후 일치함을 확인했다. Intel race의 해당 누적 한도는 50분이며 개별 명령의 제한과 두 방향의 호환성 거부 검사를 유지한다. [고정 모듈 실행 원본](https://github.com/progresshans/godj/actions/runs/45581362600/artifacts/15016058176)

Apple Silicon CGO=0 관계 runtime은 Go 캐시 복원에 성공했다. Go 이벤트 15,316개에서 68개 패키지 중 61개가 종료됐고, SQLite의 계정 변경 회귀를 실행하던 중 Actions의 90분 step 제한에 닿았다. 당시 Go 실패나 테스트 단위 skip은 없었다. 같은 조합이 통과한 과거 원본에서는 SQLite 시작 이후 나머지 검사 종료까지 6분 49초가 더 걸렸다. 이 조합의 전체 step은 135분, 각 Go 패키지는 35분으로 실행한다. [#1 원본](https://github.com/progresshans/godj/actions/runs/45581362600/artifacts/15019837002) · [이전 통과 원본](https://github.com/progresshans/godj/actions/runs/44955313490/artifacts/14742014132)

후속 #1 `c4f202db`에서 Intel race의 Notes 필수 8개·Article 필수 4개와 고정 모듈의 양방향 검사 모두 통과했다. 고정 모듈 단독 실행은 21분 25초였다. Apple Silicon CGO=0은 135분에 다시 중단됐다. 원본의 5,561개 Go 이벤트에서 68개 패키지 중 51개가 종료됐다. 생성 facade 두 패키지 앞에 각각 약 35분·39분의 공백이 있었고, 마지막 완료 뒤 59분 가까이 다음 패키지의 시작이 기록되지 않았다. 두 번의 중단 모두 해당 구간의 Hosted 메모리 사용량은 기록되지 않았다. [Intel reload](https://github.com/progresshans/godj/actions/runs/45611163183/artifacts/15026103872) · [고정 모듈](https://github.com/progresshans/godj/actions/runs/45611163183/artifacts/15027461467) · [CGO=0 원본](https://github.com/progresshans/godj/actions/runs/45611163183/artifacts/15044079377)

로컬 Apple Silicon에서 같은 계정 삭제·연쇄 삭제·인증 fixture의 생성 project 세 개를 CGO=0과 세 CPU로 다시 빌드했다. 컴파일러 하나는 최대 약 2.9GiB RSS를 사용했다. Go 빌드 작업을 세 개까지 허용한 실행은 프로세스 그룹 RSS 표본 최대 4,816MiB, 하나씩 처리한 실행은 2,966MiB였다. 병렬 실행은 36초, 직렬 실행은 47초였다. GitHub의 표준 Apple Silicon 러너는 RAM이 7GB여서 이 runtime에만 `-p=1`을 적용한다. 패키지·필수 하위 테스트·Go vet·캐시·135분 step·35분 패키지 제한은 동일하다. [배정과 실행](../../scripts/ci/relation-product.sh) · [GitHub 러너 사양](https://docs.github.com/en/actions/reference/runners/github-hosted-runners)

실제 3 CPU·7GiB Apple Silicon 러너에서 `a348a052`의 CGO=0 전체 runtime을 한 작업으로 측정했다. 러너는 Go 캐시를 복원하지 않았다. 검사는 18분 18초, 준비와 업로드를 포함한 작업은 21분 13초였다. 68개 패키지와 필수 항목 4,547개가 모두 종료·통과했고, 47,430개 Go 이벤트에 테스트 실패·하위 검사 skip이 없었다. 15초 간격 표본 72개의 Go 도구 RSS 합 최대는 3,088MiB였다. 측정용 workflow와 실제 checkout·tree, 업로드 ID·ZIP SHA-256을 대조했다. [단일 작업](https://github.com/progresshans/godj/actions/runs/45662628850/job/139376237429) · [원본과 메모리 표본](https://github.com/progresshans/godj/actions/runs/45662628850/artifacts/15050667293)

같은 #1의 Apple Silicon normal·race는 기존 병렬 설정으로 각각 146분 1초·99분 51초에 통과했다. 생성 fixture 또는 SQLite가 시작되기 전 Go 이벤트 공백이 normal에서 최대 83분 19초, race에서 최대 22분 7초였다. 전체 계획에서는 Apple Silicon의 세 runtime에 같은 직렬 패키지 배정을 적용한다. 각 모드의 실제 시간과 최종 결과는 #1의 전체 CI에서 확인한다. [normal 원본](https://github.com/progresshans/godj/actions/runs/45611163183/artifacts/15049692057) · [race 원본](https://github.com/progresshans/godj/actions/runs/45611163183/artifacts/15038435999)

## 전체 검사의 러너 공유

`ea1274b6`에서 시작한 #1의 313개 작업은 Linux와 PostgreSQL까지 함께 최적화하기 위해 취소했다. 그 실행의 결과는 취소다. [#1 중간 실행](https://github.com/progresshans/godj/actions/runs/45572633027)

새 전체 계획은 177개 작업이다. Linux는 224개에서 124개로, macOS는 89개에서 53개로 줄었다. 전체 계획에서 Linux 생성 소비자 118묶음은 42개 러너, Mac 생성 소비자 64묶음은 28개 러너를 사용한다. PostgreSQL은 61묶음을 37개 러너에 배정한다. 양 Linux·양 Mac의 세 모드와 전체 플랫폼 실행 조건은 그대로 적용된다. 일반 PR과 공용 Unix 변경의 계획은 각각 135·143개다. [워크플로](../../.github/workflows/ci.yml) · [배정 함수](../../scripts/ci/worker_parts.py)

세 번의 통과한 Linux 실행에서 각 생성 소비자와 PostgreSQL 작업의 준비·본문·종료 시간을 새 배정과 대조했다. 실행 모드, 원래 Go 프로세스의 소유권과 시간 제한이 일치했다. PostgreSQL 필수 항목 5,955개는 각 모드에서 한 번씩 배정된다. 기존 실행 본문 시간을 모두 유지하고 같은 그룹의 가장 긴 준비·종료 시간을 한 번 적용한 추정치는 두 종류의 합계에서 약 58~59 러너분 절감이다. [#15 통합 실행](https://github.com/progresshans/godj/actions/runs/45542535698) · [#17 실행](https://github.com/progresshans/godj/actions/runs/45320508418) · [#15 이전 실행](https://github.com/progresshans/godj/actions/runs/45253620235)

아래의 Mac 소비자 원본 360개에도 새 배정을 적용했다. 관측한 각 조합에서 상위 131개와 필수 목록 429개가 정확히 한 번씩 배정됐고, 각 Go 프로세스의 과거 본문 합계가 해당 패키지 제한 안에 들었다. 여섯 조합을 모두 관측한 두 실행으로 준비·종료만 공유한다고 추산하면 Mac 소비자는 기존 119개 작업 대비 총 2시간 14분~2시간 19분의 러너 시간을 절약한다. GitHub 대기와 실제 캐시 적중을 포함한 전체 경과 시간은 새 실행에서 측정한다. [첫 Mac 실행](https://github.com/progresshans/godj/actions/runs/43659728789) · [두 번째 Mac 실행](https://github.com/progresshans/godj/actions/runs/44955313490)

## macOS 전체 플랫폼의 생성 소비자 재배치

11월 15일 `ad25f5ed`와 11월 21일 `512c17f1`의 macOS 생성 소비자 작업 119개씩을 확인했다. 두 전체 워크플로의 결론은 각각 실패와 취소다. 이 분석에 사용한 238개 소비자 작업에서는 실제 업로드 ID와 ZIP SHA-256, 검토용 checkout과 제출 소스, 바이너리 발견 목록, 상위·하위 항목의 실행과 통과를 대조했다. 각 실행에서 Intel·Apple Silicon의 normal·race·CGO=0 여섯 조합이 각각 상위 테스트 131개를 실행했다. [11월 15일 원본 예시](https://github.com/progresshans/godj/actions/runs/43659728789/artifacts/14143395731) · [11월 21일 원본 예시](https://github.com/progresshans/godj/actions/runs/44955313490/artifacts/14731265006)

11월 15일의 normal 실측에서 양쪽 Mac 중 더 오래 걸린 시간을 기준으로 3분 이상인 테스트의 가중치를 30초 단위로 정했다. 카탈로그 생성·전환은 Apple Silicon normal에서 각각 최대 약 32분·28분이어서 단독 작업을 유지했다. 두 실행의 원본에 새 계획을 적용해 여섯 조합 모두 발견한 상위 테스트와 필수 하위 항목이 정확히 한 작업씩에 배정되는지 확인했다. 여러 테스트를 합친 묶음은 기존 실행시간을 합산했을 때 normal·CGO=0 최대 25분 41초, race 최대 48분 8초였다. 기존 패키지 제한은 각각 35분·70분이다. [실행 계획](../../scripts/ci/relation_shards.py)

후속 실행 두 건의 Intel 소비자 원본 122개에도 같은 배정을 적용했다. 각 모드에서 발견한 상위 검사와 필수 하위 항목의 소유자가 정확히 하나였다. 가장 긴 묶음은 normal 26분 41초, race 52분 48초, CGO=0 22분 35초 이내였다. 이 기록까지 고려해 Intel은 각 모드에 13개의 소비자 작업을 둔다. [첫 후속 원본](https://github.com/progresshans/godj/actions/runs/45024380802/artifacts/14760350708) · [두 번째 후속 원본](https://github.com/progresshans/godj/actions/runs/45041379049/artifacts/14772262328)

생성 소비자 작업은 119개에서 64개, 전체 macOS 작업은 144개에서 89개, 전체 CI는 368개에서 313개로 줄어든다. 11월 21일의 기존 소비자 작업은 합계 32시간 39분 53초였다. 두 과거 실행에서 준비된 작업을 긴 순서로 다섯 러너에 배정해 계산했다. checkout·Go 준비만 공유할 때와 테스트 프로세스 전후의 준비·정리까지 공유할 때를 각각 계산한 결과, 소비자 구간 단축 추정치는 약 10~29분이다. 이 계산에는 다른 워크플로와의 대기 경쟁이나 새 묶음에서 달라질 캐시 적중률이 들어 있지 않다. [이전 전체 실행](https://github.com/progresshans/godj/actions/runs/44955313490)

## Linux ARM64 race 소비자 작업 시간

#14 `9ea9b0a1`와 #15 `3fdd1c99`의 전체 PR CI는 각각 1시간 22분 53초와 1시간 27분 34초에 통과했다. 두 실행에서 마지막으로 끝난 제품 작업은 Linux ARM64 race 관계 검사의 19번 묶음이었다. CI 시작부터 배정까지 53분 39초·58분 12초, 배정 후 종료까지 28분 59초·29분 10초가 걸렸다. [#14 작업](https://github.com/progresshans/godj/actions/runs/45235604044/job/137906482604) · [#15 작업](https://github.com/progresshans/godj/actions/runs/45253620235/job/137972926722)

두 커밋에서 소비자 작업 21개씩의 원본 ZIP을 업로드 작업·SHA-256·checkout 트리와 대조했다. 각 실행에서 바이너리가 발견한 상위 테스트 131개와 필수 항목 429개가 한 작업씩에 배정돼 모두 통과했다. 그중 115개 일반 테스트의 기존 실행시간을 새 배정으로 다시 합산하면, 가장 긴 묶음은 #14 기준 27분 12초에서 20분 57초, #15 기준 27분 27초에서 21분 1초로 줄어든다. 러너 대기·도구 준비 시간은 이 재계산에서 제외했다. [#14 원본 예시](https://github.com/progresshans/godj/actions/runs/45235604044/artifacts/14856505974) · [#15 원본 예시](https://github.com/progresshans/godj/actions/runs/45253620235/artifacts/14863623212)

## M1 모델 이름 변경과 관계 보존

#15의 `17a46f27`에서 SQLite는 모델명을 변경하고 테이블명을 유지한 두 선언을 동시 소유자로 처리해 트랜잭션 시작을 거부했다. 테이블 소유권은 초기 모델과 실제 저장소 변경 순서를 따라 검사하도록 수정했다. 정방향·역방향에 대해 고정 테이블의 이름 변경이 DDL을 만들지 않는 경우와, 기존 소유자가 살아 있을 때 새 모델이 같은 테이블을 요구하는 경우를 필수 회귀 검사에 추가했다. 실제 행·관계·재접속 검증은 이 변경의 원격 CI 대상이다. PostgreSQL 이름 변경 미리보기는 두 방향 모두 표·시퀀스·기본 키 이름을 독립적인 catalog 기대값으로 구성해 세 SQL문 전체를 대조한다. 각 줄에는 정확한 스키마 한 곳만 허용한다. [PostgreSQL 명령 실패](https://github.com/progresshans/godj/actions/runs/45044933931/job/137314909980) · [SQLite 실패](https://github.com/progresshans/godj/actions/runs/45044933931/job/137314915383) · [외부 프로젝트 명령 실패](https://github.com/progresshans/godj/actions/runs/45044933931/job/137314908928)

Django 6.1과 Python 3.14.3의 실제 migration을 실행했다. SQLite 3.50.4와 별도 로컬 PostgreSQL 17.5·psycopg 3.3.6에서 기본 테이블 9개, 고정 테이블 8개 항목이 일치했다. 두 경우 모두 PK·자기 FK·다른 앱의 OneToOne·양 방향에서 참조되는 다대다 행과 링크 키를 대조했다. 명시적 through 모델을 따로 바꿨다가 되돌리고 재접속해 관계와 가중치도 확인했다. 뒤 제약이 실패하면 기존 행과 테이블이 남았고, 기본 테이블의 목적 이름이 이미 사용 중이면 기존 목적 행도 보존됐다. 이름 변경 뒤 추가한 행은 역적용과 재적용 뒤에도 같은 키로 남았다. [Django 비교 앱](../../conformance/runners/django/migration_data_fixture/model_rename.py) · [공통 기준](../../internal/migrationdefaulttest/testdata/model-rename-django61.json) · [고정 소스와 라이선스](../SOURCES.md)

이름 변경 공통 기준 SHA-256은 `87cd4229a94a2c7741fa431d54c9eb07fc89aa5ef0e80f884f206fa36388c0f9`다. 로컬 SQLite 전체 비교기는 기존 역사 관측 15개와 모델 제거 관측 8개도 대조했다. 입력 파일 14개의 해시를 포함한 전체 원본의 SHA-256은 `5fbb7849b55bb6e05771c64be8a5a79edb4dc81d99fc8b30529b5ed127eb8ebb`다. PostgreSQL 17.5에서 어댑터의 실제 catalog 조회문을 실행해 허용된 자기·외부 PK 참조와 대체 고유 키를 참조하는 외부 FK, 의존 뷰를 구분하는 것도 확인했다. [비교기](../../scripts/ci/migration_data_reference.py) · [catalog 조회](../../db/postgres/migration_rename.go)

GoDj의 양 DB 검사는 동일 관측과 함께 자동 중간 모델을 직접 참조하는 외부 행, 삭제된 마지막 키 이후의 sequence, 고정 테이블의 외부 뷰·FK, 저장된 이력과 달라진 정의의 역적용 거부를 확인한다. 공개 명령은 양방향 SQL·실행·역적용을 수행한다. 외부 프로젝트는 기존 순환 FK가 있는 상태에서 `makemigrations`가 추가 변경을 만들지 않는지 확인한 뒤 새 생성 모델로 옛 행을 읽고 저장한다. 이 소스의 Go·고정 PostgreSQL 17.10·전체 원격 CI 수용은 대기 중이다. [양 DB 소비자](../../internal/migrationdefaulttest/model_rename.go) · [생성 프로젝트](../../conformance/migrationwriterproduct/external_project_unix_test.go) · [공개 명령](../../conformance/projectmigratetargetproduct/postgres_unix_test.go)

같은 migration에서 이름 변경 뒤 필수 열을 추가하는 경우도 양 DB 회귀 검사에 넣었다. 빈 원본에서는 적용·역적용 후 열을 실제 조회한다. 행이 있는 원본에서는 DDL 전 오류와 기존 행·관계·이력을 확인한다. PostgreSQL은 같은 물리 테이블에 이미 사용한 열 슬롯과 이후 추가할 열을 함께 계산한다. [양 DB 시나리오](../../internal/migrationdefaulttest/model_rename.go) · [테이블 추적](../../internal/migrationgraph/graph.go)

## M1 모델 삭제와 빈 테이블 복원

#14의 Portable core에서 새 `DeleteModel`을 추가하자 capability 필드 수를 18개로 고정한 검사와 정상적인 정방향 모델 삭제를 위조로 취급한 검사가 실패했다. 기존 capability와 `DeleteModel`의 이름·불리언 타입을 확인하고, PostgreSQL 위조 사례는 삭제 후에도 모델이 남는 불법 선언을 거부하는지 확인한다. 정상 삭제·역적용은 양 DB의 기존 이력 검사에서 행·제약·빈 테이블 복원을 대조한다. 공개 삭제 명령의 SQL은 #13의 검사기로 정확한 스키마·테이블·SQL 전체와 빈 stderr를 확인한다. [PostgreSQL 명령 실패](https://github.com/progresshans/godj/actions/runs/45044927835/job/137294919543) · [Portable core 실패](https://github.com/progresshans/godj/actions/runs/45044927835/job/137294918739) · [역사 모델 검사](../../internal/migrationdefaulttest/delete_model.go)

#14의 `a0d5ef59`에서 제품 테스트의 세 Make target이 공통 실행기로 이동했지만 프로토콜 검사가 이전 shell 명령을 찾아 실패했다. 공개 target이 normal·race·CGO=0을 각각 올바르게 전달하는지 대조한다. 공통 실행기 검사는 실제 인자·package 목록·필수 SQLite 외부 writer와 모델 삭제의 통과, 누락·실패·잘린 이벤트의 거부를 확인한다. [기존 실패](https://github.com/progresshans/godj/actions/runs/45044927835/job/137294924440) · [실행기 검증](../../scripts/ci/test_portable_tests.py)

고정 Django 6.1에서 선언 중간의 모델에 고유 열과 자동 다대다 관계를 만들고, 행을 넣은 뒤 삭제·역적용했다. Python 3.14.3과 SQLite 3.50.4에서 기존 역사 관측 15개와 새 관측 8개가 기대값에 일치했다. 새 관측은 초기 행, 삭제·복원 DDL 순서, 뒤 연산 실패 후 롤백, 재접속 뒤 남은 테이블, 빈 테이블 복원, 재삽입, 고유 제약이다. 원본 JSON의 SHA-256은 `93d85750b76e15fe3c45fc55a9cfb8ebfd5f0ad210740774e6e454bf151352de`다. 별도 로컬 PostgreSQL 17.5와 psycopg 3.3.6에서 같은 8개 관측이 일치했다. 공통 기대값의 SHA-256은 `822b2ea71a7061032ba299040e1b5eaa30bcc2dcb14d834707518ae52d0290b4`다. [Django 비교 앱](../../conformance/runners/django/migration_data_fixture/model_deletion.py) · [관측값](../../internal/migrationdefaulttest/testdata/model-deletion-django61.json) · [고정 소스·라이선스](../SOURCES.md)

GoDj에는 같은 관측값을 사용하는 양 DB 검사와 프로젝트 명령 검사를 추가했다. 관리 밖 FK와 뷰가 삭제를 막는지, 오류 시 행·스키마·기록이 함께 롤백되는지, 재접속 후 저장된 정의를 바꾸면 역적용이 중단되는지를 확인한다. SQLite 공개 명령은 다른 앱의 참조 해제부터 삭제 정의 작성·재실행·SQL 표시·적용·빈 테이블 복원까지 수행한다. PostgreSQL 공개 명령은 지정한 schema의 DDL과 복원 뒤 새 키를 확인한다. 이 소스의 실제 Go 실행 및 고정 PostgreSQL 17.10 비교는 원격 CI 수용 대상이다. [양 DB 검사](../../internal/migrationdefaulttest/delete_model.go) · [SQLite 공개 명령](../../conformance/migrationwriterproduct/external_project_unix_test.go) · [PostgreSQL 공개 명령](../../conformance/projectmigratetargetproduct/postgres_unix_test.go)

MIG-107은 같은 앱에서 모델이 사라지고 다른 모델이 추가되는 경우 자동 삭제를 거부한다. 고정 환경에서 작성기 관측 원본을 재생성하고 모호한 모델 교체 사례의 이름만 바뀐 것을 확인했다. 원본 SHA-256은 `bb92a739263c601a4302b1aa1b2428ff751e6af17dfa1ecfd6a141ea3a623638`다. [작성기 거부 기준](../../conformance/runners/django/migration_writer_decisions.py) · [모델 삭제 계획](../../internal/migrationautodetect/delete_model.go)

로컬 CI 도구 검사 120건과 독립 작성기 결정 검사 5건이 통과했다. 작성기 기준을 재실행하고 체크섬 목록 24개와 원본을 읽는 Go 검사의 고정값을 대조했다. Go 소스 포맷과 내장 프로젝트 소스 구문도 확인했다. SQLite 공개 명령의 원격 검사는 normal·race·CGO0 각각에서 부모 테스트와 삭제·복원 사례의 종료 이벤트를 요구한다. [실행 목록](../../scripts/ci/portable-products-required.txt) · [원격 결과 판독기](../../scripts/ci/portable_tests.py)

## M1 역방향 SQL 표시

#13 `e1a0dff2`의 Linux 명령 작업에서 필수 SQL 출력 검사가 실행되지 않아 결과 집계가 실패했다. SQLite 대상 Go 실행 필터가 기존 테스트 한 개만 선택하고 있었다. 명령 작업은 필수 목록의 최상위 테스트 이름으로 실행 필터를 만들고 전체 하위 이름으로 성공을 검증한다. PostgreSQL operator-target도 동일한 출력 검사와 실제 스키마를 사용하는 역방향 명령을 함께 검증한다. 로컬에서는 실제 workflow 스텝에 테스트용 이벤트를 제공해 세 모드 모두 두 테스트를 선택하고, 필수 성공 이벤트 하나를 빼면 거부하는지 확인했다. [실패 로그](https://github.com/progresshans/godj/actions/runs/45187158796/job/137735795990)

PR #13의 이전 소스 `c7aa202f`에서 PostgreSQL 역방향 SQL이 외부 명령의 공통 비공개 값 검사에서 실패했다. 소스에서 정상 SQL에 필요한 스키마 이름도 모든 출력의 금지 목록에 들어 있었다. 이 사례는 독립적으로 정한 SQL 전체, 성공 종료, 빈 stderr와 한 번의 스키마 한정자를 요구한다. 연결 URL·암호·경로·비밀 표식은 원문에서 계속 검사하고, 파일과 다른 명령의 출력에는 스키마 이름도 허용하지 않는다. 오류 응답과 DB 미접속·사전/사후 상태는 같은 제품 사례에서 검사한다. [기존 PostgreSQL 실패](https://github.com/progresshans/godj/actions/runs/45044922465/job/137277397625)

`godj sqlmigrate APP EXACT_NAME --backwards`는 대상 적용 직후의 역사 상태에서 실행과 같은 역작업을 생성한다. 가역 데이터 함수와 무동작은 위치별 주석을 남긴다. 비가역 작업은 renderer 호출 전에 거부하고 공개 명령은 빈 stdout과 종료 코드 1을 돌려준다. 양 DB 검사에는 혼합 연산, 필드 이름 변경, 자동 중간 테이블의 생성·이름 변경·제거, 실제 SQL 적용 후 남은 행과 테이블을 포함했다. [역사 상태와 renderer](../../migrations/sql.go) · [고정 Django 결과 대조](../../internal/migrationdefaulttest/data_reference.go) · [PostgreSQL 공개 명령](../../conformance/projectmigratetargetproduct/postgres_unix_test.go)

로컬에서 Django 6.1·Python 3.14.3·SQLite 3.50.4 비교 앱의 15개 관측이 저장한 기대값과 일치했다. 백필 역방향에는 비SQL 연산 2개가 있고, 역함수 없는 대상은 `IrreversibleError`로 끝났다. 별도 DB에서 두 열의 역방향 DDL을 직접 실행했다. SQLite 3.50.4와 PostgreSQL 17.5 모두 기존 키 1의 행을 보존하고 삭제했던 키 2 다음에 3을 할당했다. SQL 명령 계약의 고정 원본은 MIG-129의 인자 관측만 바뀌었다. 재생성한 원본의 SHA-256은 `102cac5c85df9c177c32365fad5e959c0ba188f10058bf0c99030baf959d42c3`이며 관련 Python 사례 18개가 통과했다. [명령 계약](../../conformance/contracts/migration-sql-rendering-manifest.json) · [고정 관측](../../internal/migrationdefaulttest/testdata/historical-data-django61.json)

CI 도구의 Python 검사 119개가 통과했다. 고정 Django로 다시 만든 MIG-128·MIG-129 원본에 대해 공통 바이트 고정값 99개, SQL 전용 고정값 3개, 체크섬 목록 24개 및 별도로 잠근 14개 항목을 Python으로 파일과 대조했다. GoDj 쪽은 두 역계획의 SQL 결과까지 15개 관측 전체를 비교한다. Go 실행, PostgreSQL 17.10 실제 제품, 프로젝트 자식 프로세스와 플랫폼별 수용은 제출 소스의 원격 결과가 필요하다. [SQLite 공개 명령](../../conformance/projectmigratetargetproduct/product_unix_test.go) · [양 DB 실행 검사](../../internal/migrationdefaulttest/data.go)

## Runserver 자식 종료 후 퇴역 응답 수신

#16의 Intel macOS Notes 검사는 새 세대의 HTTP 응답을 기다리던 중 감독자가 `project_runtime_control_failed`를 반환했다. 같은 커밋의 재실행에서 Notes 필수 8개가 모두 통과했다. 최초 로그가 식별한 범위는 제어 교환 실패까지다. [최초 실패](https://github.com/progresshans/godj/actions/runs/45306328744/artifacts/14881159952) · [같은 소스 재실행](https://github.com/progresshans/godj/actions/runs/45306328744/artifacts/14885917010)

#17의 `86e6fca2`는 기존 제품 코드에 회귀 검사를 추가했다. 자식이 상속된 Unix 소켓으로 답을 쓰고 정상 종료한 뒤 부모가 읽도록 순서를 고정했다. Linux amd64·arm64와 macOS Apple Silicon에서 완전한 `Retired`에도 부모가 이미 닫힌 연결 오류를 반환했고 후속 세대를 게시하지 못했다. 누락·잘림·다른 메시지도 같은 오류가 났다. 원본 ZIP에서 제출 소스, 업로드 작업, SHA-256과 네 하위 검사의 실제 실패를 대조했다. [Linux amd64](https://github.com/progresshans/godj/actions/runs/45319333592/artifacts/14886743309) · [Linux arm64](https://github.com/progresshans/godj/actions/runs/45319333592/artifacts/14886958749) · [Apple Silicon](https://github.com/progresshans/godj/actions/runs/45319333592/artifacts/14886914275)

부모 소켓은 자식 회수를 알리는 시점부터 제어 교환을 끝내고 감독자가 정리할 때까지 열어 둔다. 회귀 검사는 정상 응답으로만 후속 세대가 활성화되는지, 세 가지 잘못된 응답을 거부하는지, 종료된 자식을 한 번 회수하고 부모 소켓까지 닫는지 확인한다. [프로토콜 수명](../adr/0042-project-linked-runserver-and-article-development-loop.md) · [회귀 검사](../../internal/projectcheck/runserver_publication_unix_test.go)

## 2026-11-23 PR 검증의 macOS 대기와 캐시

#13 `eb4aab7a`에서 Linux amd64 race의 SQLite 패키지가 35분 제한에 도달했다. 계정 저장소 원본에는 성공 1,954개와 시작 1,958개가 남았고 상위 테스트의 성공은 없었다. 앞선 #12의 같은 좌표에서는 2,219개의 시작·성공과 27분 32초의 상위 실행을 확인했다. #12 ARM64에서는 그 상위 실행만 32분 8초였다. 기존 ARM64 방식과 같은 SQLite 전용 45분 제한을 amd64에도 적용하고 두 긴 runtime을 matrix의 맨 앞에 배치했다. 나머지 Go 패키지는 35분을 유지하고, 기존 좌표 수와 필수 하위 검사 전체를 대조한다. [amd64 실패 원본](https://github.com/progresshans/godj/actions/runs/45189080621/artifacts/14831468709) · [amd64 이전 성공](https://github.com/progresshans/godj/actions/runs/45165498699/artifacts/14820355710) · [ARM64 이전 성공](https://github.com/progresshans/godj/actions/runs/45165498699/artifacts/14821725809)

#13 `eb4aab7a`의 PostgreSQL normal 계정 관계 작업은 Go 캐시를 복원한 뒤 `proxy.golang.org`에서 `github.com/google/pprof` ZIP을 읽다가 HTTP/2 스트림이 종료됐다. 테스트와 원본 로그 작성 전의 실패였다. 이 실패 뒤 모듈 준비 작업 여섯 곳이 같은 Make 대상을 사용하고, starter 브라우저도 기존 Go 캐시 키를 사용하도록 했다. 로컬 검사에서 전송 오류 후 성공, 재시도 소진, 체크섬·권한 오류와 중단 신호를 각각 확인했다. [실패한 준비 단계](https://github.com/progresshans/godj/actions/runs/45189080621/job/137742797713) · [재시도 동작 검사](../../scripts/ci/test_download_go_modules.py)

`fc79da34`의 첫 시도는 232개 성공 후 Intel reload가 실패해 비교를 건너뛰었고 최종 집계가 실패했다. 같은 커밋에서 Intel reload만 다시 실행해 9분 13초에 통과했다. 두 번째 시도의 비교기는 GitHub 작업 목록을 한 번에 페이지당 100개씩 조회하다가 종료 코드 1을 반환했다. 수정한 비교기로 같은 실행의 작업 기록 470개에서 기존 생산자 16개와 재실행 생산자 1개의 원래 작업 ID와 archive 영수증을 대조했다. 원본 ZIP 17개를 다운로드해 SHA-256과 내용 봉인을 확인한 뒤, 해당 소스 트리의 Linux·Darwin 8개 좌표에서 Django 관측값과 제품 결과가 일치함을 로컬 비교기로 확인했다. [첫 시도](https://github.com/progresshans/godj/actions/runs/45140609540/attempts/1) · [Intel 재실행](https://github.com/progresshans/godj/actions/runs/45140609540/job/137624029940) · [비교 실패](https://github.com/progresshans/godj/actions/runs/45140609540/job/137628866213)

이 소스에서 PostgreSQL 원본을 기다린 Linux 비교 작업의 마지막 32비트 컴파일·테스트 세 단계는 10분 7초가 걸렸다. 세 단계의 Go 명령·환경을 유지하고 먼저 시작하는 Portable normal core-vet으로 옮겼다. Hosted에서 같은 세 단계의 실제 실행과 전체 경과를 다시 확인한다. [비교 작업](https://github.com/progresshans/godj/actions/runs/45140609540/job/137603637630) · [기존 Portable 작업](https://github.com/progresshans/godj/actions/runs/45140609540/job/137577627005)

#12의 같은 소스 재실행에서 GitHub는 성공한 Intel project check를 새 작업 ID로 복사했다. 두 API 기록은 runner ID, 시작·종료 시각, 15개 단계와 원래 archive ID·체크섬이 같았으며 새 기록의 생성 시각은 작업 종료 후였다. 비교기는 이 경우 실제 생산 작업과 원본 ZIP을 선택하고 runner·시각·결과·단계가 달라지거나 실제 원본이 누락되면 거부하도록 수정했다. [원래 작업](https://github.com/progresshans/godj/actions/runs/45140609540/job/137577626629) · [보존된 작업](https://github.com/progresshans/godj/actions/runs/45140609540/job/137624032544)

#12의 `fc79da34`에서 Intel normal Notes reload 여섯 단계는 통과했지만 마지막 비공개 임시 디렉터리 검사에 `godj-candidate-*` 하나가 남았다. 원본에는 잔여 항목을 만든 프로세스가 기록되지 않았다. 후보 검증과 외부 앱 조회의 Go 명령은 취소할 때 드라이버 PID만 종료했다. 격리된 작업에서 드라이버를 종료하고 디렉터리를 삭제한 뒤 자식에게 쓰기를 허용하면 디렉터리가 다시 생겼고, 소유 프로세스 그룹을 종료하면 생기지 않았다. 두 도구 호출에 같은 그룹 취소를 적용하고 종료 뒤 쓰기를 요구하는 회귀 검사를 추가했다. [Intel reload 실패](https://github.com/progresshans/godj/actions/runs/45140609540/job/137577626752) · [원본 이벤트](https://github.com/progresshans/godj/actions/runs/45140609540/artifacts/14802601506)

#12의 `ad0df1ef`에서 ARM64 race와 CGO=0은 같은 467,948,357바이트 캐시를 복원했으나 작업 40분 제한에 닿았다. 두 ZIP의 Go 이벤트 8개는 맨 앞의 프로세스 그룹 검사와 패키지 완료까지다. 나머지 패키지의 테스트 시작 기록은 없다. 이전 ARM64 CGO=0 전체 관계 작업에도 직전 패키지 완료와 SQLite 시작 사이 34분 19초의 공백이 있었고 SQLite 테스트 자체는 5분 19초였다. 빌드 구간을 패키지별로 확인할 수 있게 실행 경계를 나눴다. [CGO=0 원본](https://github.com/progresshans/godj/actions/runs/45128918106/artifacts/14800960927) · [race 원본](https://github.com/progresshans/godj/actions/runs/45128918106/artifacts/14801391427) · [이전 ARM64 원본](https://github.com/progresshans/godj/actions/runs/44955313490/artifacts/14742014132)

같은 실행에서 비교 작업의 로그 API 호출이 실패했다. 이후 해당 소스·시도의 Python과 프로젝트 생산자 17개 모두에서 사용자 계정으로 원본 업로드 ID와 ZIP SHA-256을 확인했다. 비교기는 고정 업로드 액션의 두 출력을 같은 생산 작업의 다음 단계 이름에서 확인하도록 변경했다. 성공한 생산자·시도와 보관 원본의 ID·digest·내부 체크섬 조건을 유지한다. [비교 작업](https://github.com/progresshans/godj/actions/runs/45128918106/job/137563473527)

PR마다 macOS 관계 작업 125개, 프로젝트 검사·reload·외부 명령 18개, 고정 Darwin 원본 재생 1개를 예약했다. 실행 `43659728789`에서 macOS 작업 시간 합계는 약 45.7시간, 전체 경과는 9시간 19분이었다. 겹친 실행 `44955313490`은 약 47.4 macOS 작업 시간과 17시간 6분의 전체 경과를 기록했다. 두 실행 모두 일부 작업이 실패하거나 취소됐다. [실행 43659728789](https://github.com/progresshans/godj/actions/runs/43659728789) · [실행 44955313490](https://github.com/progresshans/godj/actions/runs/44955313490)

11월 23일 기존 PR #9~#12의 실행 4건을 취소하고 활성 실행 0건을 확인했다. PR #12의 `70800a5f`에서는 취소 전에 Linux 작업 222건이 성공했다. 전체 결과는 취소다. 저장소 API에서 Go 캐시 22개와 uv 캐시 14개, 총 11,959,024,665바이트와 설정 상한 10 GB를 확인했다. Linux amd64의 Portable과 나머지 작업은 서로 다른 의존성 키를 사용했다. [PR #12 기존 실행](https://github.com/progresshans/godj/actions/runs/45110329043) · [새 실행 기준](../TESTING.md#원격-ci-실행-범위)

## M1 필드 이름 변경과 역사 데이터 대조

PR #12의 `af260101` 전체 실행에서 Linux 필수 작업 9개가 실패했다. Portable 세 모드는 재생 검사에 관리 앱 `content`가 빠져 초기 상태에서 멈췄다. Linux 양 아키텍처의 SQLite 세 모드는 필드 이름 변경 SQL을 만드는 단계에서 멈췄다. SQLite 검사가 FK의 이전 이름과 새 이름을 동시에 살아 있는 역참조 소유자로 등록했다. 자동 감지 검사에서 관리 앱을 지정하고, 공유 관계 그래프가 각 연산 경계의 이름 소유권을 검증하도록 수정했다. SQLite 통합 검사는 고정된 DB 열과 명시적 중간 모델을 포함한다. 시작·끝 상태는 모두 정상이어도 중간 연산이 살아 있는 역참조 이름을 사용하면 거부하는 대조군을 추가했다. 이 수정의 수용은 새 제품 커밋의 전체 CI에서 확인한다. [자동 감지 실패](https://github.com/progresshans/godj/actions/runs/45044917190/job/137355473360) · [SQLite 실패](https://github.com/progresshans/godj/actions/runs/45044917190/job/137355477823) · [연산 경계 회귀 검사](../../internal/migrationgraph/graph_test.go)

명시적인 필드 이름 변경을 definition 저장·해시, 역사 모델 복원, 양 DB의 트랜잭션, 정방향 SQL 및 외부 프로젝트 명령에 연결했다. 양 DB에서 다른 앱이 참조하는 기본 키, 명시적 중간 모델의 외래 키, 인덱스·고유 제약, 물리 열을 유지한 필드, 미등록 참조 거부, 후속 제약 실패·롤백과 재접속·역적용을 검사한다. [양 DB 검사](../../internal/migrationdefaulttest/rename.go) · [공개 명령 검사](../../conformance/projectmigratetargetproduct/product_unix_test.go)

Django 6.1·Python 3.14.3·SQLite 3.50.4에서 비교 앱을 실행해 15개 관측과 입력 해시를 확인했다. 로컬 전체 원본의 SHA-256은 `3f966e47c02e38880aff4d0cf660eac6ca51e310744ac9ffcc473463c3a87232`다. 이 원본에서 추출한 기대값을 양 DB에서 다시 얻는 Django 원본과 대조하도록 CI에 연결했다. GoDj의 여섯 migration도 같은 키와 입력을 사용한다. 재접속 후 실제 행·열·제약·이력, 콜백 및 오류, 계획을 비교한다. 13개 관측은 전체 값을, 역방향과 비가역 계획 두 개는 연산 순서와 가역 여부를 대조한다. 두 계획의 역방향 SQL 부분은 후속 구현 대상이다. [독립 기대값](../../internal/migrationdefaulttest/testdata/historical-data-django61.json) · [Go 관측기](../../internal/migrationdefaulttest/data_reference.go) · [원본 대조](../../scripts/ci/migration_data_reference.py)

별도 SQL 재현에서 SQLite 3.50.4의 테이블과 이름 있는 복합 인덱스 rootpage, PostgreSQL 17.5의 인덱스·고유 제약·외래 키·identity sequence OID가 열 이름 변경 전후로 같았다. 양쪽에서 롤백 후 원래 이름, 기존 관계 행, 삭제한 키 3 다음의 새 키 4를 확인했다. PostgreSQL에서는 적용 전 의존성 조회가 실제 FK와 열에 의존하는 뷰를 구별했다. 이 확인은 독립 SQL 실행이다. GoDj 실행기와 PostgreSQL 17.10의 원격 결과는 해당 제품 소스의 CI에서 확인한다.

## M1 역사 모델의 Go 데이터 작업

소스 `87c81113`에서 GoDj에 역사 모델의 키 조회·페이지 읽기·지정 필드 갱신과 버전별 데이터 함수를 연결했다. SQLite·PostgreSQL에 두 사례를 각각 필수 실행으로 등록했다. 첫 사례는 세 번째 입력 오류 전에 같은 연결에서 앞선 두 쓰기를 읽고 재접속 뒤 행·이력·revision을 대조한다. 재시도, 필수·고유 제약, 명시적 무동작, 역함수와 같은 migration의 비가역 중단도 검사한다. 둘째는 한 migration에서 추가한 열의 정·역방향 가시성, 오류·취소·panic 뒤 열과 쓰기의 롤백, 콜백 수명과 선행 정의의 범위를 검사한다. 외부 프로젝트는 공개 `godj migrate`로 같은 행을 두 번 적용해 콜백 재실행 여부를 확인하고, `--plan`의 비가역 인덱스와 실제 종료 코드·DB 보존을 대조한다. 프로젝트 실행기에서는 등록 누락도 검사한다. [공개 명령 검사](../../conformance/projectmigratetargetproduct/product_unix_test.go) · [양 DB 검사](../../internal/migrationdefaulttest/data.go) · [프로젝트 명령 검사](../../examples/article/cmd/projectrunner/main_test.go)

로컬에서 독립 Python 계산으로 함수 키·버전·양방향·모델 루트를 포함한 정의의 이력 SHA-256 `164244875a7b2d6939c034141bb2d0088657e68b1a67da5736626b28a6a0fa67`을 얻었다. 고정 Django의 target-plan 기준을 재생성해 Go 전용 프로토콜 버전과 runner 인자 두 값의 변경을 확인했다. 기준 재실행, 비교 결정 검사 6개, 저장한 원본 체크섬 24개와 PostgreSQL 세 모드의 필수 실행 배정을 확인했다. 이 제품 변경의 Go·양 DB·프로젝트 명령 실행은 원격 검증 대상이다. 비교 앱의 필드 이름 변경까지 포함한 15개 관측에 대한 GoDj 대조는 필드 이름 변경 구현 뒤에 완료한다. [정의 고정값](../../migrations/definition/encode_test.go) · [독립 비교 근거](#m1-준비--과거-모델을-사용한-데이터-변환)

고정 비교기를 다시 실행해 MIG-128의 runner 인자와 버전 두 값만 달라진 것을 확인했다. 재생성한 원본과 체크섬 목록을 읽는 Go 검사의 바이트 고정값도 대조했다. [Go 원본 검사](../../conformance/internal/protocol/artifact_catalog_test.go) · [대상 계획 원본](../../conformance/oracles/django-6.1-sqlite-darwin-arm64/migration-target-plan-oracle.json)

### 데이터 함수의 외부 프로젝트와 Python 비교

PR #11의 `f0518ff7`과 실행 `45041391026`의 checkout `8a9c79fb`는 같은 Git tree `17279a5ab5ebf019a3861c6fba3b3b4950f5ae00`다. SQLite·PostgreSQL 공개 명령은 외부 프로젝트의 역사 행 갱신이 가져오는 공개 `orm` 패키지를 파일 검사에서 거부해 명령 실행 전에 멈췄다. 이 함수는 `orm.Record`와 `query.String`을 사용한다. 해당 프로젝트가 직접 쓰는 공개 패키지 10개를 허용 목록과 대조했다. PostgreSQL 출력 ZIP의 SHA-256은 `d50deaf1f9f7aba5f255ba63b6eccd4b8f29f7564e663d4dda77b724276cf7ce`다. [SQLite 작업 로그](https://github.com/progresshans/godj/actions/runs/45041391026/job/137266535297) · [PostgreSQL 원본](https://github.com/progresshans/godj/actions/runs/45041391026/artifacts/14762385717)

같은 소스의 Python 3.14.3 suite는 409건과 별도 환경 담당 skip 4건을 기록했다. 뒤이어 프로토콜 v2의 전체 해시를 v3 관측과 대조하는 단계가 실패했다. 로그와 다운로드한 ZIP의 SHA-256 `4405e7df6a70e31a8aca3c17e68fe0e3d81b58c3785a0838324f6c4c2985fe69`을 확인했다. 이전 원본에서 종전 SHA-256 `947bdffddf0cdd9c102e37a496346ec3e614e084254b17a0dd1ed7b782801685`를 재구성했다. 로컬 Python 3.14.3·Django 6.1·DRF 3.18.0에서 311개 시나리오의 실제 결과를 개별 원본과 대조했다. v3 결과는 1,082,354바이트, SHA-256 `164cfcdf3a85ef3d186685380ff5c2f7e9749279a2f5c5eb0852103485d00f86`로 실패 로그에 기록된 실제 값과 일치했다. CI는 이 항목별 비교를 사용한다. 누락·타입 변경·중복·원본 훼손 거부도 로컬에서 확인했다. 수정 후 Go 명령과 네 Python 환경의 수용은 원격 실행으로 추적한다. [Python 작업](https://github.com/progresshans/godj/actions/runs/45041391026/job/137266535201) · [원본](https://github.com/progresshans/godj/actions/runs/45041391026/artifacts/14762951235) · [비교 대조군](../../scripts/ci/test_python_semantics.py)

## M1 적용한 migration의 정의 대조

PR #9에 SQLite·PostgreSQL recorder의 형식 2와 실행기의 정의 대조를 추가했다. 새 형식은 nullable 변경과 기본값이 있는 필드 추가·제거의 적용 트랜잭션에 migration별 선행 정의 해시를 저장한다. 일반 이력 조회는 앱·이름을 반환하고, 실행기는 revision으로 보호되는 세션에서 해시까지 읽는다. [실행기](../../migrations/lifecycle.go) · [이력 해시](../../db/internal/migrationhistory/history.go) · [M1 PR](https://github.com/progresshans/godj/pull/9)

양 DB에 새 recorder의 첫 적용, 기존 형식에서의 롤백·재시도, 기록에 해시가 없는 이전 DB의 재접속·역적용, 저장된 해시의 훼손과 선행 정의 변경을 검사하는 필수 사례를 추가했다. 새 후손·무관한 앱을 추가하는 경우와 기존 정의가 사라진 경우도 대조한다. Article 명령 검사는 두 계정 migration의 저장 바이트를 확인하고, 외부 프로젝트는 `migrate --plan`과 `migrate`의 오류 및 DB 보존을 확인한다. 이 제품 소스의 Go·양 DB·명령 실행 결과는 원격 CI에서 확인한다. [공유 DB 검사](../../internal/migrationdefaulttest/history.go) · [SQLite 필수 목록](../../scripts/ci/relation-required.txt) · [PostgreSQL 필수 목록](../../scripts/ci/postgres-core-required.txt)

로컬 SQLite 3.50.4의 트랜잭션에서 이력 열을 추가한 뒤 기존 행의 SQL NULL과 롤백 후 원래 두 열을 확인했다. 이 버전은 빈 BLOB을 `substr`로 자르면 SQL NULL을 반환한다. recorder는 값의 저장 타입과 길이를 먼저 검사해 빈 BLOB과 이전 이력의 NULL을 구별한다. 별도 Python 계산으로 기존 형식, 서로 다른 행에 같은 해시를 붙인 경우, 해시 값을 바꾼 경우의 SHA-256 고정값을 산출했다. CI 도구의 Python 테스트 119개가 로컬에서 통과했다. 각 DB의 필수 사례는 기존 7개와 이력 검사 3개이며 PostgreSQL normal·cgo0·race에서 각 사례의 실행 담당이 하나인지 확인했다. [고정값 검사](../../db/internal/migrationhistory/history_test.go)

제품 소스 `85e4e3ae`의 PR 실행은 동일 트리 `5dc4e7c8`를 검사했다. Portable integration의 normal·cgo0에서 Article의 첫 적용, 두 번째 적용, 빈 계획까지 실행한 다음 마지막 이력 비교가 실패했다. 이 비교는 여전히 모든 해시가 비어 있다고 기대했다. 두 계정 migration의 JSON과 선행 관계로 독립 계산한 SHA-256은 각각 `20709649efac31941b23ac45cb246933ef40b9150c92f7233bcefcb56b49cdec`, `9a64814a89c5562a96ea9f07bfeacb61a92e7d8056d5438a41f6239702edb630`으로 원격이 읽은 값과 같았다. 예제의 기대값에 두 해시를 고정했다. 수정 후 실행은 새 제품 소스에서 확인한다. [normal 실패](https://github.com/progresshans/godj/actions/runs/45028941401/job/137229937954) · [cgo0 실패](https://github.com/progresshans/godj/actions/runs/45028941401/job/137229937923)

수정 소스 `e48343ab`의 원격 checkout `bd9b4705`와 head는 Git tree `1906b93f`가 같았다. Article projectrunner 패키지가 integration normal·cgo0·race에서 모두 통과했다. [normal](https://github.com/progresshans/godj/actions/runs/45031091571/job/137234818344) · [cgo0](https://github.com/progresshans/godj/actions/runs/45031091571/job/137234818387) · [race](https://github.com/progresshans/godj/actions/runs/45031091571/job/137234818274)

같은 소스의 Linux ARM64 normal relation 원본 47,134개 이벤트에서 SQLite 필드·이력 사례 10개가 통과했다. 기존 파일 재시작 검사 세 개가 이력 형식 2를 읽고 형식 1 기대값에서 실패했고, 한 실행기 검사가 정의 이력 capability를 누락한 테스트 백엔드를 사용했다. 재시작 검사는 저장 열의 실제 타입·길이·내용을 읽고, 기본값을 둔 `blog.0002_article_title`과 두 선행 정의에서 독립 계산한 해시 `630e820de068dddadb30a7be4b332a02051a465e782aeb2c489dafa475518066`를 대조하도록 수정했다. 전체 이력, 블로그 역적용 뒤 이력, 재적용·후속 행 추가의 지문도 각각 고정했다. 실행기 검사는 기존 공용 capability fixture를 사용한다. 수정 후 Go 검증은 해당 소스의 원격 실행에서 확인한다. [실패 작업](https://github.com/progresshans/godj/actions/runs/45031091571/job/137234825780) · [원본 ZIP `65016d86`](https://github.com/progresshans/godj/actions/runs/45031091571/artifacts/14758763014)

### PostgreSQL 이력 형식 전환 관측

PR #9의 `38b4c819`와 원격 checkout `3a1d55c0`의 트리 `a21eb2e2`가 같다. PostgreSQL 17.10 race에서 필드·이력 필수 사례 10개 중 9개가 통과했고 `legacy_definition_history`가 SQLSTATE `0A000`으로 실패했다. 작업 로그와 원본 ZIP의 SHA-256 `013eaa3b6c7f9d646a9e7e4ede032a16320baaedac574550d22d740e08791c45`을 대조했다. [원격 작업](https://github.com/progresshans/godj/actions/runs/45034340427/job/137245394968) · [Go 이벤트 원본](https://github.com/progresshans/godj/actions/runs/45034340427/artifacts/14759752809)

이력 표가 두 열에서 세 열로 바뀐 뒤 테스트 관측기가 같은 PostgreSQL 연결에서 캐시된 `SELECT *`를 다시 실행했다. 로컬 PostgreSQL 17.5에서 별도 쓰기 연결과 libpq로 오류를 재현했다. 관측 연결에서 쿼리를 다시 describe하면 기존 행의 NULL과 새 행의 32바이트 digest를 포함한 세 열이 모두 반환됐다. 테스트의 전체 열 조회가 매번 현재 형식을 읽도록 수정하고 독립된 관측 연결을 전환 전후에 유지한다. 제품 이력 리더는 이미 형식별 열을 명시한다. 수정한 Go 검사의 수용은 새 소스의 원격 실행에서 확인한다. [관측기](../../internal/migrationdefaulttest/defaults.go) · [형식 전환 검사](../../internal/migrationdefaulttest/history.go) · [제품 이력 리더](../../db/postgres/migration_history.go)

### PostgreSQL 동시 세션의 정의 해시

제품 커밋 `79f0f496`의 PostgreSQL 17.10 race에서 기존 이력 재개 사례를 포함한 필드·이력 검사 10개와 해당 작업의 필수 514개가 통과했다. 별도 race·CGO0 작업의 동시 세션 두 사례는 경합과 stale 검사를 실행하기 전 이력 비교에서 멈췄다. 일반 조회는 앱과 이름을 반환하고 revision으로 보호된 세션은 `blog.0002_fields`의 정의 해시도 반환한다. 테스트가 일반 조회의 기대값을 양쪽에 사용했다. 제출 소스와 같은 트리의 checkout, 업로드 로그와 두 원본 ZIP의 SHA-256을 대조했다. [필드·이력 통과 원본](https://github.com/progresshans/godj/actions/runs/45037278232/artifacts/14761700064) · [동시 세션 race 원본](https://github.com/progresshans/godj/actions/runs/45037278232/artifacts/14761557714) · [CGO0 원본](https://github.com/progresshans/godj/actions/runs/45037278232/artifacts/14761388669)

세션 검사 4곳은 로더가 정의와 선행 migration에서 계산한 해시까지 비교한다. 세션 밖 조회는 전체 목록의 앱·이름과 빈 해시를 계속 비교한다. fixture의 세 migration을 Python으로 독립 계산한 SHA-256은 `12538cd155a9dcb7b57e06495ba67d8a41663732db9b3670e2056edc7b70c635`로 양쪽 원본의 값과 일치했다. 수정 소스에서는 세 모드 각각에서 경합과 stale의 실제 자식 테스트 종료를 요구한다. [PostgreSQL 검사](../../db/postgres/migration_integration_test.go) · [필수 목록](../../scripts/ci/postgres-core-required.txt)

## M1 채운 열의 필수·고유 전환

`71e3bcef`에서 모델 선언을 바꾸면 기존 nullable 열과 변경할 필수·고유 열을 한 `AlterField`로 생성한다. SQLite 테이블 재생성과 PostgreSQL ALTER, 정방향 SQL 출력이 같은 이전·이후 필드를 사용한다. 두 DB에 대해 NULL·중복으로 인한 실패와 재시도, 선언한 기본값으로 값 채우기, 역방향 실패, 재접속, 외래 키·할당된 키·적용 기록·revision 보존을 확인하는 검사를 추가했다. 이 제품 커밋의 필수 실행은 필드 종류별 `blank` 사례를 포함해 각 DB에 7건이었다. [제품 커밋](https://github.com/progresshans/godj/commit/71e3bcefa2ec6b4b56765e8c4add46711660ccc9) · [필드 변경 계약](../BACKEND_MATRIX.md#현재-schema와-query-폭)

로컬에서는 Django 6.1·Python 3.14.3·SQLite 3.50.4에서 명시적 기본값 없이 필드를 필수로 바꿨다. `blank=True`인 텍스트와 바이너리는 기존 NULL만 빈 값으로 바꿨고 정수는 무결성 오류 뒤 원래 두 행과 nullable 열을 보존했다. DB 기본값은 세 경우 모두 없었다. 고정 Django 모듈 11개의 해시, 관측 검증기 2건, CI 필수 실행 배정 검사 3건, gofmt·문서 링크·diff를 확인했다. GoDj의 두 DB 실행 결과와 PostgreSQL의 Django 관측은 해당 제품 소스의 원격 원본으로 확인한다. [독립 관측](../../conformance/runners/django/migration_data_fixture/field_contract.py) · [GoDj 실행 검사](../../internal/migrationdefaulttest/nullability.go)

이 변경은 역사 모델을 읽고 쓰는 콜백과 필드 이름 변경을 포함하는 M1 소비자의 제약 변경 단계다. 콜백의 역방향·실패·기록까지 한 흐름으로 검증하는 일은 남아 있다. [M1 구현·수용 범위](../EXECUTION_PLAN.md#m1의-첫-구현과-검증)

커밋 `8a964a10`에서 loader에 전체 정의 세트의 기존 digest와 함께 각 migration의 선행 정의까지 포함한 `HistoryDigest`를 추가했다. 공유 조상이 있는 네 앱 그래프에서 후속·무관한 migration 추가, 부모 순서·source ID·producer 변경, 조상 본문 수정과 의존성 제거를 구분하는 Go 회귀 검사를 필수 실행에 넣었다. 로컬의 독립적인 canonical JSON과 SHA-256 계산으로 고정 벡터를 구하고 기존 단일 정의의 세트 해시도 대조했다. 후속 필드 연산의 DB 저장은 별도로 추적하며 Go 데이터 콜백은 남아 있다. [해시 구현](../../migrations/definition/digest.go) · [고정 벡터와 대조군](../../migrations/definition/history_digest_test.go) · [DB 저장과 대조](#m1-적용한-migration의-정의-대조)

## macOS relation runtime의 작업 시간

통합 PR 소스 `512c17f1`와 비교 앱 소스 `6d8bf751`의 macOS 26 ARM64 normal runtime이 각각 90분 작업 제한으로 취소됐다. GitHub annotation이 제한 만료를 명시했다. 각 작업의 checkout, 업로드 로그의 artifact ID·SHA-256, 다운로드한 ZIP과 내부 Go 이벤트를 대조했다. 첫 실행은 5,561개 이벤트와 패키지 종료 16개, 둘째는 3,060개와 종료 14개에서 잘렸다. 둘 다 이 시점까지 실패 이벤트가 없었고 SQLite 등 필수 패키지가 남았다. [통합 작업](https://github.com/progresshans/godj/actions/runs/44955313490/job/137002207565) · [비교 앱 작업](https://github.com/progresshans/godj/actions/runs/44962424321/job/137024016184)

두 번째 실행은 Go cache 복원량이 7,513바이트였으며 89분 무렵에야 protocol 패키지를 실행하고 있었다. 같은 소스의 Intel race에서는 SQLite가 3,797.987초에 통과했지만 전체 90분 제한에 닿아 다른 패키지의 빌드 중 취소됐다. 세 ZIP digest는 순서대로 `ba2fa0250c51fb3485c7211c5a98d09fc0bda36772d3539a23ee29c554c2f97e`, `54db45d87b35e4fcc529dfbec9372d24c58ff1ccef7440a14aa09f1f07094676`, `5b91e14a76240fa4f8fbbcdfef24c889723a979e8bf8fd0b5d7549ad123a0ca2`다. ARM64 normal과 같은 패키지에 계측을 더하는 ARM64 race에는 총 180분, Intel race에는 135분을 배정했다. 각 패키지의 제한과 필수 실행 목록은 기존대로 검사한다. 새 제한에서의 원격 완료 여부는 해당 소스의 실행으로 확인한다. [Intel race 원본](https://github.com/progresshans/godj/actions/runs/44962424321/job/137024016006) · [실행 범위](../TESTING.md)

PR #10의 `e5b38092`에서 부분 재실행을 검증하는 CI 도구 테스트를 포함해 Python 검사 117개가 통과했다. 이 소스의 Intel normal 프로젝트 검사는 취소됐다. 여러 시도의 원본을 모으는 실제 통합 검증은 남아 있다. [CI 도구 검사](https://github.com/progresshans/godj/actions/runs/44965169167/job/137038536714) · [취소된 원본](https://github.com/progresshans/godj/actions/runs/44965169167/job/137038536498)

## M1 준비 — 과거 모델을 사용한 데이터 변환

비교 앱 소스 `6d8bf75100b9f28ea449db9dbec379b4fd56f2cf`의 Django 6.1·Python 3.14.3·SQLite 3.50.4에서 정방향·역방향 실패를 재현했다. 여섯 migration과 현재 앱 모델이 일치하는지 `makemigrations --check`로 확인했다. 최신 모델에서 이름이 바뀐 필드를 과거 관계로 조회해 두 행을 쓴 뒤 세 번째 입력에서 오류가 났다. 재접속 후 세 행은 모두 원래 값이었고 앞서 커밋한 열과 적용 기록은 남아 있었다. 입력을 고친 뒤 정상 변환과 필수·고유 제약의 실제 쓰기 거부를 확인했다. [비교 앱](https://github.com/progresshans/godj/tree/6d8bf75100b9f28ea449db9dbec379b4fd56f2cf/conformance/runners/django/migration_data_fixture)

역적용에서는 명시적 무동작이 남긴 값과 역함수가 비운 값을 대조했다. 마지막 migration의 역적용은 커밋됐고, 다음 migration에 역함수가 빠져 있어 그 안의 다른 역함수도 호출되지 않았다. 재접속 뒤 같은 대상의 재시도와 정방향 재개까지 확인했다. 미리보기는 행과 이력에 변화가 없었고, 역방향 SQL 표시도 비가역 작업을 진단했다. 당시 로컬 SQLite 관측의 입력 파일 11개를 제출 커밋과, Django 모듈 9개를 고정 upstream과 대조했다. PostgreSQL과의 비교는 별도 PR의 일반 모드 core 작업에 연결했다. [관측기](https://github.com/progresshans/godj/blob/6d8bf75100b9f28ea449db9dbec379b4fd56f2cf/conformance/runners/django/migration_data_reference.py) · [양 DB 검증 작업](https://github.com/progresshans/godj/actions/runs/44962424321/job/137024003845)

같은 소스의 원격 실행 `44962424321` 시도 1에서 checkout `75a56c7311629471521a4d555daba29fe4aff405`와 제출 소스는 트리 `122089ee6cf9461d09d651fd67836d495e3576ff`를 공유했다. SQLite 3.50.4와 PostgreSQL 17.10의 행·제약·이력·오류·콜백 관측 15종이 모두 일치했다. 원본 JSON의 SHA-256은 SQLite `24384c5044434318f7ba97e3a1fe7753719ff67d952f5e2296862c45e59c4737`, PostgreSQL `ee1f5adf0015ce8a81f07a28a454d0cede6505c7d3e0841ecb0bf28eb983ed94`다. SQLite 원본은 로컬 재현과 바이트가 같았다. 두 DB의 15개 관측은 [저장소의 기대값](../../internal/migrationdefaulttest/testdata/historical-data-django61.json)과 일치한다. [독립 재관측](../../scripts/ci/migration_data_reference.py)과 [Go 비교](../../internal/migrationdefaulttest/data_reference.go)는 이 기준을 사용한다. 같은 소스의 CI 도구 검사 113건에는 새 비교기의 원본 누락·소스·타입 변조 거부가 포함된다. M1의 GoDj 데이터 작업과 revision에 묶인 행 접근은 후속 구현 대상이다. [양 DB 원본 `daab327c`](https://github.com/progresshans/godj/actions/runs/44962424321/artifacts/14731507675) · [CI 도구 원본](https://github.com/progresshans/godj/actions/runs/44962424321/job/137024002976)

## 과거 검증 기록 찾아보기

아래는 작업 문서·설계 결정에서 참조하는 결과의 색인이다. [변경 전 기록 전체](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md)에는 해당 소스의 명령, 환경, 시도별 실패와 후속 확인이 남아 있다. **당시 기록의 로컬 경로는 보관 약속이나 현재 검증 입력이 아니다.** 원격 로그·첨부물도 보존 기간이 끝나면 내려받을 수 없다. 해시는 사본을 대조하는 값이지 원본이 아니다.

큰 문서를 웹에서 표시할 수 없거나 필요한 작업이 아래에 없으면 저장소 루트에서 고정 커밋의 기록을 검색한다. 다음 예시는 계정 전환 재조회 검증과 후속 실패를 함께 보여 준다.

```sh
git show a39b71d94240ba49a884ecaff978d9a189d17422:docs/status/TEST_EVIDENCE.md | sed -n '7511,7537p'
```

재검증은 [검증 정책](../TESTING.md#문서와-과거-증거)을 따른다. 새 실행의 소스·환경·범위를 기록하고 과거 성공을 새 결과로 옮기지 않는다. 다음 세 사례는 당시의 진단 자료와 현재 재현 경로가 어떻게 다른지 보여 준다.

| 과거에 드러난 문제 | 현재 검증하는 동작 |
|---|---|
| [시간대 소스 순서 차이](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L10050-L10063) | [IANA 준비 코드](../../conformance/runners/django/zoned_calendar_reference/prepare_data.py)가 배포 시각과 GNU awk를 사용하고 정렬된 소스의 해시를 확인한다. |
| [게시 도중 취소](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L8044-L8067) | [실제 제어 응답 검사](../../internal/projectcheck/runserver_publication_unix_test.go)에서 퇴역·활성화 확인을 잃지 않는지와 취소 전후의 게시 상태를 비교한다. |
| [자식 테스트 기록 중복·누락](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L12764-L12816) | [실행 로그 검사](../../scripts/ci/test_go_test_events.py)와 [재시도 자료 선택 검사](../../scripts/ci/test_project_artifacts.py)는 잘못된 기록을 성공으로 인정하지 않는다. |

## GDJ-0138 — 계정 역할의 프로젝트 선언과 typed 생성 binding

초기 계정 자동 생성에서 CLI와 Article의 예상 목록이 낡았고 Admin 브라우저용 생성 파일이 빠졌다. 한정 수정 검사의 성공과 이후의 전체 계정 수용을 구분한다. [CI 39997847929](https://github.com/progresshans/godj/actions/runs/39997847929) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L1280-L4800)

### c6629558 전환 기록 재조회 검증

선택 모델 전환과 저장 상태 재조회는 확인했다. SQLite의 익명 로그인 선행 경합에서 새 세션으로 교체한다는 잘못된 기대가 드러났다. 이 경우에는 ID만 교체하고 기존 수명과 데이터를 유지한다. [CI 44915152453](https://github.com/progresshans/godj/actions/runs/44915152453) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7511-L7537)

### f3474ab1 익명 로그인과 비밀번호 재설정의 커밋 순서

두 연결이 준비된 뒤 자유 경합과 각 연결의 선행 커밋을 검사했다. PostgreSQL race에서 경합은 통과했지만 시간 제한 전에 계정 저장소 필수 검사 2,219개 중 2,085개만 통과했다. [CI 44919295465](https://github.com/progresshans/godj/actions/runs/44919295465) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7538-L7561)

### bb975c1d PostgreSQL race 패키지 검증

계정 저장소가 포함된 PostgreSQL 17.10 race 패키지에 30분을 배정했다. 필수 검사 2,669개와 패키지 종료를 확인했다. [CI 44924300347](https://github.com/progresshans/godj/actions/runs/44924300347) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7562-L7577)

### 48d84611 생성 앱의 계정 수명

두 DB에서 첫 계정 생성·관리·재설정·전환을 검사했다. 권한 회수, 감사 실패 롤백, 커밋 응답 유실 후의 저장 상태를 포함한다. [CI 44927566151](https://github.com/progresshans/godj/actions/runs/44927566151) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7586-L7605)

### 026a9627 고정 Django 계정의 양 DB 검증

Django 6.1 계정 관측기 9종을 SQLite와 PostgreSQL에서 각각 실행해 값의 타입과 순서, 입력·소스 해시를 대조했다. 이 실행의 PostgreSQL은 17.10이며 이전 기준의 17.5와 다르다. [CI 44931649835](https://github.com/progresshans/godj/actions/runs/44931649835) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7606-L7619)

### 026a9627 계정 모델 전환과 생성 앱

생성 앱의 normal·race·CGO 비활성 모드별로 자식 프로세스 133개에서 10,005건이 한 번씩 통과했다. 잘못된 역할 선언 거부와 재시작 후 전환 결과 조회를 포함한다. [CI 44931649835](https://github.com/progresshans/godj/actions/runs/44931649835) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7620-L7645)

### 026a9627 Linux arm64 race SQLite 패키지 시간 제한

계정 저장소 상위 검사는 통과했지만 패키지는 누적 35분 제한에 걸렸다. 필수 검사 19건의 통과를 확인하지 못했다. 후속 변경에서는 이 패키지에 별도 시간을 배정했다. [CI 44931649835](https://github.com/progresshans/godj/actions/runs/44931649835) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7656-L7661)

### 512c17f1 새 프로젝트의 필수 계정 파일

기본 User, 별도 Member, 필수 문서가 있는 Member로 프로젝트를 생성했다. 양 DB의 최초 기동·재시작 12건과 필수 문서 한도 거부 2건을 확인했다. [CI 44955313490](https://github.com/progresshans/godj/actions/runs/44955313490) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7718-L7731)

### 512c17f1 계정 수명 회귀

각 모드의 생성 앱 자식 프로세스 133개에서 10,229건이 통과했고 건너뛴 검사는 없었다. PostgreSQL에서는 로그인·재설정 경합을 포함한 계정 저장소 검사와 역사 운영자 이행을 별도로 확인했다. [CI 44955313490](https://github.com/progresshans/godj/actions/runs/44955313490) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7732-L7739)

### 프로젝트 비교 작업의 부분 재실행

macOS Intel race 생산자 하나가 취소돼 전체 비교가 생략됐다. [수정 PR #10](https://github.com/progresshans/godj/pull/10)은 같은 실행에서 실제로 성공한 생산자의 시도와 업로드 ID·해시를 검증한다. [이전 실행](https://github.com/progresshans/godj/actions/runs/43659728789)의 원본 재판독은 새 시도의 완료 증거가 아니다. [CI 44955313490](https://github.com/progresshans/godj/actions/runs/44955313490) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7756-L7764)

### 512c17f1 생성물과 공통 호환성

실제 system-state·operator 관측을 확인하고 11개 프로젝트에서 생성물 차이를 검사했다. 제품 비교 26종의 계약 299건이 고정 관측 또는 승인된 차이와 일치했다. Linux 386의 컴파일과 테스트 실행 범위는 구분했다. [CI 44955313490](https://github.com/progresshans/godj/actions/runs/44955313490) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7765-L7770)

## GDJ-0137 — Project/Core 전체 원격 검증과 I1 전환

소스 `b19aeedd`의 최종 시도 109개 작업이 성공했다. 첫 시도의 성공 107개를 유지하고 시간 초과된 macOS arm64 CGO 비활성 작업과 최종 집계만 재실행했다. [CI 39980342796](https://github.com/progresshans/godj/actions/runs/39980342796) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L7784-L7847)

## GDJ-0136 — F1 전체 검증 완료와 C1 전환

소스 `680b6cd2`의 첫 시도에서 참조 자료를 소비하는 작업이 시간 초과됐다. 같은 소스에서 해당 작업과 최종 집계만 다시 실행해 F1을 검증했다. [CI 39829567840](https://github.com/progresshans/godj/actions/runs/39829567840) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L8514-L8556)

## GDJ-0134 — 전체 통합 검증과 G-ORM 전환

소스 `82142bbf`의 첫 시도에서 작업 90개가 성공했다. 이후 Markdown 보완과 제품 소스의 실행 결과를 구분한다. [CI 39561518008](https://github.com/progresshans/godj/actions/runs/39561518008) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L9689-L9731)

## GDJ-0107 — 단건 조회와 savepoint 기반 조회 후 생성

소스 `8f8831ac`에서 단건 조회와 savepoint를 사용한 조회 후 생성을 검증했다. 행 잠금과 일괄 처리까지 포함한 결과는 아니다. [CI 36866445270](https://github.com/progresshans/godj/actions/runs/36866445270) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L16353-L16754)

## GDJ-0091 — Decimal의 독립 정밀도·저장 기준 준비

Django Decimal의 정밀도와 저장 결과를 독립적으로 관찰했다. ORM 범위의 검증과 전체 플랫폼 검증을 구분한다. [CI 35490634932](https://github.com/progresshans/godj/actions/runs/35490634932) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L25644-L25765)

## GDJ-0090 — Float 모델과 finite 소비자 연결

binary64 모델과 Form·JSON의 유한값 경계를 검증했다. 선행 Duration의 전체 결과는 Float의 전체 검증이 아니다. [CI 35484302381](https://github.com/progresshans/godj/actions/runs/35484302381) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L25766-L25847)

## GDJ-0088 — Clock Time의 모델·소비자 연결

시각 값과 정밀도, 양 DB의 TIME, 생성 코드와 실제 폼·관리 화면·클라이언트를 연결했다. [CI 35475136652](https://github.com/progresshans/godj/actions/runs/35475136652) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L25936-L26008)

## GDJ-0087 — Calendar Date의 모델·소비자 연결

날짜 모델과 실제 소비자를 검사했다. 시각과 시간대는 별도 검증 대상이다. [CI 35472148411](https://github.com/progresshans/godj/actions/runs/35472148411) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L26009-L26110)

## GDJ-0083 — Nested eager graph와 하위 cache

중첩 eager 조회와 하위 관계 캐시를 검증했다. 외래 키가 있는 스키마에서 실행했으며 순환 마이그레이션 지원을 뜻하지 않는다. [CI 35425015186](https://github.com/progresshans/godj/actions/runs/35425015186) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L26377-L26454)

## GDJ-0082 — Nested forward 경로의 독립 관찰

다단계 정방향 관계의 경로 해석과 관측을 구분했다. 이전 전체 실행을 이 소스의 전체 환경 통과로 사용하지 않는다. [CI 35421304637](https://github.com/progresshans/godj/actions/runs/35421304637) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L26455-L26525)

## GDJ-0081 — 여러 direct forward target 동시 선택

여러 직접 정방향 대상을 함께 조회했다. 로컬 결과와 원격 실행의 범위는 구분한다. [CI 35417711000](https://github.com/progresshans/godj/actions/runs/35417711000) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L26526-L26588)

## GDJ-0068 — 불변 값 전달과 검증 비용 정리

불변 값 전달 변경 전후의 비용 측정과 로컬·원격 통합 결과를 분리해 기록했다. [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L27551-L27764)

## GDJ-0065 — 코드와 검증 체계의 중복 정리

중복 검증을 정리하면서 기존 결함과 두 관측 자료의 생산자 시도를 대조했다. [CI 34175865564](https://github.com/progresshans/godj/actions/runs/34175865564) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L27968-L28073)

## GDJ-0064 — 추가 결함 수정과 불변 값의 복사 정리

Darwin arm64에서 추가 결함 수정과 값 복사를 확인했다. PostgreSQL·race·CGO 비활성·다른 플랫폼은 해당 로컬 결과에 포함하지 않는다. [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L28074-L28110)

## GDJ-0058 — 관계 조회 정리와 eager First

관계 조회와 eager First를 점검했다. 제품 변경 뒤의 Markdown 수정과 최종 검증 소스를 구분한다. [CI 34040585667](https://github.com/progresshans/godj/actions/runs/34040585667) · [당시 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/docs/status/TEST_EVIDENCE.md#L28724-L28788)

## 이전 증거

- [GDJ-0055 마지막 제품 통합 증거](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260905-179--gdj-0055-explicit-operator-provisioning-terminal-acceptance):
  제품 source `0b5b6fc6ec60e1704e5cebfaebd771b682d001ee`의 local/backend/platform 결과다. 현재 변경의 검증이 아니다.
- [GDJ-0056 checkpoint를 포함한 정리 전 전체 기록](https://github.com/progresshans/godj/blob/da1bfc524c4f205075fc7fac7f00b437473a5e1f/docs/status/TEST_EVIDENCE.md):
  EVID-001..182의 명령·source·환경·실패·산출물을 보존한다. EVID-182는 corrected attestation checkpoint이며
  GDJ-0056 전체 Hosted 완료를 뜻하지 않는다.

고정 commit은 현재 브랜치의 조상이다. 네트워크 없이 원문을 보려면 저장소에서 다음을 실행한다.

```sh
git show da1bfc524c4f205075fc7fac7f00b437473a5e1f:docs/status/TEST_EVIDENCE.md
```

과거 본문의 복제 archive는 만들지 않는다. 검증을 인용할 때는 실행한 source, 환경, 검증 범위와 해당 항목을 함께 가리킨다.

## Python 3.14.10 기준 이전과 full CI

비교 기준은 PR #1의 `1ef2a940`이다. full 141개가 통과한 이전 실행의 완료 시간은 1:15:55이고 Linux·Mac 점유 합계는 각각 34:19:59·3:48:58이다. 최종 집계 직전까지 남은 작업은 Linux ARM64 race의 2·8·11 묶음이었다. [기준 실행](https://github.com/progresshans/godj/actions/runs/46073634327)

CPython 3.14.10 일반 빌드와 uv 0.13.6을 고정했다. 기존 Python 3.14.3 기준을 macOS 26으로 옮겨 먼저 재생했다. 새 환경은 Ubuntu 24.04 x86_64와 macOS 26.7.2 ARM64의 독립 작업에서 관측했다. 둘 다 SQLite 3.53.1이고 source ID는 `2026-05-05 10:34:17 c88b22011a54b4f6fbd149e9f8e4de77658ce58143a1af0e3785e4e6475127e9`였다. 네 프로젝트의 새 lock에서 의존성·배포 파일이 그대로임을 대조했다. [기존 기준의 Mac 26 재생](https://github.com/progresshans/godj/actions/runs/46117519386/job/140894585759) · [Linux 새 환경](https://github.com/progresshans/godj/actions/runs/46117519430/job/140894552774) · [Mac 새 환경](https://github.com/progresshans/godj/actions/runs/46117519430/job/140894552926)

Mac에서 oracle 27개를 임시 위치에 새로 생성한 뒤 다시 검증했다. 각 계약의 ID·순서·관측 의미가 일치했다. 두 호스트에서 직접 실행한 Django·DRF 311개 결과는 각각 1,083,882바이트이며 SHA-256은 `b0189a057b16e3f0e2a6dcdf050382412ed383a63724dac1acb472d9b5731a21`이다. 두 프로필, oracle 27개, 합성 baseline 27개 및 현재 byte lock에 새 환경을 반영했다. 과거 annotation 원본을 생성한 스크립트는 당시 SHA-256으로 보관하고, 기존 identity fixture의 당시 환경과 새 실행에서 관측한 환경을 각각 확인한다. [기준 반영](https://github.com/progresshans/godj/commit/682a96a9) · [관측기와 과거 출처](https://github.com/progresshans/godj/commit/e51ae67a)

첫 통합 실행에서 compatibility 준비 단계의 옛 uv 버전 검사와 SYS 관측의 12·20개 prefix에 남은 환경 지문을 발견했다. 실제 Go 제품의 12개 출력은 12,944바이트였다. Python·SQLite·lock의 환경 필드를 이전 값으로 복원하면 기존 SHA-256이 정확히 재현됐다. Python 쪽 두 prefix는 독립 Mac 실행에서 수집한 oracle로 계산하고 이전 계약 전체와 대조했다. [최초 통합 실행](https://github.com/progresshans/godj/actions/runs/46118779507) · [Go prefix](https://github.com/progresshans/godj/commit/eca24aef) · [Python prefix](https://github.com/progresshans/godj/commit/82773615)

`82773615`에서 Linux 대표 작업은 15분에 전체 목록 409개(405개 통과, Mac 전용 4개 이관)와 311개 의미 비교를 완료했다. 동일 job의 제품 원본 15254791427과 플랫폼 원본 15255140940의 업로드 SHA-256·seal·소스·회차가 각각 일치했다. 새 development/event 원본에서 Python 필드 외에는 이전 실행과 차이가 없었다. Mac 정규 담당은 166개를 실행했으며, 같은 트리의 별도 Mac 26 전수 실행에서는 409개 모두 시작·종료·통과했다. 이 검증을 근거로 3.14.3·3.14.7 compatibility 행과 일회성 이전 workflow를 제거했다. Linux 3.12.13·3.13.15는 전체 suite와 311개 비교를 계속 실행한다. [대표 Linux](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910779572) · [정규 Darwin](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910779550) · [전체 Darwin 분류](https://github.com/progresshans/godj/actions/runs/46122747130/job/140910591422)

같은 제출의 full은 142/142개가 통과했다. 캐시 첫 저장을 포함한 1:26:04 동안 Linux 러너를 33:49:01, Mac을 3:46:13 점유했다. 최종 선행 작업은 Linux amd64 race 21·1·16으로, 계획 완료 후 대기 39:15, 실행 44:59였다. Linux ARM64 race 2·8·11의 새 seed는 687,094,992바이트였다. 2·8에서 첫 package 시작 전 합계 918.154초와 실제 package 실행 합계 973.002초를 구분했다. [full과 집계](https://github.com/progresshans/godj/actions/runs/46122747151) · [ARM 첫 저장](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910780391) · [마지막 amd64 작업](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910780476)

네 PostgreSQL normal 생산자가 업로드한 원본 JSON 69개를 이전 실행과 대조했다. 차이는 환경 버전, 실제 변경된 관측기·runner·입력 소스 해시, 새 원본을 가리키는 체크섬에 한정됐다. Linux 6개 생성 소비자 좌표마다 134개 발견 root, 432개 필수 이름, 실제 505개 run/pass와 계정 SQLite 63개가 확인됐다. PostgreSQL 세 모드에서는 기존 56개와 FirstAccount 7개가 해당 PostgreSQL 원본에 각각 한 번씩 있었다. 이전 FirstAccount의 중복 SQLite 본문은 세 모드 합계 534.755초였고, 제거 후 첫 빌드 비용 일부는 PostgreSQL로 옮겨갔다. CGO=0 catalog는 바이너리 한 번 준비에 190.229초, 독립 DB 프로세스 실행에 98.230초를 썼다. consumers의 서로 다른 fixture 9개는 package 시작 전 221.882초, 실제 본문 34.237초였다. [PostgreSQL 캡처](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910779634) · [FirstAccount PostgreSQL](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910780280)

같은 소스에서 빌드 캐시를 준비한 뒤 두 방식을 교차 순서로 각각 세 번 측정했다. Linux의 생성기 11개 검사 중앙값은 기존 26.342초, 한 번 빌드 25.378초였다. 개발 Mac에서는 각각 20.781초와 21.463초였다. CI 담당 Linux의 반복 호출을 줄이고 각 프로젝트의 별도 프로세스와 drift 실패 판정을 유지했다. 서버 패키지 discovery와 실제 소형 batch 두 번은 Linux에서 2.736초와 1.414초, 개발 Mac에서는 2.282초와 1.160초였다. 기존 full의 제품/reload 18개 작업에서 discovery 또는 직전 batch 완료부터 다음 package 시작까지의 간격 전체는 64.160초였다. 이 간격에는 계획 생성과 프로세스 시작도 들어 있다. 작은 이득을 위해 Go의 패키지 외부 강제 종료·출력 파이프 회수까지 별도 구현하는 비용을 고려해 기존 서버 실행기를 유지했다. [Linux 교차 측정](https://github.com/progresshans/godj/actions/runs/46129446858/job/140931181175)

`92c8117b`에서 구 3.14 두 행을 제거한 full 140개가 통과했다. 제품 원본 19개, 플랫폼 원본 8개의 생산자·업로드 ID·digest를 확인하고 두 집계를 독립 재계산했다. 작업 140개의 점유 합계는 37:16:22(Linux 33:09:24, Mac 4:06:58), 전체 경과는 1:17:53이었다. 비캡처 PostgreSQL의 최고 동시는 25개였다. 마지막 Linux amd64 race 20·3·14는 계획 완료 후 43:51 대기하고 32:53 실행됐다. [전체 실행](https://github.com/progresshans/godj/actions/runs/46129446781) · [최종 집계](https://github.com/progresshans/godj/actions/runs/46129446781/job/140949750777)

같은 ARM64 race 2·8·11 작업은 687,094,992바이트 seed를 복원하고 20:57에 완료했다(첫 저장 실행 38:53). 2·8의 원래 자식 명령 10개에서 package 전 준비 합계는 918.154→12.378초, 본문은 973.002→945.046초였다. 첫 실행의 compiler 523회·vet 509회가 복원 후 각각 0회였고 열 번의 실제 링크와 테스트 프로세스는 모두 실행됐다. 전체 CI 시간에는 다른 러너의 대기와 본문이 함께 포함된다. [첫 저장](https://github.com/progresshans/godj/actions/runs/46122747151/job/140910780391) · [복원](https://github.com/progresshans/godj/actions/runs/46129446781/job/140931241465)

Linux Darwin 교차 컴파일은 기존 호스트 결합 archive 652,694,839바이트 대신 모듈 전용 103,634,971바이트를 저장했다. 다음 실제 실행에서 모듈은 3초에 복원됐다. Darwin seed 2,338,725,038바이트 복원에는 117초가 걸렸고, 31,868,169바이트의 추가 archive에서 객체 파일 292개를 적용했다. 두 타깃의 package 목록·테스트 링크·Mach-O 검증은 그대로 수행됐다. 별도 실제 Go 모듈에서 변경 소스의 대상 컴파일이 1→0회로 줄고 테스트 프로세스는 세 번 모두 실행되는 것도 확인했다. [모듈 첫 저장](https://github.com/progresshans/godj/actions/runs/46129446781/job/140931240408) · [다음 복원](https://github.com/progresshans/godj/actions/runs/46135600966/job/140950160062)

Intel macOS 15에서 SQLite 컴파일은 일반 8.770초, CGO=0 8.020초였다(이전 기준 52.082초, 114.112초). 각각 포함 8·제외 93개 원본과 전체 제품 입력을 확인했고, 설치한 CLI·서버·HTTP·DB 재개방을 실제 수행했다. 개발 Mac의 별도 소스 사본에 검토되지 않은 파일을 하나 추가했을 때 102개 전부가 포함됐고, 새 파일의 초기화와 원래 rollback root가 실행됐다. 같은 변이의 Intel CGO=0 교차 바이너리에도 새 테스트 심볼이 링크됐다. [Intel 일반](https://github.com/progresshans/godj/actions/runs/46129446781/job/140931240379) · [Intel CGO=0](https://github.com/progresshans/godj/actions/runs/46129446781/job/140931240451)

이전 기준 지문이 담긴 추적 JSON 188개를 Git blob으로 대조했다. 새로 관측한 oracle 27개, 합성 미구현 자료 27개, 프로필 2개를 갱신했다. 나머지 132개와 Django 소스 조사 기록 11개의 blob은 기준 커밋과 일치했다. 보관한 annotation 관측기도 과거 파일과 바이트가 같다. [정식 기준 변경](https://github.com/progresshans/godj/commit/682a96a9) · [현재 관측기와 당시 원본](https://github.com/progresshans/godj/commit/e51ae67a)

독립 Linux 러너에서 같은 CLI 준비 실험을 반복했다. 생성물 11개에 대한 중앙값은 기존 19.636초, CLI 한 번 빌드 19.676초였다. 첫 실험까지 합쳐 실행 순서를 바꿔 인접하게 잰 여섯 쌍 중 다섯 쌍에서 한 번 빌드가 빨랐다. Linux의 생성 작업에는 준비 1회와 독립 검사 11회를 적용했고 일정한 초 단위 절감치는 부여하지 않았다. 서버 discovery와 짧은 batch 두 개의 중앙값은 2.200초와 1.118초였다. [두 번째 Linux 실험](https://github.com/progresshans/godj/actions/runs/46135600971/job/140950097399)

비캡처 PostgreSQL 35개의 동시 실행만 16개로 제한한 full은 140개 모두 통과했다. 완료 시간은 직전 1:17:53에서 1:16:00으로, Linux/Mac 점유는 33:09:24/4:06:58에서 33:36:45/3:56:19로 바뀌었다. PostgreSQL 최고 동시는 25→16개, Linux race의 계획 완료 후 배정 대기 중앙값은 ARM64 33:47→22:02, amd64 34:30→18:52였다. 마지막 PostgreSQL race 계정 러너는 38:38을 기다리고 36:18 실행돼 ARM64보다 5:10 늦게 끝났다. 캡처 둘과 소비자의 연결은 그대로였으며 캡처 완료 후 소비 시작까지 두 실행 모두 17:57이었다. [상한 없는 140개](https://github.com/progresshans/godj/actions/runs/46129446781) · [상한 16 실험](https://github.com/progresshans/godj/actions/runs/46135600966) · [마지막 계정 러너](https://github.com/progresshans/godj/actions/runs/46135600966/job/140950160638)

상한 16에서 처음 배정된 PostgreSQL 16개는 선언 순서의 앞 16개와 정확히 일치했다. PG가 16개 실행되고 대기한 PG가 더 있으며 이 workflow의 전체 점유가 40개 미만인 구간은 총 4:17이었다. 다음 실험에서는 비캡처 상한 20개에 CGO=0 core와 race를 앞에 배치한다. 제품·part·서비스·시간 제한과 별도 캡처 둘은 그대로다. [실제 작업별 시각](https://github.com/progresshans/godj/actions/runs/46135600966/attempts/1)

ARM64 race의 part별 발견 목록이 같은 다섯 실행에서 배치 가중치를 고정했다. 목록이 133개였던 실행은 제외했다. 새 상한 실험은 학습에서 뺐다. 이 실행에서 같은 21개 part의 실측 시간을 재배분하면 가장 긴 묶음의 step 합은 2,323초에서 2,184초가 된다. 139초는 배치 모델의 결과다. 실제 원격 경과는 러너 배정과 fixture 간 캐시 재사용까지 포함한다. [학습 마지막 실행](https://github.com/progresshans/godj/actions/runs/46129446781) · [학습에 쓰지 않은 실행](https://github.com/progresshans/godj/actions/runs/46135600966)

상한 20과 새 배치를 처음 제출한 실행에서는 Go의 workflow 검증기가 PostgreSQL 캡처 소비자에 이전 Django 설치를 요구해 실패했다. 같은 실패를 로컬에서 재현했다. 고정 root·DRF 설치 의무는 실제 Linux normal과 Darwin exact 생산자에서 각각 검사하고, 캡처 소비자에서는 고정 Python·동일 실행 원본·문서·생성물·제품 검사를 확인하도록 수정했다. 실제 Go 검증 바이너리로 정상 workflow 전후 통과, 두 생산자의 잠금 설치 네 가지를 하나씩 제거한 경우와 캡처 소비자 검사 제거까지 다섯 변이의 거부를 확인했다. [실패한 작업](https://github.com/progresshans/godj/actions/runs/46141788426/job/140969168374)

0baf7111의 full 140개가 1:14:54에 통과했다. Linux·Mac 점유는 32:53:52·3:52:19, 합계는 36:46:11이었다. 상한 20·긴 PostgreSQL 작업 우선 배치에서 race 계정 다섯 개와 CGO=0 core의 대기 중앙값은 40:24.5→9:05.5가 됐고 비캡처 마지막 완료는 1:15:12→1:00:17이었다. 전체에서 실제 동시 점유 최고는 40개, PostgreSQL 최고는 19개였다. ARM64 race의 최대 part 합은 2,323초→2,243초, 최대 작업 경과는 2,396초→2,317초였다. 새 실행의 part 실측값을 옛 배치에 대입한 2,348초는 모델값이다. [상한 16](https://github.com/progresshans/godj/actions/runs/46135600966) · [상한 20과 ARM 배치](https://github.com/progresshans/godj/actions/runs/46143280912)

마지막 ARM64 race 작업은 계획 완료부터 37:14를 기다리고 36:02를 실행했다. full 관계 작업 52개 중 Linux의 race runtime 둘과 소비자 14개가 처음 21개로 선언돼 있다. 이 실행의 관계 동시는 최고 35개였고, 32개를 넘는 구간은 4:48, 초과한 러너 점유 합은 7:18이었다. 후속 실험은 관계 matrix 상한을 32개로 정해 초기 배정 순서의 효과를 확인한다. [마지막 ARM64 작업](https://github.com/progresshans/godj/actions/runs/46143280912/job/140973922989)

## 프로젝트 설정의 TOML 검증

Darwin arm64, Go 1.26.5에서 이 변경으로 빌드한 godj로 `startproject example.com/brief <임시 디렉터리>/demo --framework-source <체크아웃>`를 실행했다. 생성된 godj.toml에 한글·줄 끝 주석과 작은따옴표를 쓰고 같은 테이블의 세 키를 재배치한 뒤 마지막 개행을 제거했다. `generate --check --project <demo>/godj.toml`은 clean, 파일 13개, 스냅샷 `6de4d25185e6921b4c65735970a5013bc0f378162297df94c668d9e8a3d0e96d`를 반환했다. 형식 2는 project_descriptor_incompatible, 키 오타와 두 역할의 같은 패키지는 invalid_project_descriptor로 각각 종료 코드 2를 반환했다. 프로젝트 선택·파서 단위 검사는 `go test -count=1 -run '^Test(ArgumentsAndDescriptorAreClosed|DescriptorParserIsPanicFreeForArbitraryBytes)$' ./internal/projectcheck`로 통과했다.
