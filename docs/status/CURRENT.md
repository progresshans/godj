# 현재 상태

main `2cdd1f46`에서 결측값과 Helpdesk 집계의 대체 문구 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#t1-결측값과-집계-화면의-main-통합)

이 PR에서 다루는 작업은 템플릿 값과 구분자의 결합이다. 공개 렌더러에서 목록을 결합한 뒤 유니코드 소문자 변환, HTML 이스케이프, 오류 위치, 취소와 출력 한도를 확인한다. Article Admin은 이 필터로 SQLite·PostgreSQL에 기록한 변경 필드를 저장 순서대로 표시한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#변경-이력의-필드-목록-표시) · [로컬 검증](TEST_EVIDENCE.md#t1-admin-변경-이력의-필드-목록)

## 재개 지점

Article Admin 이력 관측기를 수정한 제출에서 PR 검사를 다시 확인한다. 병합 후에는 main의 전체 실행 원본을 대조한다. 다음 단위는 앱에서 Go로 작성한 템플릿 필터를 이름으로 등록하는 기능이다. [ADM-009 재현과 로컬 검증](TEST_EVIDENCE.md#t1-admin-변경-이력과-감사-기록의-대조) · [T1 범위](../../work/0141-template-language-and-extensions.md)
