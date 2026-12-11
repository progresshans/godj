# 현재 상태

공식 화면 전환 [PR #55](https://github.com/progresshans/godj/pull/55)는 `c720964f9`의 [full CI](https://github.com/progresshans/godj/actions/runs/48636255449)를 통과해 검토 대기 중이다. 일반 HTTP로 API를 쓰는 [예제 PR #56](https://github.com/progresshans/godj/pull/56)도 [PR CI](https://github.com/progresshans/godj/actions/runs/48693507018)를 통과했다. 추가 SDK 언어 범위는 [Q-016](../OPEN_QUESTIONS.md)에 열려 있다.

[L1 지역화](../../work/0142-request-localization.md)의 [시간대 폼](https://github.com/progresshans/godj/pull/57), [계정 요청 언어](https://github.com/progresshans/godj/pull/58)와 [프로젝트 번역 카탈로그](https://github.com/progresshans/godj/pull/59)는 각각 [PR CI](https://github.com/progresshans/godj/actions/runs/48708387378), [full CI](https://github.com/progresshans/godj/actions/runs/48723577341), [full CI](https://github.com/progresshans/godj/actions/runs/48739095004)를 통과했다.

[지역별 모델 폼 PR #60](https://github.com/progresshans/godj/pull/60)과 [읽기 화면 PR #61](https://github.com/progresshans/godj/pull/61)은 각각 [모델 폼 CI](https://github.com/progresshans/godj/actions/runs/48758310183), [읽기 화면 CI](https://github.com/progresshans/godj/actions/runs/48773431366)를 통과했다. 현재 일반 폼과 Admin에서 요청 언어로 검증 오류를 표시하고, 잘못된 값을 고쳐 다시 제출하는 경로를 검토한다. [실행 근거](TEST_EVIDENCE.md#l1-폼-검증-오류-표시) · [작업 브랜치](https://github.com/progresshans/godj/tree/feature/localized-validation-messages)

다음은 내장 Admin의 로그인·목록·버튼과 안내 문구 번역이다. 계정에 저장된 언어와 시간대를 실제 요청에 적용하는 작업도 L1에 남아 있다.
