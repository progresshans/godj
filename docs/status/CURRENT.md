# 현재 상태

[서버 화면](../../work/0141-template-language-and-extensions.md), [지역화](../../work/0142-request-localization.md), [명명한 모델의 관계 조회](../../work/0143-named-model-relations.md)를 main에 통합했다. [병합 후 전체 검증](TEST_EVIDENCE.md#개발-빌드와-조회-통합) · [일정의 동시 조회](TEST_EVIDENCE.md#l1-통합-검토와-표준-http-응답)

Q2의 [문자열 함수 16개](../../work/0144-query-functions.md) 중 반복·채움의 결과 크기와 계산 열의 이름 제약을 조정했다.
[변경 근거](../DEVELOPMENT_CRITERIA.md#제한의-근거와-책임) · [검증 범위](TEST_EVIDENCE.md#조회-문자열의-크기와-이름)

## 재개 지점

다음은 `Ord`·`Chr`의 빈 문자열·NUL·유니코드 범위와 DB별 오류를 대조하는 작업이다. [전체 계획](../EXECUTION_PLAN.md) · [로컬 SQLite 공개 검사](../TESTING.md#로컬-go-캐시와-컴파일-확인)
