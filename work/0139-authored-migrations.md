# GDJ-0139 프로젝트가 작성하는 마이그레이션

M1은 데이터가 있는 앱에서 모델과 데이터를 바꾸고, 실패하거나 재시작해도 실제 DB와 적용 이력을 일치시킨다. 초기 개발 기준은 [`main@cad77e68`](https://github.com/progresshans/godj/commit/cad77e68615a6b031ecdf162d310e65285b075fe)다. [전체 M1 요구와 선행 작업](../docs/EXECUTION_PLAN.md#m1의-첫-구현과-검증)

## 통합한 기능

[PR #20](https://github.com/progresshans/godj/pull/20)의 `RunSQL`은 매개변수를 드라이버에 바인딩하고 하나의 migration 트랜잭션에서 순서대로 실행한다. 여러 문장 중 실패한 뒤의 롤백, 재접속·재시도, 역방향 무동작과 비가역 처리, 공개 CLI의 SQL 미리보기를 양 DB 및 외부 프로젝트에서 확인했다. [실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-명시적-sql)

## 현재 작업

| 요구 | 확인할 결과 |
|---|---|
| 물리 연산과 상태 연산 | 모델의 논리 필드 `code`와 물리 열 `external_code`를 따로 선언한다. 열을 한 번 추가하고 다음 migration의 데이터 함수에서 기존 행을 갱신한다. |
| 실패·복원 | 두 번째 물리 연산을 실패시킨 뒤 재접속한다. 열·행·적용 기록·revision이 보존되고 수정한 정의로 재시도할 수 있다. |
| 실행 순서와 의존성 | DB 전용 모델을 만들고 상태 전용 연산으로 채택한 뒤 각각 되돌린다. 물리 연산의 FK는 선언한 의존 이력에서 가져온다. |
| 공개 CLI | 외부 프로젝트의 `sqlmigrate`·`sqlmigrate --backwards`에는 물리 SQL만 한 번씩 나타난다. `migrate`·역적용 후 테이블과 행을 직접 확인한다. |

[공개 연산](../migrations/separate.go) · [고정 Django 관측기](../conformance/runners/django/migration_data_fixture/separate_state.py) · [양 DB 제품 테스트](../internal/migrationdefaulttest/separate_state.go) · [검증 상태](../docs/status/TEST_EVIDENCE.md#m1의-물리-변경과-역사-상태)

## 다음 작업

수동 DDL로 바꾼 테이블을 **같은 migration**의 후속 모델 스키마 연산이나 데이터 함수가 사용할 때에도 하나의 트랜잭션을 보존하는 사례를 다룬다. 현재 하나의 migration은 처음부터 끝까지 이어지는 물리 모델의 이력을 봉인한다. 모델 연산 사이에서 수동 DDL이 열을 추가하면 이 이력이 끊겨 계획과 SQL 미리보기가 거부된다. 새 열을 읽는 데이터 함수도 시작 시점에 그 열을 요구할 수 있다. 후속 구현에서 중간 스키마를 실제 카탈로그에 대조하고, 뒤쪽 실패·취소가 앞쪽 DDL과 recorder까지 함께 되돌리는지 두 DB에서 확인한다.
