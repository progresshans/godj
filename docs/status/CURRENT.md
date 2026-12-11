# 현재 상태

공식 화면 전환 [PR #55](https://github.com/progresshans/godj/pull/55)는 `c720964f9`의 [full CI](https://github.com/progresshans/godj/actions/runs/48636255449)를 통과해 검토 대기 중이다. 일반 HTTP로 API를 쓰는 [예제 PR #56](https://github.com/progresshans/godj/pull/56)도 [PR CI](https://github.com/progresshans/godj/actions/runs/48693507018)를 통과했다. 추가 SDK 언어 범위는 [Q-016](../OPEN_QUESTIONS.md)에 열려 있다.

[L1 지역화](../../work/0142-request-localization.md)의 [시간대 폼](https://github.com/progresshans/godj/pull/57), [계정 요청 언어](https://github.com/progresshans/godj/pull/58)와 [프로젝트 번역 카탈로그](https://github.com/progresshans/godj/pull/59)는 각각 [PR CI](https://github.com/progresshans/godj/actions/runs/48708387378), [full CI](https://github.com/progresshans/godj/actions/runs/48723577341), [full CI](https://github.com/progresshans/godj/actions/runs/48739095004)를 통과했다.

현재 지역별 폼 입력·재표시와 모델 저장을 검토한다. [실행 근거](TEST_EVIDENCE.md#l1-지역별-폼-입력과-모델-저장) · [작업 브랜치](https://github.com/progresshans/godj/tree/feature/localized-form-input)

다음은 typed 화면과 Admin 읽기 화면에서 독자가 보는 긴 날짜·시간 표시다. 검증 오류와 내장 Admin 문구 번역, 저장한 계정 언어·시간대 적용도 L1에 남아 있다.
