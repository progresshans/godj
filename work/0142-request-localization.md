# 요청별 지역화

[L1](../docs/EXECUTION_PLAN.md#모델-성장과-사용자-표현)은 C1의 프로젝트 기동과 T1의 서버 화면 위에서 번역·입력·표시를 연결한다. [화면 전환 PR](https://github.com/progresshans/godj/pull/55)에서 내장 화면의 full 검증을 마쳤다.

| 사용자 경로 | 담당 코드와 확인 기준 |
|---|---|
| 모델 폼에 지역 시각 입력 | `Spec.InTimeZone`으로 사용자 시간대의 폼을 만든다. 고정 IANA 규칙으로 시계를 해석하고 typed 모델·DB·API는 같은 UTC 순간을 사용한다. [폼 사용법](../forms/model/README.md#사용자-시간대로-날짜와-시간-입력) · [모델 저장과 API 조회](../examples/helpdesk/zoned_form_test.go) |
| Admin에서 시간 입력 오류 수정 | 기본 입력 컨트롤이 폼의 시간대와 초기 오프셋을 표시한다. 거절된 입력과 CSRF·수정 버전을 보존하고, 수정한 값이 권한 있는 명령에 도달하는지 본다. [HTTP 검사](../admin/zoned_form_test.go) |
| 요청 언어와 계정 화면 | 앱의 지원 목록에서 계정 선호값·쿠키·브라우저 언어를 해석한다. 내장 계정 HTML은 영어·한국어 GNU 카탈로그로 라벨과 오류를 표시한다. 영어·한국어 Chromium의 동시 입력, 제출 오류, CSRF, 쿠키 전환과 API 응답을 대조한다. [언어 선택](../i18n/README.md) · [실제 앱 브라우저 검사](../examples/article/testdata/browser/account_locale_probe.js) |
| 프로젝트 카탈로그 | 다음 단위에서 앱 소스의 메시지 추출과 기존 번역 갱신, 문맥·복수형별 선택과 누락 카탈로그의 fallback을 실제 소비자에 연결한다. 현재 계정의 PO→MO 컴파일은 GNU 도구 결과와 실패 시 기존 파일 보존을 확인한다. |
| 현지화된 표현과 설정 | 날짜·숫자의 표시·입력 왕복, 폼 오류와 내장 화면 번역, 계정의 언어·시간대 설정 적용을 브라우저로 검증한다. 서로 다른 언어·시간대에서 같은 저장값과 canonical API를 대조한다. |

시간대 폼은 [PR #57](https://github.com/progresshans/godj/pull/57)의 [원격 CI](https://github.com/progresshans/godj/actions/runs/48708387378)에서 통과했다. 요청 언어와 계정 화면의 증거는 [검증 기록](../docs/status/TEST_EVIDENCE.md#l1-요청-언어와-계정-화면)에 둔다.
