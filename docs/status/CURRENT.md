# 현재 상태

main `e6e85d32`에서 독립 네이티브 소스 검증 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#긴-체크아웃의-네이티브-소스-검증-main-통합)

이 PR에서 다루는 작업은 브라우저 SDK의 HEAD와 OPTIONS이다. Article의 목록과 단건 경로에 HEAD와 OPTIONS를 보내고 응답 본문·헤더·메서드와 세션에 따른 권한을 확인한다. 독립 앱이 설치한 SDK의 응답을 실제 Chromium 요청과 고정한 Django REST framework 관측에 대조한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#브라우저에서-api-문서와-자원-사용) · [로컬 검증](TEST_EVIDENCE.md#a2-브라우저-sdk의-head와-options)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 브라우저 SDK의 일정 조회, 티켓 필드와 조건부 그룹 수정이 뒤를 잇는다. [A2 범위](../../work/0140-api-clients-and-routing.md)
