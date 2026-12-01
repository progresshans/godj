# 열린 질문

지금 답이 필요한 질문만 유지한다. 과거 조사·phase·CI 이력은 [Git 기록](https://github.com/progresshans/godj/blob/da1bfc524c4f205075fc7fac7f00b437473a5e1f/docs/OPEN_QUESTIONS.md)에 있다.
이미 선택한 개별 단면을 아래의 넓은 미결정 범위 때문에 다시 미구현으로 취급하지 않는다.
각 질문의 담당 작업·해결 시점은 [전체 범위 실행 계획](EXECUTION_PLAN.md)의 의존성·환경 표를 따른다.

| ID | 현재 남은 질문 | 현재 기준 |
|---|---|---|
| Q-010 | 첫 지원 릴리스 이후의 업그레이드 정책 | C1에서 project/app scaffold, 고정 모듈 설치와 도구·runtime·생성 ABI 호환성 검사를 수용했다. 운영 업그레이드는 O1에서 다룬다. |
| Q-011 | 넓은 expression/aggregate/bulk/locking과 background 평가 소유권 | immutable AST와 cache/terminal 의미는 구현됨 |
| Q-012 | M1의 일반 스키마 변경·custom/data operation과 과거 모델의 행 접근, M2의 adoption·repair | 현행 writer는 기본 키가 아닌 필드의 제거와 제한된 속성·관계·제약 변경을 지원한다. 이력을 다시 읽고 revision을 검사하는 실행기와 역사 상태를 M1에서 재사용한다. [M1 착수 범위](EXECUTION_PLAN.md#m1의-첫-구현과-검증) |
| Q-013 | arbitrary target/depth/cycle와 더 넓은 relation expression/projection | AutoField-target FK와 현행 query/cache/delete 단면 구현; OneToOne 선언·migration·single reverse/prefetch·직접 조건·facade typed/dynamic 혼합 eager·forward/reverse 할당은 GDJ-0096에서 ServiceReport 전체 소비자까지 연결·통합 검증; GDJ-0099의 ManyToMany 선언·migration·query/prefetch/streaming과 Ticket 컬렉션 소비자는 구현·영향 검증·Hosted 통합 완료; GDJ-0124 single-valued 관계 표현식·보고서 상태 조회는 source `7afe56f7`의 양 DB·세 모드·전체 Hosted 통합 완료; GDJ-0125 collection field 집계·라벨 사용 현황은 source `fceff454`의 양 DB·세 모드·전체 Hosted 통합 완료; 나머지 관계 범위는 미완료 |
| Q-016 | 초기 지원 목록에 추가할 언어와 소비자, 언어별 배포 환경 | Go 서비스는 고정 ogen으로 생성한 일곱 프로필을 버전 의존성으로 설치해 사용한다. 브라우저는 openapi-typescript로 만든 ES 모듈과 타입 선언을 설치한다. Helpdesk와 Article v2의 독립 앱에서 세션·CSRF, 정수·생략·null, 버전별 행·페이지·요청 제한, 일정의 날짜·마이크로초, Ticket의 JSON 숫자·UUID·Base64와 Identity의 정수 버전 헤더를 검증한다. 추가 언어는 소비자·패키지 형식·실제 실행 기준을 함께 확정한다. [Go 설치·HTTP 근거](status/TEST_EVIDENCE.md#a2의-버전-의존성으로-설치한-go-sdk) · [브라우저 생성과 사용](../api/openapi/typescript/README.md) · [라우팅과 문서 UI 검증 범위](../work/0140-api-clients-and-routing.md) |
| Q-017 | 현재 generated model의 사용성·namespace와 broader relation facade | whole-project publication과 current facade는 구현됨; consumer로 다음 제약을 찾음 |
| Q-019 | SQLite quarantine의 운영 recovery 안내 | single retained handle·새 I/O 거부는 GDJ-0057에서 통합 검증 완료; 자동 복구 미지원 |
| Q-020 | 비협력 writer, 넓은 deployment topology·key distribution | 같은 normalized policy의 cooperative runtime만 지원 |
| Q-021 | token issuance/refresh, OAuth/OIDC/JWT, production BFF | injected Bearer resource-server와 Session 경계는 구현됨 |
| Q-022 | 사용자 정의 계정과 전체 계정 수명의 수용 | 기본·사용자 정의 모델의 그룹 권한 편집과 새 앱의 최초 기동·재시작을 SQLite·PostgreSQL에서 확인했다. I1의 남은 환경별 검증은 요구표에서 추적한다. token/provider는 I2가 담당한다. [I1 요구표](../work/0138-custom-account-lifecycle.md#요구와-실제-소비자) |

## Q-017 — 모델 사용성과 생성물

Schema 선언은 generated model과 분리하고 project가 cross-app relation을 연결한다. 이 결정 자체는 다시 열지 않는다.
새 consumer에서 모델 method·field·relation의 자연스러운 사용, 복사와 cache ownership, Form/Admin/API metadata 연결을 확인한다.
과거 renderer version·파일 개수·companion 이름의 보존을 사용성 목표보다 우선하지 않는다.
안전한 전체 후보 검증과 실패 시 last-good preservation은 유지한다.

## Q-019 — SQLite unknown-outcome retained connection resource policy

첫 미확인 rollback/discard 뒤 retained connection을 하나로 제한하고 같은 Backend의 새 I/O를
`backend_recovery_required`로 닫는 구현이 존재한다. 이미 admitted된 작업과 explicit Close의 경계는
[CONCURRENCY](CONCURRENCY.md#sqlite-raw-transaction과-quarantine), 선택 이유는
[ADR-0057](adr/0057-sqlite-retained-connection-terminal-quarantine.md)에 있다.
GDJ-0057 source `0b8235c`의 전체 platform 검증을 마쳤으며 [Evidence](status/TEST_EVIDENCE.md)에 기록했다.
후속 변경의 검증 범위는 해당 작업의 기록을 따른다. 운영자가 새 backend를 열기 전 DB outcome을 확인하는 안내가 남아 있다.
보관 handle을 무조건 pool에 반환하거나 자동 retry/reopen하는 정책으로 바꾸지 않는다.

## 이미 선택한 기초

Schema IR 단일 원본, codegen/generic/runtime metadata 역할, 선언/generated import graph 분리,
nullable read와 explicit write intent, typed/dynamic AST 수렴, immutable query와 cache ownership,
historical model과 runtime model의 분리는 [ARCHITECTURE](ARCHITECTURE.md)와 해당 ADR에서 확인한다.
새 질문은 현재 코드의 구체적인 동작·실패·consumer 요구에서 출발한다. 과거 work를 읽고 단계 전체를 재개하지 않는다.
