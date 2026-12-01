# 현재 상태

main `ef6bf1af`에서 Article API 경로 버전 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-article-경로-버전의-main-통합)

이 PR에서 다루는 작업은 Article·Helpdesk의 계정별 API 문서 화면이다. Article의 v1·v2와 기존 경로, Helpdesk의 카테고리별 API를 같은 세션의 문서 화면에서 사용한다. 실제 Chromium에서 폼·CSRF·객체 권한·재시도 헤더를 확인하고, 설치한 두 SDK의 번들과 재접속한 데이터베이스 행을 대조한다. [개발자 경로](../DEVELOPER_EXPERIENCE.md#브라우저에서-api-문서와-자원-사용) · [로컬 검증](TEST_EVIDENCE.md#helpdesk-문서-화면과-객체-범위)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 공개 생성기와 Go SDK 설치, 브라우저 메서드와 일정 조회가 뒤를 잇는다. [A2 범위](../../work/0140-api-clients-and-routing.md)
