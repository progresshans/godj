# 현재 상태

[PR #20](https://github.com/progresshans/godj/pull/20)에서 `RunSQL`을 통합했다. 프로젝트가 작성한 매개변수 SQL, 역방향 처리와 공개 CLI의 SQL 미리보기를 SQLite·PostgreSQL에서 확인했다. [병합 커밋](https://github.com/progresshans/godj/commit/1b0ad59580e263acf7a9e30927c7585bff5a5bc3) · [검증 원본](TEST_EVIDENCE.md#m1의-명시적-sql)

현재 [M1 작업](../../work/0139-authored-migrations.md)은 `SeparateDatabaseAndState`다. 데이터베이스에서 실행하는 연산과 후속 migration이 읽는 모델 상태를 따로 선언한다. [사용 예](../DEVELOPER_EXPERIENCE.md#물리-변경과-역사-모델-상태를-따로-선언하기) · [실행 근거](TEST_EVIDENCE.md#m1의-물리-변경과-역사-상태)

## 재개 지점

채워진 SQLite·PostgreSQL의 열·행·recorder를 고정 Django 관측과 대조하고, 실제 프로젝트 CLI에서 양방향 SQL과 적용·역적용을 검증한다. [M1의 인수 조건](../EXECUTION_PLAN.md#m1-후속-pr)
