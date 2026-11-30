# GDJ-0139 프로젝트가 작성하는 마이그레이션

M1은 데이터가 있는 앱에서 모델과 데이터를 바꾸고, 실패하거나 재시작해도 실제 DB와 적용 이력을 일치시킨다. 초기 개발 기준은 [`main@cad77e68`](https://github.com/progresshans/godj/commit/cad77e68615a6b031ecdf162d310e65285b075fe)다. [전체 M1 요구와 선행 작업](../docs/EXECUTION_PLAN.md#m1의-첫-구현과-검증)

## 통합한 기능

[PR #20](https://github.com/progresshans/godj/pull/20)의 `RunSQL`은 매개변수를 드라이버에 바인딩하고 하나의 migration 트랜잭션에서 순서대로 실행한다. 여러 문장 중 실패한 뒤의 롤백, 재접속·재시도, 역방향 무동작과 비가역 처리, 공개 CLI의 SQL 미리보기를 양 DB 및 외부 프로젝트에서 확인했다. [실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-명시적-sql)

[PR #21](https://github.com/progresshans/godj/pull/21)에서 물리 연산과 역사 상태를 따로 선언하는 `SeparateDatabaseAndState`를 통합했다. 다음 migration의 데이터 함수, 물리 전용 테이블과 상태 전용 모델 채택, 다른 앱의 외래 키와 중첩 연산의 역방향을 검증했다. [실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-물리-변경과-역사-상태)

## 현재 작업

같은 migration의 앞쪽 모델 연산, 분리한 SQL로 추가한 열, 그 열을 사용하는 데이터 함수와 뒤쪽 모델 연산을 한 번에 적용하고 되돌린다. [실제 앱 예](../docs/DEVELOPER_EXPERIENCE.md#물리-변경과-역사-모델-상태를-따로-선언하기) · [이번 실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-트랜잭션-중간-스키마-확인)

| 확인할 계약 | 검증 경로 |
|---|---|
| 물리 열과 논리 필드 | 고정 Django가 두 DB에서 관측한 여덟 시점의 열·행·모델을 Go 실행과 대조한다. 평탄한 순서와 중첩한 분리 연산을 모두 왕복한다. |
| 원자성과 적용 이력 | 정방향·역방향의 마지막 SQL 오류와 데이터 함수 취소 후 DB를 다시 열어 행·recorder·revision을 확인한다. |
| 스키마와 관계 무결성 | 잘못된 열은 콜백 진입 전에 발견한다. 다른 테이블의 소실, 잘못된 최종 스키마, 미충족 지연 외래 키가 있으면 전체 변경과 이력이 롤백되는지 검사한다. |
| 공개 프로젝트 | 외부 CLI에서 순·역방향 SQL과 실제 적용·역적용 후 다시 연 SQLite DB의 필드와 기존 값을 확인한다. |

## 다음 작업

수동 SQL로 모델의 테이블 이름을 바꾸는 migration에서 이전 이름과 새 이름을 모두 사용하는 사례가 남았다. 고정 Django 6.1은 SQLite와 PostgreSQL 17.10에서 기존 행을 보존하고 원래 테이블 이름으로 역적용했다. 로컬 GoDj의 SQLite·PostgreSQL도 새 이름만 읽는 사례는 왕복했다. 양쪽 모델을 읽으면 두 backend가 `final catalog change collides`로 계획을 거부했다. PostgreSQL에서는 공개 renderer가 출력한 테이블·제약 이름 변경 SQL로 재현했다.

후속 PR에서 이름이 바뀌는 SQL 위치와 두 모델 관측의 순서를 물리 이력에 연결한다. 양 DB에서 원래 키·행·제약과 오류 뒤 recorder·revision까지 대조한 뒤 [M1 인수 조건](../docs/EXECUTION_PLAN.md#m1-후속-pr)을 확인한다.
