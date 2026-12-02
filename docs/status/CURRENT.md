# 현재 상태

main `239b5a9d`에서 지역 변수와 부분 템플릿의 입력 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#t1-지역-변수와-부분-템플릿의-main-통합)

이 PR에서 다루는 작업은 템플릿 필터의 결측값과 명시적 null이다. 변수와 리터럴을 필터의 대체값으로 쓸 수 있다. 공개 렌더러와 집계 화면에서 빠진 값·null·빈 값·숫자 0의 결과를 대조한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#집계-값이-없을-때-표시할-문구) · [로컬 검증](TEST_EVIDENCE.md#t1-템플릿-대체값과-helpdesk-집계)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 다음 단위는 Admin 변경 이력의 필드 목록이다. [T1 범위](../../work/0141-template-language-and-extensions.md)
