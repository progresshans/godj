# GDJ-0139 프로젝트가 작성하는 마이그레이션

M1은 데이터가 있는 앱에서 모델과 데이터를 바꾸고, 실패하거나 재시작해도 실제 DB와 적용 이력을 일치시킨다. 초기 개발 기준은 [`main@cad77e68`](https://github.com/progresshans/godj/commit/cad77e68615a6b031ecdf162d310e65285b075fe)다. [전체 M1 요구와 선행 작업](../docs/EXECUTION_PLAN.md#m1의-첫-구현과-검증)

## 현재 작업

| 요구 | 완료를 판단하는 결과 |
|---|---|
| 명시한 SQL과 매개변수 | SQLite·PostgreSQL에서 같은 변경을 정방향·역방향으로 실행해 실제 행을 비교한다. 공개 CLI에서 양방향 SQL을 DB 변경 없이 표시한다. |
| 이력과 트랜잭션 | 여러 문장 중 실패하면 행·recorder·revision이 보존된다. 재접속해 다시 적용하고, 이미 커밋한 SQL을 재실행해도 결과가 유지된다. SQL 또는 매개변수가 달라진 과거 정의는 거부한다. |
| 역방향 의미 | SQL 목록, 명시적 무동작, 비가역을 구분한다. 계획이 비가역 위치를 표시하고 역적용은 해당 migration의 일부를 실행하기 전에 멈춘다. |

구현은 [공개 연산](../migrations/run_sql.go), [정의](../migrations/definition/run_sql.go), [SQLite와 PostgreSQL 소비자](../internal/migrationdefaulttest/run_sql.go)에 있다. [현재 실행 근거](../docs/status/TEST_EVIDENCE.md#m1의-명시적-sql)에서 소스와 환경을 확인한다.

## 다음 작업

다음 PR에서 `SeparateDatabaseAndState`를 구현한다. 실제 DB에는 물리 연산이, 다음 migration의 역사 모델에는 상태 연산이 각각 한 번 반영되어야 한다. 양 DB에서 실행과 SQL 표시, 실패 후 데이터·이력 보존, 역적용과 재시도를 검증한다. [역사 상태](../migrations/reconstructor.go) · [M1 후속 계획](../docs/EXECUTION_PLAN.md#m1-후속-pr)
