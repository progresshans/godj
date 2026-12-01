# 현재 상태

main `52112cca`에서 브라우저 SDK의 HTTP 메서드 조회 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-브라우저-sdk의-메서드-조회-main-통합)

이 PR에서 다루는 작업은 브라우저 SDK의 Helpdesk 일정 조회이다. 설치한 Helpdesk SDK로 달력과 일정 경계를 조회한다. 마이크로초까지 저장한 시각, 윤일, 날짜 이동과 응답 오류를 Chromium의 요청 및 저장한 행과 비교한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#openapi와-client) · [로컬 검증](TEST_EVIDENCE.md#a2-브라우저-sdk의-날짜와-일정)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 티켓 모델 필드와 조건부 그룹 수정 검증이 뒤를 잇는다. [A2 범위](../../work/0140-api-clients-and-routing.md)
