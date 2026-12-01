# 현재 상태

main `36cc7ce3`에서 브라우저 SDK의 Ticket 모델 읽기·쓰기 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-브라우저-sdk의-ticket-모델-main-통합)

이 PR에서 다루는 작업은 SDK와 문서 화면의 조건부 그룹 수정이다. Article npm 패키지의 `@godj-example/article-client/identity`와 문서 화면에서 그룹을 조회·수정한다. 게시된 OpenAPI의 요청·응답 헤더에서 2의 53제곱보다 큰 버전을 보존한다. 조회 전용 계정의 양식, 오래된 버전의 412와 다시 연 데이터베이스의 행을 대조한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#브라우저에서-api-문서와-자원-사용) · [로컬 검증](TEST_EVIDENCE.md#article-패키지에서-identity-그룹-클라이언트-설치)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. A2 수용표에서 실제 지원 언어·배포 경로와 검증 커밋을 확인한다. [A2 범위](../../work/0140-api-clients-and-routing.md)
