# 현재 상태

main `0d31f224`에서 폼 오류의 템플릿 대체값 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#t1-firstof와-폼-오류의-main-통합)

이 PR에서 다루는 작업은 프로젝트 템플릿의 우선순위와 파일 교체이다. 프로젝트·앱·기본 소스에서 이름별로 사용할 파일을 선택한다. 잘못 편집한 파일의 위치와 이전 화면의 출력을 확인한다. Article Admin과 독립 도서 목록 앱은 공통 로더로 제목 파일 하나를 교체한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#프로젝트의-admin-템플릿-교체) · [로컬 검증](TEST_EVIDENCE.md#t1-순서가-있는-템플릿-소스와-article-admin)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 같은 이름의 부모 템플릿 상속, 부모 블록과 나머지 상태형 태그의 동작이 남아 있다. [T1 범위](../../work/0141-template-language-and-extensions.md)
