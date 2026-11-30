# 현재 상태

[M1 작업](../../work/0139-authored-migrations.md)에서 하나의 마이그레이션이 이름 변경 전후의 역사 모델로 같은 행을 읽고 갱신하는 경로를 구현했다. 로컬 SQLite·PostgreSQL과 실제 외부 CLI에서 순방향과 역방향을 확인했다. [사용 예](../DEVELOPER_EXPERIENCE.md#한-마이그레이션에서-모델-이름-변경-전후의-행-읽기) · [실행 근거](TEST_EVIDENCE.md#m1의-이름-변경-전후-역사-모델)

## 재개 지점

중간 스키마는 [PR #22](https://github.com/progresshans/godj/pull/22)로 main에 통합했다. 다음 통합 대상은 이름 변경 전후의 역사 모델과 다른 앱의 참조다. 최종 main full에서 양 DB와 외부 CLI의 [M1 수용 조건](../../work/0139-authored-migrations.md#다음-작업)을 확인하면, 다음 묶음은 [A2의 선택적 API 응답과 클라이언트](../EXECUTION_PLAN.md#모델-성장과-사용자-표현)다.
