# 현재 상태

공식 화면 전환 [PR #55](https://github.com/progresshans/godj/pull/55)는 `c720964f9`의 [full CI](https://github.com/progresshans/godj/actions/runs/48636255449)를 통과해 검토 대기 중이다. 일반 HTTP로 API를 쓰는 [예제 PR #56](https://github.com/progresshans/godj/pull/56)도 [PR CI](https://github.com/progresshans/godj/actions/runs/48693507018)를 통과했다. 추가 SDK 언어 범위는 [Q-016](../OPEN_QUESTIONS.md)에 열려 있다.

[L1 지역화 통합 검토](../../work/0142-request-localization.md)는 #57–#64의 작업을 같은 소스에서 확인한다. [PR #64의 CI](https://github.com/progresshans/godj/actions/runs/48854911263)에서 기본·사용자 정의 계정의 SQLite와 PostgreSQL 브라우저 실행을 대조했다. 통합 브랜치에서는 개인화 화면을 표준 HTTP 핸들러로 장착할 때 잘못 전달되던 응답 언어를 수정했다. [재현과 수정 근거](TEST_EVIDENCE.md#l1-통합-검토와-표준-http-응답) · [브랜치](https://github.com/progresshans/godj/tree/feature/locale-integration)

다음 확인 지점은 이 소스의 full에서 독립 도서관 앱의 카탈로그, 생성 앱의 일반·인쇄 화면, API와 두 DB의 같은 순간, 플랫폼별 원본이다. 집계와 실제 관측은 통합 PR에서 함께 검토한다.
