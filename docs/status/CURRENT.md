# 현재 상태

[PR #1](https://github.com/progresshans/godj/pull/1)은 모델 선언에서 생성 ORM·Form·Admin·API와 실제 앱까지 연결한 초기 개발 기준 후보다. PR은 Draft로 열려 있고 실제 병합은 별도 승인 대상이다. 현재 제출의 검사 결과는 [PR 검사](https://github.com/progresshans/godj/pull/1/checks)에서 확인한다.

Q1/G-ORM·A1·F1·C1에 이어, 제품 소스 `a665d0a3`에서 I1-01~08의 소비자와 현행 플랫폼별 실행을 대조해 사용자 정의 계정 수명을 수용했다. 채운 DB의 명시적 계정 전환과 응답 유실 뒤 재조회도 여기에 포함한다. [I1 요구별 판정](../../work/0138-custom-account-lifecycle.md#요구와-실제-소비자) · [검사 소스와 원본](TEST_EVIDENCE.md#a665d0a3-초기-통합-후보와-i1-수용) · [지원 범위](IMPLEMENTATION_MATRIX.md)

M1은 버전별 Go 데이터 함수, 역사 정의 대조, 필드·모델 이름 변경, 모델 삭제 후 빈 구조 복원, 역방향 SQL 표시까지 제공한다. 남은 작업은 [M1 실행 계획](../EXECUTION_PLAN.md#m1의-첫-구현과-검증)에서 추적한다.

## 재개 지점

1. 병합 직전에 PR의 head·base와 해당 제출의 full 집계, 열린 리뷰 논의를 확인한다. 승인 후에는 기존 커밋을 보존하는 merge commit을 사용하고 `main` push의 자동 full 결과를 확인한다. [검증 정책](../TESTING.md#원격-ci-실행-범위)
2. 통합 이후 최신 `main`에서 M1의 명시적 `RunSQL`부터 별도 PR로 시작한다. 양 DB의 정·역방향 실행, 실패 후 데이터·적용 이력과 재접속이 완료 조건이다. 다음 후보는 물리 변경과 역사 상태를 분리하는 `SeparateDatabaseAndState`다. [후속 PR 순서와 검증](../EXECUTION_PLAN.md#m1-후속-pr)
