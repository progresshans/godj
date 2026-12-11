# 요청별 지역화

[L1](../docs/EXECUTION_PLAN.md#모델-성장과-사용자-표현)은 C1의 프로젝트 기동과 T1의 서버 화면 위에서 번역·입력·표시를 연결한다. [화면 전환 PR](https://github.com/progresshans/godj/pull/55)에서 내장 화면의 full 검증을 마쳤다.

| 사용자 경로 | 담당 코드와 확인 기준 |
|---|---|
| 모델 폼에 지역 시각 입력 | `Spec.InTimeZone`으로 사용자 시간대의 폼을 만든다. 고정 IANA 규칙으로 시계를 해석하고 typed 모델·DB·API는 같은 UTC 순간을 사용한다. [폼 사용법](../forms/model/README.md#사용자-시간대로-날짜와-시간-입력) · [모델 저장과 API 조회](../examples/helpdesk/zoned_form_test.go) |
| Admin에서 시간 입력 오류 수정 | 기본 입력 컨트롤이 폼의 시간대와 초기 오프셋을 표시한다. 거절된 입력과 CSRF·수정 버전을 보존하고, 수정한 값이 권한 있는 명령에 도달하는지 본다. [HTTP 검사](../admin/zoned_form_test.go) |
| 요청 언어와 계정 화면 | 앱의 지원 목록에서 계정 선호값·쿠키·브라우저 언어를 해석한다. 내장 계정 HTML은 영어·한국어 GNU 카탈로그로 라벨과 오류를 표시한다. 영어·한국어 Chromium의 동시 입력, 제출 오류, CSRF, 쿠키 전환과 API 응답을 대조한다. [언어 선택](../i18n/README.md) · [실제 앱 브라우저 검사](../examples/article/testdata/browser/account_locale_probe.js) |
| 프로젝트 카탈로그 | `godj makemessages`와 `compilemessages`로 Go·templ의 원문을 추출하고 기존 번역을 갱신·컴파일한다. 독립 도서관 앱에서 원본·번역·도구 없이 배포 바이너리를 실행해 문맥·복수형과 하위/상위 카탈로그의 누락을 대조한다. [공개 사용법](../examples/localized/README.md) · [관측 원본과 검증](../docs/status/TEST_EVIDENCE.md#l1-프로젝트-번역-카탈로그) |
| 지역별 폼 입력과 저장 | Django의 지역별 숫자 구분자와 달력·시계 입력 형식을 요청별 `Spec.WithFormats`에 적용한다. Admin 편집·재검증·목록·폼셋과 시간대가 다른 모델 폼에서 같은 DB 값과 정규 JSON을 확인한다. [폼 사용법](../i18n/README.md#폼의-지역별-숫자와-날짜) · [UI·DB 검증](../docs/status/TEST_EVIDENCE.md#l1-지역별-폼-입력과-모델-저장) |
| 날짜·시간 읽기 | Django의 일곱 가지 표시 형식을 사용한다. 독립 도서관 앱의 반납 기한과 Admin의 목록·조회 전용 상세에서 언어와 시간대를 적용하고, 같은 값의 편집·API·DB 정밀도를 대조한다. [공개 API](../i18n/README.md#읽기-화면의-날짜와-시간) · [실행 근거](../docs/status/TEST_EVIDENCE.md#l1-읽기-화면의-날짜와-시간) |
| 폼과 Admin 오류 | 요청 언어와 필드 종류로 코드의 표시 문구를 고른다. 독립 도서관 앱의 프로젝트별 문구와 Helpdesk의 일반 Admin 편집·일괄 편집에서 잘못된 값 재표시와 수정 후 저장까지 확인한다. [공개 API](../i18n/README.md#폼-검증-오류-표시) · [실행 근거](../docs/status/TEST_EVIDENCE.md#l1-폼-검증-오류-표시) |
| 내장 Admin 화면 | 생성 앱의 로그인, 모델 CRUD·이력, 브라우저의 관계 선택·인라인 행 안내를 요청별로 번역한다. 프로젝트는 지역별 버튼과 typed 위젯 문구를 교체한다. 같은 로그인 세션에서 업무 이름, 선택 키, 저장값을 대조한다. [사용법](../i18n/README.md#admin-화면의-언어) · [실행 근거](../docs/status/TEST_EVIDENCE.md#l1-내장-admin-화면-번역) |
| 로그인한 계정의 언어와 시간대 | 기본 User 또는 프로젝트가 선택한 두 필드에 설정을 저장한다. 생성 프로젝트의 일반 모델을 Admin에서 등록·편집하고, 두 계정의 화면·API 및 재시작 후 SQLite/PostgreSQL의 같은 일정을 대조한다. [구성 방법](../identity/account/README.md#개인-표시-설정) · [브라우저 검사](../conformance/runserverproduct/testdata/starteraccount/preferences.cjs) · [실행 근거](../docs/status/TEST_EVIDENCE.md#l1-계정에-저장한-언어와-시간대) |
| 표준 HTTP 핸들러와 GoDj 화면의 조합 | 프랑스어 요청에 한국어 화면을 반환하면 응답은 한국어 독자 하나를 선언한다. 생성 앱의 같은 일정에 로그인한 두 사용자로 접근해 일반 화면·표준 핸들러의 인쇄 화면·JSON과 DB를 대조한다. [웹 검사](../web/http_handler_test.go) · [표준 핸들러의 사용자 설정](../identity/account/preferences_http_test.go) |

## 통합 검토

| 변경 묶음 | 해당 소스에서 확인한 원격 실행 |
|---|---|
| 시간대 폼·계정 언어·프로젝트 카탈로그 | [#57](https://github.com/progresshans/godj/actions/runs/48708387378), [#58 full](https://github.com/progresshans/godj/actions/runs/48723577341), [#59 full](https://github.com/progresshans/godj/actions/runs/48739095004) |
| 모델 폼·읽기 화면·검증 오류·Admin | [#60](https://github.com/progresshans/godj/actions/runs/48758310183), [#61](https://github.com/progresshans/godj/actions/runs/48773431366), [#62](https://github.com/progresshans/godj/actions/runs/48792352958), [#63](https://github.com/progresshans/godj/actions/runs/48829142205) |
| 선호 설정 저장·재시작·두 DB | [#64 CI](https://github.com/progresshans/godj/actions/runs/48854911263) · [Chromium 실행 원본](https://github.com/progresshans/godj/actions/runs/48854911263/artifacts/16561437133) |

통합 브랜치는 화면 전환 #55 위에서 L1 전체를 검토한다. 같은 CI checkout에서 독립 앱의 카탈로그 추출·병합·배포, 생성 앱의 3가지 계정 구성과 2개 DB, 한국어·영어 세션의 인쇄 화면과 설정 해제, Linux·Darwin 원본과 집계를 연결한다. 구현과 로컬 관측은 [테스트 증거](../docs/status/TEST_EVIDENCE.md#l1-통합-검토와-표준-http-응답)에 기록하고, Hosted 실행 식별자와 최종 판정은 [검토 브랜치](https://github.com/progresshans/godj/tree/feature/locale-integration)의 PR에 기록한다.
