# 현재 상태

main `973fb303`에서 Identity 그룹의 조건부 편집 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-identity-그룹-조건부-편집의-main-통합)

이 PR에서 다루는 작업은 Helpdesk 폼의 반복 순번과 중첩 범위이다. Helpdesk 편집 폼이 현재 행과 전체 개수를 표시한다. 반복 순서, 부모 범위와 빈 분기, 큰 입력의 취소와 자원 한도를 Django 관측 및 실제 폼과 대조한다. [사용 경로](../DEVELOPER_EXPERIENCE.md#템플릿에서-목록의-위치-표시) · [로컬 검증](TEST_EVIDENCE.md#t1-반복문의-위치와-중첩-범위)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 다음 단위는 지역 변수와 부분 템플릿의 입력이다. [T1 범위](../../work/0141-template-language-and-extensions.md) · [추가 클라이언트 언어 결정](../OPEN_QUESTIONS.md)
