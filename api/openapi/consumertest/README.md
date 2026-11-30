# OpenAPI 생성 클라이언트 검증과 갱신

`TestGeneratedOpenAPIClientContract`는 실제 Article Bearer·Article Session·Helpdesk Session·Identity Session/Bearer·Account API의 문서를
`testdata/client/specs`와 비교하고, 별도 Go module에서 고정된 `ogen`으로 재생성한 파일이 저장된 생성물과 같은지 확인한다.
이후 생성 client를 build하고 실제 HTTP로 실행하여 응답·인증·CSRF·관계·DB 변경을 검증한다.
Article의 일반 transport fixture는 메모리 session을 사용한다. Helpdesk·선택 계정 관리·Account는 같은 typed runtime의
실제 credential domain·stamp와 DB session을 사용한다. Helpdesk의 두 계정은 superuser/staff 없이 명시적인 업무 권한만
갖고 실제 HTTP login/CSRF로 session을 수립한다. 기본 User 역할·첫 계정/domain·LastLogin과 저장 session은 부모가 독립 확인한다.
Admin 로그인 전체 흐름의 검증은 별도 예제가 소유한다.

Helpdesk 서비스 일정의 `helpdesk_service_preview`는 원래 Ticket을 보존하고 Date/Time/Duration/DateTime fixture를
writable API로 준비한 뒤 두 역할의 generated HTTP 결과를 표준 라이브러리·정수 microseconds로 대조한다.
연도 2/9998과 기한 1/9999, 양·음수·일 단위 shift, 자정/0, 성분별 NULL, offset/submicrosecond 최소값·페이지,
입력 거부·전체 계산 오류의 단일 요청을 검사하고 원래 네 열을 복원한다. Bulk/priority의 별도 감사 이력 검증 전에 끝낸다.
`generated_service_preview_wire`는 전체 scalar domain·int64·required nullable 열·잘못된 값의 decode/validation 분류와
403/plain 500을 검사한다. 실제 산술·부모 DB 검증과 synthetic wire 검증은 서로 대체하지 않는다.

Helpdesk 기간별 기한 집계의 `helpdesk_deadline_calendar`는 보존한 Ticket 응답을 표준 라이브러리로 묶어
일·주·월·분기·연의 시작일·open/overdue·전체 최초/최종 시각·NULL·시작일의 inclusive range·page/total을
두 역할의 실제 generated HTTP와 대조한다. `generated_deadline_calendar_wire`는 기간 enum, 날짜와 offset-bearing
instant의 별도 query 형식, 정확한 int64·Date/DateTime·required nullable 값·오류 응답·단일 요청을 검사한다.
외부 RFC3339Nano decoder가 offset과 submicrosecond를 보존하는 범위와 실제 서버의 UTC microsecond 계약을 구분한다.
프로필별 재생성·독립 build·HTTP 실행은 같은 부모 검증에서 요구하며, 기간 확장의 실제 실행은
[TEST_EVIDENCE](../../../docs/status/TEST_EVIDENCE.md)에 기록하기 전까지 완료로 간주하지 않는다.

`helpdesk_zoned_deadline_calendar`는 원래 여섯 Ticket을 보존하고 due_at fixture만 별도 PATCH로 준비한다.
시간대 규칙이나 프레임워크를 import하지 않는 literal 지역 날짜로 뉴욕의 DST gap/overlap·US/Eastern alias,
서울의 초 단위 과거 offset·연도 경계, Lord Howe의 30분 전환, Apia의 건너뛴 날짜를 대조한다.
다섯 기간·지역 날짜 bound·NULL·empty page와 두 역할의 실제 HTTP, 지역 domain 초과의 전체 500·단일 전송·
저장값 보존 및 원래 기한 복원을 요구한다. `time_zone`의 exact enum·필수 출력·query 전송·invalid 응답은
기존 calendar wire 검증에도 포함한다. 재생성·compile과 실제 HTTP 실행 결과는 별개로 기록한다.

Helpdesk 비용 미리보기의 `helpdesk_cost_preview`는 보존한 Ticket 응답을 표준 라이브러리 유리수로 계산해
정확한 결과·NULL·음수/zero 배율·최소값·순서·페이지/총수를 실제 generated HTTP와 읽기 전용 역할에서 대조한다.
`generated_cost_preview_wire`는 문자열 query·원본보다 큰 exact 결과·큰 int64·required nullable 출력·잘못된 응답과
403/plain 500의 단일 요청을 검사한다. 프로필별 원본 문서와 고정 생성물을 함께 검증하며 실행 상태는 TEST_EVIDENCE를 따른다.

