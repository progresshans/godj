# 현재 상태

[PR #1](https://github.com/progresshans/godj/pull/1)을 `main@cad77e68`에 통합했다. 모델 선언부터 생성 ORM·Form·Admin·API와 실제 앱까지 연결한 개발 기준이며, Q1/G-ORM·A1·F1·C1·I1을 포함한다. [main의 full CI](https://github.com/progresshans/godj/actions/runs/46349855300) · [구현 현황](IMPLEMENTATION_MATRIX.md)

현재 작업은 [M1의 명시적 RunSQL](../../work/0139-authored-migrations.md)이다. 프로젝트가 작성한 매개변수 SQL을 마이그레이션 이력과 같은 트랜잭션에서 실행하고, 실제 DB 연결 없이 양방향 SQL을 표시한다. 양 DB의 적용·롤백·재시작 결과와 공개 CLI를 검증한다. [사용 방법](../DEVELOPER_EXPERIENCE.md#프로젝트가-작성한-sql-마이그레이션) · [실행 근거](TEST_EVIDENCE.md#m1의-명시적-sql)

## 재개 지점

RunSQL의 요구별 검증은 활성 작업에서 확인한다. 다음 PR은 `SeparateDatabaseAndState`다. 실제 DB 변경과 다음 migration이 보는 역사 상태가 각각 한 번 반영되는지 검사한다. [M1 후속 순서](../EXECUTION_PLAN.md#m1-후속-pr)
