# 현재 상태

이 작업의 기준 `main`은 `a39b71d9`다. 공식 templ 화면·등록형 Admin과 지역화는 각 통합 PR에서 검토할 수 있다. [화면·Admin PR #55](https://github.com/progresshans/godj/pull/55) · [지역화 PR #65](https://github.com/progresshans/godj/pull/65)

현재 Q2의 문자열 함수 7개를 [Article과 독립 생성 앱](../../work/0144-query-functions.md)에서 검증한다. 명명 모델의 관계 조회는 [PR #66](https://github.com/progresshans/godj/pull/66)에서 따로 추적한다.

## 재개 지점

제출 소스의 Linux 네이티브 모드와 PostgreSQL 17.10·Django 6.1 독립 비교를 확인한다. 다음 문자열 작업은 결합·부분 문자열·위치 검색·치환이다. [환경별 근거](TEST_EVIDENCE.md#q2-문자열-함수) · [남은 요구](../../work/0144-query-functions.md)