Helpdesk 라벨 사용 현황의 `helpdesk_label_usage` receipt는 보존한 Ticket 응답의 라벨 ID·closed·numeric 값에서
독립적으로 집계를 계산한다. 각 present 비용에 factor/delta를 적용한 뒤 표준 라이브러리 유리수로 합산해
기본값·양수/음수·zero 배율의 원래/조정 합계와 NULL을 대조한다. present 시간에는 별도 elapsed 배율/양수 divisor를
적용하고 정확한 분수 합계를 독립적으로 half-even 반올림한다. 중간 반올림과 최종 반올림을 구분하며 Decimal 0.1/0.3,
음수·±0·기본값과 required nullable 조정 시간을 대조한다. 별도의 사용하지 않은 라벨을 함께 준비해 all/used/unused·끝난 페이지·NULL/0,
조회 전용 권한과 query 거부를 실제 generated HTTP로 확인하고 조회 전후 Label·Ticket 응답을 비교한다.
선택적 페이지 번호는 생략 여부와 실제 값을 구분한다. 외부 Go 소비자가 빈 페이지에서 이전 번호를 읽는 경우와 잘못된 null·범위를 거부하는 경우도 검사한다.
`generated_label_usage_wire`는 exact Decimal query·int64·required 비용/시간 배율과 divisor, nullable Decimal/Float/Duration·범위·잘못된 응답과
403/plain 500의 단일 전송을 검사한다. 두 권한의 개별 누락, 물리적인 외부 Category 연결과 snapshot/cursor 실패·audit 보존은
Helpdesk 양 DB suite가 소유한다. 생성 코드만 있거나 synthetic wire가 성공한 것을 native 검증으로 계산하지 않는다.

Hosted integration 작업은 자식 프로세스가 출력한 검증 이름과 race 모드를 검사하고 DB 상태를 대조한 뒤 같은 원본을 `openapi-client.json`으로 게시한다. 일반·race·CGO=0 실행은 각자의 portable artifact에서 확인할 수 있다.

## 다른 Go 애플리케이션에서 SDK 사용

