# 현재 상태

현재 `main`은 `a39b71d9`다. 공식 templ 화면과 모델 등록형 Admin은 [통합 PR #55](https://github.com/progresshans/godj/pull/55), 계정·프로젝트 지역화는 [PR #65](https://github.com/progresshans/godj/pull/65)에서 검토 중이다. 두 브랜치의 제출 소스가 각각 [#55 full](https://github.com/progresshans/godj/actions/runs/48636255449)과 [#65 full](https://github.com/progresshans/godj/actions/runs/48875166519)을 통과했다.

현재 독립 작업은 Q2의 모델 조회다. 생성 앱이 이름 붙인 계산값과 함께 단일 관계를 조인하고 여러 값을 가진 관계를 일괄 조회한다. [구현 범위와 다음 PR](../../work/0143-named-model-relations.md) · [실행 근거](TEST_EVIDENCE.md#q2-명명한-모델과-관계-조회)

## 재개 지점

첫 실행에서 세 모드의 DB 비교를 확인했다. AMD64 race 소비자 시간을 재배정한 뒤 [PR #66](https://github.com/progresshans/godj/pull/66)의 최종 원본 및 macOS 계정 CLI 실행을 확인한다. 다음 Q2 작업은 공통 텍스트 함수의 타입·NULL·정렬 규칙과 양 DB의 실제 결과다. [실행 계획](../EXECUTION_PLAN.md)
