# 현재 상태

main `c91537b7`에서 Go 필터 등록과 앱별 엔진 사용 검증 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#t1-go-필터-등록과-앱별-사용의-main-통합)

이 PR에서 다루는 작업은 Go로 등록한 단순 태그와 Helpdesk 집계의 페이지 이동이다. 앱은 닫힌 값만 받는 태그와 인수를 선언하고 템플릿에서 호출하거나 결과를 현재 범위에 저장한다. Helpdesk의 미결 건수와 비율 필터를 유지한 다음·이전 페이지가 실제로 열리는지 두 DB와 Chromium에서 확인한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#go-태그로-페이지-링크-만들기) · [로컬 검증](TEST_EVIDENCE.md#t1-등록-태그와-helpdesk-페이지-이동)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. T1의 기본 태그 firstof, 로더 선택과 소스 교체의 동작이 남아 있다. [T1 범위](../../work/0141-template-language-and-extensions.md)
