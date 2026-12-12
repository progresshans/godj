# 현재 상태

[서버 화면](../../work/0141-template-language-and-extensions.md), [지역화](../../work/0142-request-localization.md), [명명한 모델의 관계 조회](../../work/0143-named-model-relations.md)와 [문자열 함수 13개](../../work/0144-query-functions.md)가 같은 소스에 있다. [검증 근거](TEST_EVIDENCE.md#q2-문자열-결합과-부분-추출)

## 재개 지점

[통합 PR #65](https://github.com/progresshans/godj/pull/65)에서 [일정의 동시 조회](TEST_EVIDENCE.md#l1-통합-검토와-표준-http-응답)와 [개발 빌드 비용](TEST_EVIDENCE.md#개발-빌드와-조회-통합)을 함께 확인한다. 로컬 SQLite 공개 동작은 [별도 패키지](../TESTING.md#로컬-go-캐시와-컴파일-확인)에서 재현할 수 있다.

Q2의 다음 함수는 `Repeat`·`LPad`·`RPad`다. [계획과 남은 범위](../EXECUTION_PLAN.md)
