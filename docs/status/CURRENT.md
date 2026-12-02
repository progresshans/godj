# 현재 상태

main `f57503ab`에서 Admin 변경 이력의 필드 목록 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#t1-admin-변경-이력의-필드-목록-main-통합)

이 PR에서 다루는 작업은 이름을 등록한 Go 템플릿 필터와 앱별 사용이다. 공개 엔진에 Go 필터를 등록하고 템플릿 파일에서 선택해 사용한다. 예제 앱은 컴파일한 엔진을 재사용하며 동시 첫 요청, 실패 후 재시도, 요청 값의 격리와 실제 표시 결과를 검증한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#go-필터를-템플릿에서-사용) · [로컬 검증](TEST_EVIDENCE.md#t1-등록-필터와-helpdesk-집계-표시)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 다음 단위는 Go로 등록하는 단순 템플릿 태그와 인수 바인딩이다. [T1 범위](../../work/0141-template-language-and-extensions.md)
