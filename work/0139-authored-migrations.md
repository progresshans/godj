# GDJ-0139 프로젝트가 작성하는 마이그레이션

M1은 데이터가 있는 앱에서 모델과 데이터를 바꾸고, 실패하거나 재시작해도 실제 DB와 적용 이력을 일치시킨다. 초기 개발 기준은 [`main@cad77e68`](https://github.com/progresshans/godj/commit/cad77e68615a6b031ecdf162d310e65285b075fe)다. [전체 M1 요구와 선행 작업](../docs/EXECUTION_PLAN.md#m1의-첫-구현과-검증)

## 통합한 기능

[PR #20](https://github.com/progresshans/godj/pull/20)의 `RunSQL`은 매개변수를 드라이버에 바인딩하고 하나의 migration 트랜잭션에서 순서대로 실행한다. 여러 문장 중 실패한 뒤의 롤백, 재접속·재시도, 역방향 무동작과 비가역 처리, 공개 CLI의 SQL 미리보기를 양 DB 및 외부 프로젝트에서 확인했다. [실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-명시적-sql)

[PR #21](https://github.com/progresshans/godj/pull/21)에서 물리 연산과 역사 상태를 따로 선언하는 `SeparateDatabaseAndState`를 통합했다. 다음 migration의 데이터 함수, 물리 전용 테이블과 상태 전용 모델 채택, 다른 앱의 외래 키와 중첩 연산의 역방향을 검증했다. [실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-물리-변경과-역사-상태)

[PR #22](https://github.com/progresshans/godj/pull/22)에서 수동 DDL로 열을 추가한 직후 같은 트랜잭션의 데이터 함수와 모델 연산이 그 열을 사용하도록 통합했다. 잘못된 중간 스키마, 취소·오류의 전체 롤백, 지연 외래 키의 커밋 시점과 중첩 그룹의 순서를 다룬다. [사용 예](../docs/DEVELOPER_EXPERIENCE.md#물리-변경과-역사-모델-상태를-따로-선언하기) · [실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-트랜잭션-중간-스키마-확인)

[PR #23](https://github.com/progresshans/godj/pull/23)은 직접 관리하는 SQL, 고정 테이블을 유지하는 상태 전용 변경에서 이전·새 모델 이름의 유효 구간을 구분한다. 외래 키를 가진 앱이 한쪽 구간에서만 행을 읽어도 양방향의 물리 테이블과 논리 대상이 일치해야 한다. [프로젝트 사용 예](../docs/DEVELOPER_EXPERIENCE.md#한-마이그레이션에서-모델-이름-변경-전후의-행-읽기) · [관측과 실행](../docs/status/TEST_EVIDENCE.md#m1의-이름-변경-전후-역사-모델)

## 수용 결과

main 커밋 `1f3445f2`에서 아래 네 조건의 네이티브 DB·외부 CLI·Django 관측을 대조해 M1을 수용했다. [검증 환경과 원본](../docs/status/TEST_EVIDENCE.md#m1의-main-통합-검증)

| 수용 조건 | 실제 소비자와 확인할 값 |
|---|---|
| 채운 데이터의 모델·필드·관계·제약 변경 | [공개 마이그레이션](../internal/migrationdefaulttest/data.go)과 [다른 앱의 참조](../internal/migrationdefaulttest/model_rename.go)에서 행, 원래 키, 중간 테이블, FK·고유 제약을 고정 Django 관측과 대조한다. |
| 정의·계획·적용 이력 | [정의 해시](../migrations/definition/digest.go), [SQLite 명령](../conformance/projectmigratetargetproduct/product_unix_test.go), [PostgreSQL 명령](../conformance/projectmigratetargetproduct/postgres_unix_test.go)에서 읽기 전용 미리보기와 다른 프로세스의 적용 후 재계산을 확인한다. |
| 실패·재개·역방향 | [네이티브 오류 주입](../internal/migrationgraphtest/field_removal.go)은 실제 커밋 후 응답 유실을 모사한다. 재접속 후 행·기록·revision과 재시도를 확인하고, 공개 실행의 중간 실패에서 앞서 커밋된 범위가 보존되는지 대조한다. |
| 수동 SQL·데이터 함수 | [중간 스키마](../internal/migrationdefaulttest/catalog_phases.go)와 [이름 변경](../internal/migrationdefaulttest/authored_rename.go)의 필수 하위 실행, 양 DB의 관측 원본과 외부 CLI의 실제 갱신을 확인한다. |

[다음 작업 A2](0140-api-clients-and-routing.md)에서는 응답 필드의 생략과 명시적 null을 HTTP·OpenAPI·클라이언트로 추적한다. DB adoption·repair·fake·squash와 다중 DB는 [M2](../docs/EXECUTION_PLAN.md)에 배정돼 있다.
