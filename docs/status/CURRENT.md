# 현재 상태

공식 화면과 표준 HTTP에 [요청별 지역화](../../work/0142-request-localization.md)를 연결했다. 계정 설정을 적용한 화면과 인쇄 응답의 언어·표시 시간대, API와 두 DB의 UTC 값을 함께 확인한다. [L1 통합 PR](https://github.com/progresshans/godj/pull/65) · [검증 근거](TEST_EVIDENCE.md#l1-통합-검토와-표준-http-응답)

## 재개 지점

[Article HTTP 예제](https://github.com/progresshans/godj/pull/56)를 대조한 뒤 [명명 모델과 관계 조회](https://github.com/progresshans/godj/pull/66)를 통합한다. 이때 계정의 지역 설정 필드가 포함된 선언으로 생성물을 다시 만든다.
