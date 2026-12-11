# 현재 상태

공식 화면 전환 [PR #55](https://github.com/progresshans/godj/pull/55)는 `c720964f9`의 [full CI](https://github.com/progresshans/godj/actions/runs/48636255449)를 통과해 검토 대기 중이다. 일반 HTTP로 API를 쓰는 [예제 PR #56](https://github.com/progresshans/godj/pull/56)도 [PR CI](https://github.com/progresshans/godj/actions/runs/48693507018)를 통과했다. 추가 SDK 언어 범위는 [Q-016](../OPEN_QUESTIONS.md)에 열려 있다.

현재 [L1 지역화](../../work/0142-request-localization.md)의 첫 변경은 사용자가 명시한 시간대에서 날짜·시간을 입력하고 저장된 순간을 다시 편집하는 폼이다. 다음은 요청 언어 선택과 카탈로그 fallback이다. [현재 검증 범위](TEST_EVIDENCE.md#l1-지역-시각-폼과-utc-저장)
