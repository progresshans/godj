# 현재 상태

main `92c44227`에서 Article·Helpdesk API 문서 화면 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-article과-helpdesk-api-문서-화면의-main-통합)

이 PR에서 다루는 작업은 외부 앱에서 생성기와 Go SDK 설치이다. 외부 프로젝트가 npm으로 생성기를 설치해 실제 문서에서 두 브라우저 SDK를 만든다. Go 앱은 일곱 프로필의 버전 모듈을 설치한다. Article v2가 게시한 11개 연산을 모두 호출해 권한·CSRF·요청 제한과 실제 저장 행을 확인한다. 생성기는 연산 목록이 출력 파일을 가리키면 두 입력과 기존 생성물을 보존한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#go에서-article-v2-사용) · [로컬 검증](TEST_EVIDENCE.md#article-v2의-전체-go-sdk와-외부-앱)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 긴 체크아웃에서의 네이티브 소스 검증을 거쳐 브라우저 SDK의 메서드·일정·티켓·그룹 수정을 확인한다. [A2 범위](../../work/0140-api-clients-and-routing.md)
