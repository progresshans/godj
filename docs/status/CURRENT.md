# 현재 상태

이 작업의 기준 `main`은 `a39b71d9`다. 공식 templ 화면·등록형 Admin과 지역화는 각 통합 PR에서 검토할 수 있다. [화면·Admin PR #55](https://github.com/progresshans/godj/pull/55) · [지역화 PR #65](https://github.com/progresshans/godj/pull/65)

문자열 함수 7개의 [PR #67](https://github.com/progresshans/godj/pull/67)과 명명 모델 관계 조회의 [PR #66](https://github.com/progresshans/godj/pull/66)은 각 제출 소스의 PR CI를 통과했다. 현재 #67을 기준으로 결합·위치 검색·치환·부분 추출을 [Article과 독립 생성 앱](../../work/0144-query-functions.md)에서 검증한다.

## 재개 지점

현재 제출 소스의 양 DB 고정 관측과 Linux 네이티브 실행 결과는 [문자열 결합 PR](https://github.com/progresshans/godj/pulls?q=head%3Afeature%2Fquery-text-composition)에서 확인한다. 다음 기능은 `Repeat`·`LPad`·`RPad`다. [환경별 근거](TEST_EVIDENCE.md#q2-문자열-결합과-부분-추출) · [남은 요구](../../work/0144-query-functions.md)
