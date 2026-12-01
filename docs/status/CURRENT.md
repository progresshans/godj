# 현재 상태

main `3f58d4bc`에서 브라우저 SDK의 Helpdesk 일정 조회 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-브라우저-sdk의-일정-조회-main-통합)

이 PR에서 다루는 작업은 브라우저 SDK에서 Ticket 모델 읽기와 쓰기이다. 실제 브라우저에서 Helpdesk 티켓을 조회·생성·수정한다. JSON 숫자의 원래 자릿수, 모델 선택지, UUID, 바이너리와 null을 설치한 SDK·HTTP·저장 행에서 대조한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#openapi와-client) · [로컬 검증](TEST_EVIDENCE.md#a2-브라우저-sdk의-ticket-모델-필드)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. Identity 그룹의 조건부 수정과 지원 언어 범위 대조가 뒤를 잇는다. [A2 범위](../../work/0140-api-clients-and-routing.md)
