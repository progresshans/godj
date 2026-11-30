# 현재 상태

[PR #21](https://github.com/progresshans/godj/pull/21)에서 물리 변경과 역사 모델의 상태를 따로 선언하는 `SeparateDatabaseAndState`를 통합했다. [병합 커밋](https://github.com/progresshans/godj/commit/16718f97804e4e762434658c51239bcbe5260b46) · [검증 결과](TEST_EVIDENCE.md#m1의-물리-변경과-역사-상태)

현재 [M1 작업](../../work/0139-authored-migrations.md)은 수동 DDL이 만든 열을 같은 migration의 모델·데이터 연산에서 사용하는 경로다. 적용과 역적용에서 중간 스키마와 전체 트랜잭션의 롤백을 확인한다. [사용 예](../DEVELOPER_EXPERIENCE.md#물리-변경과-역사-모델-상태를-따로-선언하기) · [실행 근거](TEST_EVIDENCE.md#m1의-트랜잭션-중간-스키마-확인)

## 재개 지점

수동 SQL로 테이블 이름을 바꾸면서 같은 migration이 이전 이름과 새 이름을 모두 읽는 사례를 다룬다. 현재 양 DB에서 재현한 이름 충돌, Django 결과와 인수 조건을 [다음 작업](../../work/0139-authored-migrations.md#다음-작업)에 기록했다.
