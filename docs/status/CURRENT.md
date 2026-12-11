# 현재 상태

공식 화면 전환 [PR #55](https://github.com/progresshans/godj/pull/55)는 `c720964f9`의 [full CI](https://github.com/progresshans/godj/actions/runs/48636255449)를 통과해 검토 대기 중이다. 일반 HTTP로 API를 쓰는 [예제 PR #56](https://github.com/progresshans/godj/pull/56)도 [PR CI](https://github.com/progresshans/godj/actions/runs/48693507018)를 통과했다. 추가 SDK 언어 범위는 [Q-016](../OPEN_QUESTIONS.md)에 열려 있다.

[L1 지역화](../../work/0142-request-localization.md)의 [시간대 폼](https://github.com/progresshans/godj/pull/57), [계정 요청 언어](https://github.com/progresshans/godj/pull/58)와 [프로젝트 번역 카탈로그](https://github.com/progresshans/godj/pull/59)는 각각 [PR CI](https://github.com/progresshans/godj/actions/runs/48708387378), [full CI](https://github.com/progresshans/godj/actions/runs/48723577341), [full CI](https://github.com/progresshans/godj/actions/runs/48739095004)를 통과했다.

[지역별 모델 폼](https://github.com/progresshans/godj/pull/60), [읽기 화면](https://github.com/progresshans/godj/pull/61), [필드별 검증 오류](https://github.com/progresshans/godj/pull/62)는 각각 [#60 CI](https://github.com/progresshans/godj/actions/runs/48758310183), [#61 CI](https://github.com/progresshans/godj/actions/runs/48773431366), [#62 CI](https://github.com/progresshans/godj/actions/runs/48792352958)를 통과했다.

내장 Admin의 네 언어는 [PR #63](https://github.com/progresshans/godj/pull/63)의 [CI](https://github.com/progresshans/godj/actions/runs/48829142205)를 통과했다. 현재 계정에 저장한 언어·시간대를 생성 앱의 Admin, typed 화면과 모델 폼에 적용하는 변경을 검토한다. 다음 단계는 기본·custom 계정의 두 DB 실행과 L1의 나머지 사용 경로를 통합할 소스에서 대조하는 것이다. [실행 근거](TEST_EVIDENCE.md#l1-계정에-저장한-언어와-시간대) · [검토 브랜치](https://github.com/progresshans/godj/tree/feature/account-locale-preferences)