SDK를 제공하는 프로젝트에서는 서비스가 게시한 OpenAPI 문서로 아래의 고정된 `go tool ogen` 명령을 실행한다.
생성된 패키지는 SDK 소유자의 Go 모듈 안에 둔다. 소비자는 그 모듈의 배포 버전을 `go.mod`에서 요구하고,
필요한 프로필을 import한다. 이 저장소의 예제 모듈 경로는 `example.com/godj-openapi-client`다.
실제 서버 호출·오류 처리 예는 [Article v2 소비자](testdata/client/cmd/consumer/article_version.go)와
[Helpdesk 레이블 소비자](testdata/client/cmd/consumer/label_usage.go)에 있다. 배포할 모듈 경로와 버전 태그는
SDK 소유자가 정한다. [Go 모듈 배포 안내](https://go.dev/doc/modules/publishing)

Linux 일반 통합 작업은 일곱 SDK 패키지, 입력 문서, 고정 설정과 출처를 하나의 Go 모듈 ZIP으로 만든다.
별도 앱은 로컬 모듈 프록시에서 검증용 버전 `v0.0.0`을 새 모듈 캐시에 내려받고,
SDK를 일반 의존성으로 링크해 기존 전체 HTTP 검사를 실행한다. 부모가 DB를 대조한 뒤
`go-sdk/` 아래의 원본 ZIP·소비자 모듈·실행 파일의 Go 빌드 정보와 `openapi-client.json`을 함께 게시한다.
race와 CGO=0 통합 작업은 각각의 모드에서 생성 코드와 전체 HTTP 동작을 계속 검사한다.

Helpdesk report status의 `helpdesk_report_status` receipt는 기존 fixture의 보고서 생성/변경 응답과 보존한 Ticket에서
독립적으로 completion/closure/matched를 계산한다. 실제 read-only 권한의 generated HTTP로 all/same/different·기본값·
빈/끝난 페이지와 total, 잘못된 page/enum, private cache 정책, 읽은 뒤 report/ticket 보존을 확인한다.
별도 `generated_report_status_wire`는 required 값 누락·null·잘못된 Boolean·int64 overflow·범위와
403/plain 500 응답 타입·단일 요청을 검사한다. 양쪽 권한 누락의 실제 인가 부정 대조와 snapshot 실패는 Helpdesk 양 DB suite가 소유한다.
두 receipt 모두 부모가 정확한 완료 목록에서 요구한다. 합성 wire 성공을 DB/인가 실행 증거로 계산하지 않는다.

Article/Label의 typed NoContent 삭제는 기존 실제 Session/Bearer CRUD와 관계 범위/CSRF 검사를 사용한다.
독립 wire 검사 `generated_no_content_wire`는 세 profile의 exact int64 경로·빈 요청과 204/validation 400/plain 500의
서로 다른 생성 응답 타입, 서버 오류의 단일 요청을 검사한다. 합성 응답은 native 삭제/rollback 검증으로 계산하지 않는다.

Identity의 `If-Revision`은 서버의 typed Header가 제공한 required int64 parameter와 canonical/19-byte metadata를
사용한다. Session/Bearer client는 같은 generated PATCH와 실제 인증/CSRF transport에서 누락 428, 중복·비정규/범위
오류 400, 큰 정수/최댓값의 stale 412와 mixed-case 성공을 확인한다. 이 부정 입력만 전송 직전 header를 교체하며
반환은 generated 응답 decoder가 읽는다. No-op 전후 상세와 최종 부모 DB 검사를 유지하고 재시도는 허용하지 않는다.
필수 receipt는 `identity_bearer_typed_headers`와 `identity_session_typed_headers`다. 큰 revision의 실제 갱신·취소·
audit/무변경은 Identity의 SQLite/PostgreSQL 검사가, int64의 정확한 생성 wire는 기존 별도 wire fixture가 검증한다.

Identity의 `password_usable`은 Account/AccountSummary의 required read-only boolean이다.
Session/Bearer client는 사용 불가 생성·반복 설정·복구와 활성 상태의 독립성, 목록과 view-only 상세의 현재 상태를 확인한다.
별도 wire 검사는 두 응답형의 true/false와 필드 누락·null·숫자·문자열 거부를 확인한다.
이 필드는 stored password를 공개하거나 입력으로 상태를 변경하는 통로가 아니다.

Helpdesk summary는 같은 generated 응답에 `expected_cost_total`·`effort_average`·`elapsed_total`을 required nullable
값으로 포함한다. 독립 client는 보존한 ticket 응답으로 exact Decimal/Duration 합계와 이 fixture의 finite 평균을 계산하고
현재 Category의 실제 집계와 비교한다. Framework helper나 다른 summary 응답을 예상값으로 사용하지 않는다.
`raise_to_priority`·`raise_to_label`·`would_change`도 required 값이다. 독립 client가 보존한 원 priority로 NULL/Low/Normal의
상승과 Urgent/legacy 값 보존을 계산하며, wire 검사는 int64 극값과 필수 값의 누락·null·잘못된 타입을 거부한다.
읽기 snapshot의 미리보기와 이후 쓰기 명령이 실제 현재 상태를 다시 확인하는 경계를 구분한다.
별도 wire 검사는 원본 필드보다 큰 Decimal 합계·전체 모델 Duration 범위·0/null 구분과 필수 값·타입·canonical 표현의
거부를 확인한다. JSON Schema의 Decimal 확장 정책이 generator의 모든 수치 범위 검사를 대신한다고 주장하지 않는다.

`testdata/client`에는 framework module을 import하거나 replace하는 연결이 없다. 생성기와 client runtime 버전은
그 디렉터리의 `go.mod`·`go.sum`이 고정한다. 네트워크를 사용하는 의존성 준비는 `make api-client-dependencies`가 소유하며,
부모 테스트의 생성·build는 준비된 module cache를 사용해 offline으로 실행한다.
SDK build는 `-trimpath`를 사용한다. 새 임시 module에서 빌드한 뒤 같은 소스의 원래 module에서 일곱 library의
`go list` staleness를 확인해 경로가 바뀌어도 compile cache가 재사용되는지 검사한다. 이 조회는 새로 컴파일하지 않는다.

DateTime은 표준 `format: date-time`과 `x-ogen-time-format` RFC3339Nano를 사용한다. 고정 ogen v1.24.0의 기본 encoder가
소수초를 생략하므로 실제 게시 문서가 precision 보존 extension을 제공한다. Consumer는 offset·nanosecond 입력의 UTC microsecond
결과, 연도 1·9999, 생략/null을 실제 HTTP와 DB로 검증한다. 생성 코드를 수동 수정하거나 검사에서 소수초를 무시하지 않는다.

Calendar Date는 `format: date`와 별도의 nullable branch를 사용한다. Client의 time.Time 표현에서 clock/zone을 wire에 넣지 않고
원래 연·월·일을 보존하는지, 연도 1·9999·윤년과 생략/null·PUT/PATCH가 실제 HTTP·DB에서 유지되는지 검사한다.

Clock Time은 timezone이 없는 string·pattern·length와 nullable branch다. RFC3339 full-time의 `format: time`과 구분한다.
Client는 자정·최소 microsecond·마지막 microsecond·생략/null·PUT/PATCH의 HTTP 왕복과 최종 DB를 검사한다.
Generated response decoder의 schema validation과 명시적 request.Validate를 확인한다. Request encoder가 Validate를 자동 호출한다고
가정하지 않으며 server의 입력 검증을 유지한다. Parent와 child는 선언한 필수 receipt 전체를 독립적으로 검사한다.

Helpdesk 목록의 search/source query는 실제 operation에서 생성한 매개변수를 사용한다. JSON 전체·source 경로의
literal 검색, subject와 source의 AND, 빈 결과와 잘못된 NUL/길이 입력의 400을 실제 HTTP로 확인한다.
JSON fixture는 public PATCH로 저장하고 원래 값으로 복원해 기존 최종 DB 검증을 유지한다.

Category별 Label의 생성·상세·PUT/PATCH·삭제와 검색·limit/offset 페이지를 generated client로 호출한다.
다른 Category에 같은 이름을 미리 저장해 두고, 현재 Category에서 생성은 허용하되 그 외부 Label의 조회·수정·삭제는 404인지 확인한다.
복합 중복의 `__all__/unique_together`, 생략/self update·읽기 전용 역할·CSRF 거부와 페이지 numeric bounds를 검사한다.
부모는 유지된 라벨의 최종 이름·Category와 외부 라벨 보존을 실제 DB에서 별도로 확인한다. 이 client fixture는 SQLite를 사용한다.
Helpdesk 자체의 실제 SQLite/PostgreSQL HTTP·migration·실패 검사는 `examples/helpdesk`가 소유한다.

Label 확보는 `POST /api/labels/ensure/`를 사용한다. 실제 서버에서 새 이름의 201/created=true와 반복 호출의
200/false·같은 ID를 확인하고, 일반 생성의 중복 거부·조회 전용 역할·CSRF 거부를 별도로 확인한다.
부모 fixture는 Helpdesk에 실제 선택 계정 Runtime과 native backend를 연결하고, 최종 DB의 Label과
최초 add event 하나를 직접 조회한다. 이력의 domain·actor/model/object·action/변경 필드를 대조하며
라벨 이름과 표시명 값은 감사에 저장하지 않는다.
`helpdesk_label_ensure` receipt는 이 흐름의 완료를 뜻한다. `generated_label_ensure_wire`는 큰 int64 ID와
두 성공 응답형·필수 label/created·null/누락/잘못된 bool 거부 및 고정 500 응답의 단일 전송을 검사한다.
Synthetic 500은 실제 DB의 실패 증거가 아니며, 부모/자식 transaction·audit rollback과 unknown outcome은 Helpdesk 양 DB 검사가 소유한다.

Article의 `POST /api/articles/bulk/`는 Session/Bearer의 같은 named ArticleCreate 객체 배열에서 생성된다.
독립 client는 두 profile의 cleaning/default/null, 뒤 행의 진단/index, 기존/입력 집합의 slug 고유성과 count를 검사한다.
Bearer read-only 인가와 Session CSRF 거부 뒤 DB count를 확인하고 성공한 두 행을 개별 상세로 다시 읽는다.
부모는 각 DB의 기존 slug 행과 두 bulk 행의 최종 scalar/null/ID 순서를 독립 조회한다. `article_bearer_bulk`,
`article_session_bulk`, `generated_article_bulk_wire` receipt가 필수다. Wire 검사는 큰 int64 두 값·required 배열
응답·명시적인 두 profile의 cardinality Validate, 잘못된 shape/null/숫자 및 synthetic 500의 단일 전송을 검사한다.
실제 SQLite/PostgreSQL 여러 batch의 rollback·출력/hook·unknown outcome은 Article native HTTP/업무 검사가 소유한다.

여러 티켓 생성은 `POST /api/tickets/bulk/`의 typed 배열 입력/출력을 사용한다. Min/max·뒤쪽 항목의 index 진단,
scalar 기본값과 exact JSON/digest·고유성·외부 Category 라벨·read-only 권한·CSRF 거부를 실제 HTTP로 확인한다.
부모는 두 새 티켓의 scalar·라벨 연결·서로 다른 ID와 한 번씩의 durable add audit를 DB에서 독립적으로 검사한다.
`helpdesk_bulk_tickets`와 `generated_bulk_tickets_wire` receipt가 필수다. Wire 검사는 큰 int64 ID/라벨, 배열·필수
필드의 shape, 잘못된 null/타입, 명시적 request/response Validate의 cardinality와 500의 단일 전송을 구별한다.
생성 encoder/decoder가 모든 schema Validate를 암묵적으로 실행한다고 가정하지 않는다.

여러 티켓 수정은 `PATCH /api/tickets/bulk/`의 typed `TicketBulkPatch` 배열을 사용한다. 역순으로 제출한 두 행의
서로 다른 partial mask·생략/null/빈 라벨·id-only 무변경, 잘못된 두 번째 항목·중복 ID·누락/외부 티켓·라벨·UUID
고유성·조회 전용 권한·CSRF를 실제 HTTP로 검사한다. 부모는 생성과 수정의 최종 scalar·JSON/digest·라벨과 정확한
add/change audit를 독립적으로 읽어 확인한다. `helpdesk_bulk_ticket_updates`와 `generated_bulk_ticket_updates_wire`
receipt가 모두 필수다. Wire 검사는 2^53 밖과 MaxInt64 ID·명시적 false/빈 값 대 생략·빈 라벨 배열·잘못된 성공
응답과 request Validate의 ID/cardinality, 고정 500 응답의 단일 전송을 구별한다. Synthetic 응답은 실제 DB의
rollback 증거가 아니며 양 DB의 실패/경쟁은 Helpdesk 검사가 소유한다.

우선순위 명령은 `POST /api/tickets/raise-priority/`의 required `TicketPriorityRaise.ids` 배열을 사용한다.
독립 client는 Low/Normal/NULL/Urgent의 실제 상승·반복 무변경·역순 응답·다른 필드 보존, 중복/잘못된 선택과
누락/외부 Category·조회 전용 권한·CSRF의 전체 거부를 확인한다. 부모는 네 행의 최종 Urgent와 각각 2/1/2/0개
change audit 및 최초 add audit를 직접 조회한다. `helpdesk_priority_raise`와 `generated_priority_raise_wire` receipt가
필수다. Wire 검사는 큰 key/기존 int64 극값·required 응답·명시적 개수/ID Validate와 500의 단일 전송을 검사한다.
선택 원소의 중복 거부는 실제 서버 검사이며 JSON Schema의 정수 범위와 구별한다.

TicketLabel의 독립 client는 두 endpoint의 scope·pair 중복·PUT/PATCH 생략·read-only 권한·CSRF와 연결 CRUD를 호출한다.
ServiceReport가 있는 Ticket의 삭제가 링크를 보존하는지 확인한 뒤, Ticket/Label 삭제가 링크만 CASCADE로 정리하는지 검증한다.
부모는 원래 Ticket/Label/Category, 외부 Category의 링크와 선택 범위의 유지 링크를 실제 DB에서 별도로 확인한다.
추가 view 권한의 개별 거부와 저장 중 scope 변화/실패·unknown outcome은 Helpdesk 양 DB HTTP 테스트가 소유한다.

Ticket.labels는 optional int64 배열 입력과 required non-null 배열 응답이다. 고정 ogen의 nil slice는 요청 생략,
non-nil 빈 slice는 `[]`다. 실제 HTTP에서 생성·중복 제거·labels-only PATCH·PUT/PATCH 생략·빈 배열 해제,
retained through ID와 외부 Category 전체 거부·권한·CSRF를 확인한다. 부모는 최종 scalar와 정확한 through 행 집합을 직접 조회한다.
별도 wire 검사는 2^53 밖 정수의 exact bytes와 응답 누락/null/문자열·소수·범위 초과 원소 거부를 확인한다.
`helpdesk_ticket_collections`와 `generated_collection_wire` receipt는 각 실제 경로가 끝난 뒤에만 게시하며 부모가 필수로 확인한다.

Helpdesk priority는 nullable integer enum 입력을 사용한다. 생성된 request enum과 별도 int64 response를 확인하고,
허용값·null·생략의 실제 HTTP 왕복, enum을 cast한 잘못된 입력의 서버 거부, 기존 목록 밖 값·int64 극값의 응답 decode를 검사한다.
생성된 encoder는 `Validate()`를 자동 호출하지 않으므로 서버 검증이 별도로 필요하다.

Identity의 Session/Bearer profile은 별도 생성 패키지이며 같은 영속 SQLite 선택 계정 저장소를 호출한다.
`conformance/identityfixture`의 명시적 AccountRole·전체 host 그래프와 typed 정책으로 첫 계정/domain을 생성하고,
`NewAccountRuntime`의 AccountManagement/Catalog를 `identityapi.NewManagement`의 22개 경로에 연결한다.
요청은 `fields`와 `credential`을 구분한다. 생성은 201, 수정·password·삭제는 200의 확정 ID/revision과 Revision header를
먼저 검사하고, 필요한 표현은 별도 상세 조회로 대조한다. 자기 비활성화는 성공 receipt 뒤 session 거부를 확인한다.

Session client는 페이지·Unicode username·unique 오류·PUT 기본값과 collection 생략/빈 배열/no-op,
required/stale revision·권한/CSRF·비밀번호 교체·사용하지 않은 session 폐기를 검사한다. Permission/Group 삭제의
직접 owner revision, 호스트 PROTECT/CASCADE/SET_NULL, 계정/그룹/권한 이력의 순서·action·변경 필드·시각도 확인한다.
Bearer client는 같은 현재 domain의 CRUD·typed condition과 인증 challenge를 검사하며, Session client가 actor를
비활성화한 뒤에도 원래 superuser snapshot을 반환하는 verifier로 현재 DB 권한 검사를 확인한다.
부모는 별도 selected runtime과 native ORM으로 최종 계정·password whitespace·정확한 관계/host 행·session·domain audit와
최초 ownership receipt 보존을 대조한다. 두 실제 사용 session은 HTTP 로그인으로 수립하며 사용하지 않은 session은
명시적으로 seed한다. 고정 Bearer verifier는 제품 token issuer가 아니다.

Identity의 email 입력은 모델 EmailField의 254자 제한과 고정 이메일 문법을 사용한다. Session/Bearer client는
공백 있는 주소의 정리와 선택 email 역할의 domain 소문자 변환, 잘못된 주소·길이 초과의 생성/PATCH 거부를 확인한다.
기존의 문법상 잘못된 주소는 응답에서 그대로 읽으며 거부된 요청이 그 값·revision·감사 이력을 바꾸지 않는지 검사한다.
OpenAPI는 입력 정리 뒤 정책을 extension으로 기술하고 저장된 출력에 이메일 문법을 다시 강제하지 않는다.
생략 기본값도 extension으로 남겨 생성 client가 검증되지 않은 서버 기본값을 임의로 제출하지 않게 한다.

Identity의 required password 입력은 nullable string이다. Session client는 explicit null로 active User를 생성하고,
기존 사용자의 반복 disable과 password 복구를 호출한다. Bearer client도 disable을 실제 서버에 요청한다.
부모는 사용 불가 User의 현재 Resolve·비밀번호 거부와 복구 User의 공백 보존, 정확한 revision/session/audit를 별도로 확인한다.
Wire에서는 null, zero-value의 빈 문자열, 공백 있는 문자열을 구분하고 unknown 응답을 한 번만 전송한다.
Password 명령은 `credential.password`의 nullable string을 사용하며 서버가 required/length/type과 typed 강도 정책을 검사한다.

Identity의 `If-Revision`/`Revision` header는 required int64이고 각각 변경 가능한 양수 범위와 저장 가능한 양수 범위다.
별도 wire 검사는 canonical string 경로와 2^53 밖 ID/revision/collection의 정확한 정수 전송을 확인한다. 선택 상세의 required collection과 쓰기 receipt의 required ID/revision·header 오류도 거부한다.
412/428/503 응답은 typed 오류이며 한 번만 전송된다. 이 synthetic 503은 실제 서버의 unknown outcome 증거가 아니다.
선택 관리 owner의 rollback/unknown·양 DB 검사는 `internal/accountstoretest`와 각 DB root가 소유한다.
새 client는 SQLite HTTP와 별도 client process 경계의 증거이며 PostgreSQL client나 server process restart 증거는 아니다.

Account Session client는 권한 없는 일반 사용자가 제품 login Form과 CSRF를 제출해 직접 session을 수립한다.
Generated CSRF/password API로 old-password/policy/CSRF 오류, 같은 원문의 두 변경, required replacement cookie와
other-session 폐기를 확인하고 제품 logout을 제출한다. 이어서 새 익명 jar로 CSRF bootstrap과 같은 공개 응답의 reset request를
보내며, fixture-only capability로 실제 Memory sender의 메일을 읽는다. 제품 email URL의 token-free redirect/confirmation을
거쳐 generated proof/completion을 호출한다. Root request는 session security callback을 부르지 않고, proof/completion만
opaque session cookie를 전송한다. CSRF/origin refusal, policy 오류, cookie 회전·HttpOnly·독립 CSRF pair 보존,
proof replay 거부·자동 로그인 없음과 no-store/no-referrer를 검사한다. 제품은 메일 조회 경로를 제공하지 않는다.
부모는 별도 runtime의 최종 reset password, revision 4, 보존된 last_login, unused-session 폐기·foreign-session 보존과
일반 계정의 최초 생성 audit와 정확한 세 password change audit, 최초 domain ownership 보존을 확인한다. 고정 synthetic 503은 typed unknown/no-retry만 검사하며 실제 native rollback/unknown HTTP는
양 DB 선택 계정 suite가 소유한다. Safe generated proof GET이 CSRF cookie를 보내지 않으면 새 pair를 받을 수 있으므로,
완료 전후 비교는 마지막 proof 응답에서 받은 pair를 기준으로 한다.

## 현재 소스에서 문서 내보내기

저장소 루트에서 실행한다. `-out`은 존재하지 않는 경로 또는 빈 디렉터리여야 하고, symlink나 기존 파일이 있는 디렉터리는 거절한다.
부모 디렉터리는 미리 존재해야 한다.

```sh
schema_update_dir="$(mktemp -d "${TMPDIR:-/tmp}/godj-openapi-update.XXXXXX")"
go run ./api/openapi/consumertest/testdata/export -out "$schema_update_dir/specs"
```

명령은 실제 API adapter와 builtin authentication profile에서 `articlebearer.json`, `articlesession.json`, `articlev2session.json`,
`helpdesksession.json`, `identitysession.json`, `identitybearer.json`, `accountsession.json`을 구성한다. 격리된 메모리 SQLite와 실제 선택 계정 owner를 사용한다. Runtime 생성의 제한된 dummy hash 준비 외에 서버·migration·credential 검증·권한 callback·메일 전송을 실행하지 않는다.
일곱 문서의 구성이 모두 성공한 뒤 파일을 쓰며 기존 파일은 덮어쓰지 않는다. 파일 쓰기 자체가 실패하면 해당 임시 디렉터리를
확인한 뒤 새 빈 디렉터리에서 다시 실행한다. `testdata` 아래의 유지보수 명령이므로 기본 `go test ./...` 대상에는 포함되지 않는다.

## 검토할 생성물 준비

다음은 위 셸의 `schema_update_dir`을 이어서 사용한다. 원본 client module은 검토가 끝날 때까지 변경하지 않는다.

```sh
schema_repo_dir="$(pwd)"
schema_client_dir="$schema_repo_dir/api/openapi/consumertest/testdata/client"
make api-client-dependencies
cp -R "$schema_client_dir" "$schema_update_dir/client"
cp "$schema_update_dir/specs/"*.json "$schema_update_dir/client/specs/"
mkdir "$schema_update_dir/generated"

(
  set -eu
  cd "$schema_update_dir/client"
  export GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly
  for profile in articlebearer articlesession articlev2session helpdesksession identitysession identitybearer accountsession; do
    schema_config=ogen.yml
    if [ "$profile" = articlev2session ]; then schema_config=ogen-articlev2.yml; fi
    go tool ogen -loglevel warn -config "$schema_config" \
      -target "$schema_update_dir/generated/$profile" -package "$profile" "specs/$profile.json"
    rm -rf "$schema_update_dir/client/$profile"
    cp -R "$schema_update_dir/generated/$profile" "$schema_update_dir/client/$profile"
  done
  go build -o "$schema_update_dir/consumer" ./cmd/consumer
)

cmp "$schema_client_dir/go.mod" "$schema_update_dir/client/go.mod"
cmp "$schema_client_dir/go.sum" "$schema_update_dir/client/go.sum"
cmp "$schema_client_dir/ogen.yml" "$schema_update_dir/client/ogen.yml"
cmp "$schema_client_dir/ogen-articlev2.yml" "$schema_update_dir/client/ogen-articlev2.yml"
diff -ru "$schema_client_dir/specs" "$schema_update_dir/client/specs"
```

`diff`의 종료 코드 1은 차이가 있다는 뜻이다. 일곱 generated package도 각각 `diff -ru`로 비교하여
operation·필드·null/생략·응답 타입의 변경이 의도와 맞는지 확인한다. 생성 파일을 직접 고쳐 차이를 맞추지 않는다.
새 API 의미에 따라 `cmd/consumer`의 HTTP 호출이나 확인 항목을 바꿔야 한다면 그 변경도 별도로 구현하고 검토한다.
생성기·의존성 버전 변경은 이 문서 갱신과 구별해서 `go.mod`·`go.sum`·`ogen.yml`을 검토한다.

## 확정한 파일 반영과 검증

검토를 마친 뒤 아래 명령은 문서 일곱 개와 generated package 일곱 개만 반영한다.
기존 package 안에 예상하지 않은 파일이나 symlink가 있으면 중단한다. 생성기가 제거한 파일도 반영되도록 package를 교체한다.

```sh
python3 - "$schema_client_dir" "$schema_update_dir/client" <<'PY'
from pathlib import Path
import shutil
import sys

destination, candidate = map(Path, sys.argv[1:])
profiles = ('articlebearer', 'articlesession', 'articlev2session', 'helpdesksession', 'identitysession', 'identitybearer', 'accountsession')
for root in (destination, candidate):
    for profile in profiles:
        package = root / profile
        if package.is_symlink() or not package.is_dir():
            raise SystemExit('expected a regular generated package directory')
        files = list(package.iterdir())
        if not files or any(p.is_symlink() or not p.is_file() or not p.name.endswith('_gen.go')
                            or not p.read_bytes().startswith(b'// Code generated by ogen, DO NOT EDIT.\n') for p in files):
            raise SystemExit('generated package contains an unexpected file')
        schema = root / 'specs' / (profile + '.json')
        if schema.is_symlink() or not schema.is_file():
            raise SystemExit('expected a regular schema file')
for profile in profiles:
    shutil.copyfile(candidate / 'specs' / (profile + '.json'), destination / 'specs' / (profile + '.json'))
    shutil.rmtree(destination / profile)
    shutil.copytree(candidate / profile, destination / profile)
PY

git diff --check
go test -run '^$' ./api/openapi/consumertest
```

위 로컬 명령은 최소 compile만 확인한다. 생성물·소비자·문서를 함께 commit하고 PR에 push하여 전체 CI를 실행한다.
CI integration target의 normal/race/CGO=0이 갱신한 문서·고정 생성기·정확한 파일 집합과 독립 module·실제 HTTP/DB를
함께 확인한다. 새 본문의 실제 실행과 source별 결과는 TEST_EVIDENCE에 기록한다.

Client 실패는 소스에 선언된 고정 단계명으로 진단한다. 전체 context가 종료됐으면 정해진 deadline/cancel 상태만
덧붙이며 부모는 정확한 조합만 인정한다. 요청 URL·인증정보·응답 body나 임의의 오류 문자열은 진단에 추가하지 않는다.
Child의 각 독립 flow는 normal/CGO=0 45초, race 2분 한도를 가지며 뒤 flow가 앞 작업의 사용 시간을 물려받지 않는다.
같은 fixture를 이어 쓰는 Helpdesk는 scalar·collection·report·preview별 검사에 이 한도를 각각 적용한다.
유한 초기 요청과 마지막 원본 대조는 요청별/전체 기한을 따르며, 전체 Helpdesk를 또 하나의 2분 기한으로 감싸지 않는다.
개별 HTTP 요청의 10초 한도를 유지하고 전체 child에는 각각 5분/10분 상한을 적용한다. 부모의 생성·빌드는 5분,
실행·회수는 child 상한보다 30초 긴 별도 기한이다. 어떤 flow의 기한 실패도 부분 receipt를 게시하지 않으며
현재 flow의 context 원인과 고정 실패 단계만 진단한다. 전체 완료 영수증과 부모의 native DB 대조를 모두 요구한다.

Duration은 canonical `[days ]HH:MM:SS[.ffffff]` string·pattern·length와 nullable branch를 사용한다.
음수·SQLite int64 양 끝·소수초·생략/null의 실제 HTTP와 DB, required response와 request.Validate를 독립 client로 확인한다.
서버의 더 넓은 duration input grammar와 생성 client의 canonical string 계약은 구분한다.

Float는 finite number/double과 명시적 min/max를 사용한다. Client는 실제 HTTP에서 극값·subnormal·소수·생략/null을 왕복하고
별도 wire에서 signed zero와 numeric bit roundtrip, 누락/잘못된 응답, 명시적 request.Validate의 non-finite 거부를 확인한다.
실제 SQLite의 zero sign 정규화 및 숫자 equality에 따른 no-op은 별도로 검사한다.

Decimal은 모델의 precision·scale을 반영한 fixed-scale string·pattern·length와 nullable branch를 사용한다.
Client는 비용의 양 끝값·소수·생략/null·PUT/PATCH를 실제 HTTP·DB로 확인한다. 별도 wire에서 문자열 정확도,
required response 누락·숫자/잘못된 문자열 거부와 명시적 request.Validate를 확인한다. 서버는 exact JSON 숫자도 받으며
초과 scale을 반올림하지 않고 거부한다. SQLite의 zero sign 정규화와 numeric no-op도 검증한다.

JSONField는 임의 JSON과 완전한 응답의 required presence를 기술한다. 고정 ogen은 `jx.Raw`를 생성하며 nil/빈 bytes는
요청 생략, `null` bytes는 명시적 null이다. Client는 큰 정수·긴 소수·overflow/underflow exponent를 float 변환 없이 왕복하고,
빈 key·nested object/array·JSON을 담은 문자열·PUT/PATCH 생략·null을 실제 HTTP와 SQLite DB로 확인한다.
Duplicate key·NUL·surrogate·깊이 초과에 대한 서버 거부와 required response의 누락/문법 오류도 검사한다.
Raw 값은 서버 validation의 대체가 아니다. 모델의 HTML escape 정규화와 HTTP JSON의 문자열 escaping 차이는 구분한다.
새 JSON 필드 때문에 생성 Ticket이 Go-comparable이 아니므로 client는 JSON bytes를 포함한 모든 필드를 비교한다.

BinaryField 출력은 `contentEncoding: base64`의 문자열과 nullable branch를 사용한다. Pattern·문자 수 한도는
base64로 인코딩된 JSON 문자열을 검사한다. 디코딩된 byte 한도와 pad-bit 정책은 `x-godj-binary`에 명시하며 서버가 검사한다.
`format: byte`로 디코딩된 slice에 문자열 제약을 잘못 적용하지 않는다. Helpdesk의 서버 소유 payload 지문은 응답에만 존재한다.
독립 client는 생성 요청 타입의 입력 제외, NULL/빈 바이트/비 UTF-8/기존 길이 초과 출력과 누락·잘못된 base64 거부를 확인한다.
실제 HTTP 생성·수정 후 저장 JSON의 숫자 token·정렬·HTML escaping을 표준 라이브러리로 재구성해 SHA-256을 대조한다.
부모는 최종 DB의 저장 JSON과 지문을 별도로 읽는다. 필수 receipt는 `helpdesk_session_binary_digest`와 `generated_binary_wire`다.

ServiceReport client는 별도 model component와 7개 operation을 실제 HTTP로 소비한다. 200/null reverse 부재와 404 Category scope,
생성 기본값·중복/invalid_choice 진단·self update·PUT 재할당·PATCH omission·읽기 전용 principal·DELETE CSRF/204를 검사한다.
종료 시 보고서 행은 없고 기존 Ticket/Category 값은 그대로인지 parent process가 확인한다. Client의 고정 실패 단계만
checked-in `fail("stage")` literal과 정확히 일치할 때 진단에 표시하며 그 외 stderr/transport/input 값은 계속 숨긴다.

Helpdesk URL 입력은 정리 전 문자열을 그대로 보내고 서버에서 공백을 제거한다. 스킴 추론은 없으며 기본 저장 길이는 200자다.
`x-godj-url`/정규화 metadata는 이 경계를 설명하고 응답은 URL grammar를 강제하지 않는다.
Client는 생성·PUT/PATCH·생략/blank/null·IDN/대소문자·잘못된 입력의 거부와 기존 값 보존을 HTTP로 확인한다.
별도 wire 사례는 기존 잘못된 문자열의 decode, required/null/type/길이를 검증하고 부모가 최종 DB를 직접 확인한다.
필수 receipt는 `helpdesk_session_url_values`와 `generated_url_wire`다.


Article Session/Bearer client는 Unicode slug의 padding 입력, 문법·길이·중복 거부 뒤 저장값 보존,
PUT/PATCH 생략, 명시적 null/빈 문자열을 서버에서 확인한다. 세 개의 현재 Article migration을 적용한 뒤 실행하며
부모는 남겨 둔 Article의 정확한 slug와 다른 필드를 독립 DB 조회로 확인한다.
Wire 검사는 nullable 출력의 누락/잘못된 타입/초과 길이를 거부하고 기존 잘못된 문법의 출력은 보존한다.
입력은 원문을 전달하며 `x-godj-slug`·정리 metadata를 client 쪽 재작성으로 바꾸지 않는다.


티켓 경로의 ServiceReport PUT은 독립 생성 client로 201 생성·200 갱신/무변경·기본 completed=false·동일 ID와
관계 유지·범위/권한/CSRF/필수 입력 거부를 확인한다. 부모는 남은 보고서 한 개와 정확한 add/change audit 두 개를
직접 조회한다. 별도 wire 검사는 두 success type, 2^53 밖 ID와 path, 필수 report/created 및 nested 필드 오류,
500의 단일 전송을 확인한다. 필수 receipt는 `helpdesk_report_save`와 `generated_report_save_wire`다.

우선순위 업무 요약의 독립 client는 실제 저장 결과로 예상 그룹을 별도 계산해 nullable/기존 정수 값·조건부 건수·HAVING·
빈 페이지의 총수·ViewTicket 조회를 확인한다. 실제 schema를 고정 ogen으로 생성하며 `TicketSummary.priority`를 쓰기용
선택지 enum으로 좁히지 않는다. 별도 wire 사례는 필수 nullable 키, exact int64 양 끝값, 숫자/배열/페이지 경계와
storage 오류의 단일 요청 처리를 검증한다. 합성 wire 응답은 native DB 검증으로 계산하지 않는다.

요약의 `closed`와 `open_basis_points`는 required int64다. 독립 client는 보관한 Ticket 응답에서 닫힌 수와
정수 basis point를 표준 라이브러리로 계산해 대조하며, `min_open_basis_points`의 6666/6667 경계·0..10000 범위와
필터 뒤 total/행을 확인한다. Wire 검사는 필수 필드 누락·NULL/소수·범위 초과와 query echo 오류를 별도로 거부한다.
Client는 실제 export schema와 고정 ogen으로 다시 생성하며 native HTTP 검증 상태는 TEST_EVIDENCE를 따른다.

버전별 Article 소비자는 세션으로 `/api/v2/openapi.json`을 읽고, 그 문서와 일치하는 설정에서 목록 GET 하나를 생성한다. 두 번째 페이지까지 필수 `page`·`page_size`, 행과 버전별 링크를 검사한다. 상세·쓰기 경로는 기존 SDK와 두 DB의 네이티브 API 검증이 담당한다. [생성 범위](testdata/client/ogen-articlev2.yml) · [외부 클라이언트](testdata/client/cmd/consumer/article_version.go)
