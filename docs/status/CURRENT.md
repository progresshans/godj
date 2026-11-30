# 현재 상태

[M1의 데이터 마이그레이션](../../work/0139-authored-migrations.md#수용-결과)은 main `1f3445f2`에서 수용했다. [통합 검증](TEST_EVIDENCE.md#m1의-main-통합-검증)

[A2의 선택적 응답 필드](../../work/0140-api-clients-and-routing.md)는 main `5ff58325`에 통합했다. 두 네이티브 DB, Go 클라이언트, Django와 Chromium이 페이지 필드 생략과 명시적 null을 확인했다. [원격 근거](TEST_EVIDENCE.md#a2-선택적-응답의-main-통합)

현재는 Helpdesk의 OpenAPI에서 브라우저 TypeScript 패키지를 생성해 독립 앱에 설치한다. 실제 세션에서 레이블을 읽고 생성·수정·삭제하며 CSRF, int64와 DB에 남은 행을 검증한다. [사용 예](../../examples/helpdesk/browser-client/README.md) · [로컬 실행](TEST_EVIDENCE.md#a2의-브라우저-클라이언트로-레이블-쓰기)

## 재개 지점

PR과 병합 커밋의 Linux Chromium에서 실제 패키지·문서·번들 및 읽기·쓰기 DB 원본을 대조한다. 다음 PR은 Article과 Helpdesk의 모델 viewset·라우터를 통합한다. [A2 수용 범위](../../work/0140-api-clients-and-routing.md#a2-수용-범위)
