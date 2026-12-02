# 현재 상태

main `884d1a5c`에서 Go 확장 태그와 집계 페이지 이동 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#t1-등록-태그와-집계-페이지-이동의-main-통합)

이 PR에서 다루는 작업은 템플릿에서 처음 참인 값을 선택하는 firstof 태그이다. 여러 식 중 처음 참인 값을 출력하거나 이름으로 저장한다. 독립 도서 목록의 제목과 Helpdesk 폼의 오류 문구가 각 앱의 데이터에서 올바른 대체값을 선택하는지 확인한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#폼-오류의-기본-문구-고르기) · [로컬 검증](TEST_EVIDENCE.md#t1-firstof의-선택과-helpdesk-폼-오류)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. T1의 로더 선택과 소스 변경, 사용자 정의 블록과 남은 내장 기능의 사용 경로가 남아 있다. [T1 범위](../../work/0141-template-language-and-extensions.md)
