# GoDj 제한과 기본값 검토

2026-12-14에 [검토 전 소스](https://github.com/progresshans/godj/tree/d459e187347b20f1722197c673e9ed84f5360ca2)를 기준으로 조사했다.
[설계 판단 기준](../DEVELOPMENT_CRITERIA.md#제한의-근거와-책임)을 적용한 결과다. 표의 숫자는 당시 코드에서 확인한 값이다.
이 문서 자체가 새 한도를 정하거나 모든 수치의 적정성을 승인하지 않는다.

## 범위와 판정

Git이 추적한 Go 파일 3,605개를 빌드 태그와 무관하게 구문 분석했다. 테스트 1,670개와 생성물 297개를 분리하고,
관측기·도구·테스트 보조 코드 467개와 예제 113개를 구분했다. 남은 1,058개에서 이름 있는 상수와 변수, 직접 비교,
구조체 기본값, 길이·시간 제한 호출과 슬라이스 경계를 조사했다. 수치가 등장하는 모든 줄을 독립 정책으로 세지 않았다.
한 정책을 전달하는 여러 곳은 함께 읽고, 생성된 앱과 SDK에 전파되는 값은 원본 템플릿·런타임과 대조했다.

재검토할 때는 `git ls-files '*.go'`의 파일을 `go/parser`로 읽고 `ast.IsGenerated`로 생성물을 구분한다.
`Max`·`Limit`·`Budget`·`Depth`·`Timeout` 같은 이름 외에도 `len`·`RuneCountInString` 비교, `1 << n`,
`LimitReader`·`WithTimeout` 호출, 입력 검증에서 반환하는 오류를 확인한다. [차이 원장](../DEVIATIONS.md)과
[DB별 제약](../BACKEND_MATRIX.md)을 대조한다. 동적으로 주입되는 앱 정책, 외부 서비스의 운영 설정과
각 한도의 최적 수치는 정적 조사만으로 확정할 수 없다.

## 정상 조회를 제한하던 두 정책

| 기존 제한 | 판정과 근거 | 계속 확인할 실패 |
|---|---|---|
| [반복과 채움](../adr/0090-query-update-and-scalar-expressions.md#문자열-반복과-채움)의 결과마다 1 MiB | **제거**. Django가 허용하는 중간값과 저장까지 거부했다. PostgreSQL 내장 함수의 크기 검사를 활용하고 SQLite에서는 Go 할당 전 엔진 최대 길이와 대조한다. | 크기 연산 오버플로, 잘못된 TEXT, 범위 밖의 정수, 조회 중 마지막 행 오류, 캐시 오염, 갱신 실패 후 원문 보존 |
| [계산 열 이름](../../query/annotation.go)의 ASCII 및 128바이트 | **제거**. 문자열은 조회 안에서 참조를 찾는 키이고 SQL 별칭은 별도로 생성한다. 유니코드 문자와 긴 이름을 그대로 구분한다. | 빈 이름, 숫자로 시작하는 이름, 잘못된 인코딩, 필드·관계 충돌, 다른 조회의 참조와 같은 접두사의 두 열 |

[독립 비교 입력과 판정](../../conformance/runners/django/related_expression_reference/README.md) · [실행 기록](../status/TEST_EVIDENCE.md#조회-문자열의-크기와-이름)

## 작업량을 제한하거나 실행 환경에 맞추는 값

| 소유 영역 | 판정 | 근거와 바꿀 때 확인할 사항 |
|---|---|---|
| [조건](../../query/expression.go)·[스칼라](../../query/scalar.go) 깊이 64, 노드 1,024, [SQL](../../db/internal/queryplan/scalar.go) 4 MiB | 유지 | 재귀·재전개·SQL 조립의 비용을 제어한다. 같은 식을 여러 번 참조할 때의 전체 노드와 합산 오버플로를 검사한다. 수치 조정에는 컴파일 메모리와 DB 파서 경계를 함께 본다. |
| [명명](../../query/annotation.go) 128개, 정의 1,024개, [파생 조회](../../query/derived.go) 65,536노드, [결과 단계](../../query/result_reference.go) 32 | 유지 | 재정의해도 이전 참조와 조건을 보존한다. 이름 하나의 길이와 누적 이력의 비용을 분리한다. |
| [관계](../../query/relation.go) 64단계, [미리 읽기](../../orm/select_related_target.go), [잠금](../../query/row_lock.go) | 유지 | 경로 순회와 조인·잠금 대상 확장을 제어한다. 순환과 중복 경로, backend별 실제 조인 수와 잠금 대상을 대조한다. |
| [일괄 생성](../../orm/bulk_create.go)·[수정](../../orm/bulk_update.go), [SQLite](../../db/sqlite/bulk_insert.go) 32,766, [PostgreSQL](../../db/postgres/bulk_insert.go) 65,535개 매개변수 | 유지 | 드라이버별 매개변수 예산과 열 수로 문장을 나눈다. 같은 트랜잭션에서 순서·행 수·실패 원자성을 지킨다. |
| [역방향](../../orm/reverse_prefetch.go)·[다대다](../../orm/many_to_many_prefetch.go) 999개, [Get](../../orm/get.go) 21행 | 유지 | 단일 배치 API는 서로 다른 키가 999개를 넘으면 거부하고, [상위 조회](../../orm/prefetch_reverse.go)는 배치를 나눈다. Get은 단건 조회에서 중복을 판정한다. |
| [SQL 식별자](../../db/postgres/compiler.go)·[SQLite 삽입 그래프](../../db/sqlite/insert_graph.go) | 유지 | 물리 이름의 충돌과 원자적으로 실행할 문장의 열 수 제약을 해당 backend에서 처리한다. |
| [날짜](../../calendar/)·[시각](../../clock/)·[기간](../../duration/duration.go)·[정확한 숫자](../../decimal/decimal.go)·[시간대](../../internal/zonerules/) | 유지 | 표현 범위, 정밀도, 유효한 달력과 변환 비용을 구분한다. 반올림·범위 밖·DST·역직렬화 실패를 보존한다. |
| [마이그레이션 정의](../../migrations/definition/limits.go) 1 MiB·묶음 16 MiB, [역사 상태](../../migrations/loaded_definition_limits.go)·[실행 의도](../../internal/irresource/) | 유지 | 파일에서 구조를 펼치기 전 합산한다. writer, loader, 변경 계획과 양 DB가 같은 입력을 처리해야 한다. 변경 시 이미 채운 DB의 재생·복구까지 대조한다. |
| [Schema IR 전달](../../internal/projectspec/resources.go)·[생성물](../../codegen/project_snapshot.go)·[게시 복구](../../internal/projectgenerate/journal.go) | 유지 | 선언·직렬화·검증·게시 단계의 크기와 파일 수가 맞아야 한다. 경로 이탈, 불완전한 후보와 프로세스 중단 시 기존 파일을 보존한다. |
| [인증](../../auth/password.go)·[CSRF](../../web/sessionauth/)·[세션](../../sessions/record.go)·[저장 형식](../../systemstate/definition.go) | 유지 | 해시 비용, 키·토큰 길이, 만료, 저장 가능한 바이트를 보호한다. 변경 시 기존 자격 증명 확인, 권한 폐기와 각 저장소의 왕복을 확인한다. |
| [계정 전환](../../account/domain/mapping.go)·[관계](../../identity/model/transition_references.go)·[첫 계정](../../project/firstaccount/command.go) | 유지 | 매핑 누락·중복, 전환 중 부분 성공과 입력 과다를 막는다. 파일·관계·감사 값이 있는 실제 계정으로 실패 뒤 상태를 확인한다. |

## 앱이 조정할 수 있는 값

| 영역 | 현재 선택과 판정 |
|---|---|
| [웹](../../web/api.go)·[서버](../../web/server.go) | 응답 1 MiB와 스트림 32 MiB는 기본값이다. 응답을 게시하는 경계와 서버 시간 설정을 사용한다. ORM 중간값에 복제하지 않는다. |
| [API 요청](../../api/parser.go)·[JSON 직렬화](../../serializers/json.go) | 본문 기본 1 MiB, 최대 8 MiB와 파서의 깊이·값 수 제한을 구분한다. 기존 설정으로 요청별 정책을 적용한다. 단일 문자열과 전체 문서의 한도가 다르므로 [TypeScript 런타임](../../api/openapi/typescript/runtime.ts)도 함께 확인한다. |
| [업로드](../../uploads/multipart.go)·[이미지](../../uploads/image.go) | 기본 본문 32 MiB·파일 16 MiB와 디코딩 후 픽셀 수는 역할이 다르다. 앱의 크기 설정과 할당 전 검사를 유지하고 중간 파일 회수도 검사한다. |
| [저장소](../../storage/names.go)·[S3](../../storage/s3/) | 파일 크기·이름 재시도·버퍼·요청 시간은 해당 설정을 사용한다. 경로 길이, 게시 결과 유실과 중복 저장 위험을 구분한다. |
| [세션 수명](../../sessions/manager.go)·[메모리 저장소](../../sessions/memory.go)·[감사 보존](../../admin/audit.go) | 만료 정책과 보관 용량은 저장소별 설정을 사용한다. 정리 중 활성 세션이나 권한 이력을 유실하지 않아야 한다. |

## 별도 동작 변경이 필요한 후보

아래 항목은 현재 상한을 유지한 채 책임과 수치를 재검토할 대상으로 분류했다. 관련 영역을 바꿀 때 확인할 구체적인 조건이다.

| 후보 | 조정하기 전에 검증할 사항 |
|---|---|
| [Admin 목록·검색](../../admin/registry.go), [관계 선택](../../forms/model/relation_choices.go), [API 페이지](../../api/page.go)의 100건과 검색어 256바이트 | 목록과 관계 검색의 offset·검색어, API의 결과 수를 각각 검토한다. DB 페이지 비용, HTML·JSON 크기, 비공개 행 제외와 다음 링크를 대조한 뒤 앱의 페이지 정책으로 분리할지 결정한다. |
| [Admin 등록 모델 256개](../../admin/registry.go), [인라인 8개·행 100개](../../admin/inlines.go), [읽기 전용 필드 64개](../../admin/read_only_fields.go) | 앱 등록 시점의 비용과 외부 입력 처리 비용을 나눠 본다. 인라인은 Formset의 절대 수, 요청 본문, 조작된 행과 권한 검사를 함께 다룬다. |
| [그룹 키 32개·집계 64개](../../query/group.go), [선택 열 2,048개](../../query/result.go), [갱신 대상](../../query/relation_mutation.go) | DB가 처리하는 폭, 후속 표현식의 재전개 비용과 스캔 비용을 따로 측정한다. 분할이 결과·정렬·잠금·롤백 의미를 바꾸지 않는지 본다. |
| [바이너리](../../binaryvalue/value.go)·[모델 JSON](../../jsonvalue/value.go) 각각 1 MiB | [모델 선언](../../schema/ir/normalize.go), DB 쓰기와 읽기, base64 팽창, 정확한 숫자, API·Form·생성 SDK가 연결된다. 과거 데이터와 잘못된 입력을 함께 검증한 뒤 필드별 설정 가능 범위를 판단한다. |
| [메일](../../mail/message.go) 16 MiB·수신자 256명 | 앱의 발송 정책과 제공자 제약을 비교한다. 본문·첨부의 합산 비용, 전송 중단 시 접수 여부와 중복 전송 방지를 보존한다. |
| [OpenAPI 구성요소](../../api/openapi/references.go), [라우터](../../web/router.go), [이벤트 수신자](../../events/event.go), [환경 설정](../../settings/environment.go) | 명세·라우팅 그래프·설정 스냅샷은 시작 비용, 수신자는 발송 중 복사 비용이 있다. 실제 대형 앱에서 생성 시간·메모리·오류 진단을 확인하고 같은 검사를 중복하지 않는다. |
| [CLI 명령](../../project/command/command.go), [모듈 준비](../../internal/gobuild/), [개발 서버](../../internal/projectcheck/) | 운영체제·명령 프로토콜의 표현 범위와 임시 작업 공간·종료 시간 정책을 분리한다. 느린 빌드, 취소, 정리와 이전 정상 서버의 생존을 함께 재현한다. |

이 검토는 새 PR의 상시 선행 조건이 아니다. 새 제약이 필요한 경로만 해당 소비자와 실패 사례로 다시 확인한다.
