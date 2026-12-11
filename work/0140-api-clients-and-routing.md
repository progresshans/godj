# GDJ-0140 API 응답과 클라이언트

[A2](../docs/EXECUTION_PLAN.md#모델-성장과-사용자-표현)는 [모델 중심 조립](0135-model-centered-form-admin-api.md)과 [프로젝트 기동](0137-project-core-startup.md)을 기반으로 한다. 개발자가 하나의 응답 선언을 바꿨을 때 실제 HTTP, OpenAPI와 소비자가 같은 의미를 읽어야 한다.

## 첫 사용 사례

Helpdesk의 레이블 사용량 API는 조회한 페이지와 현재 권한으로 볼 수 있는 합계를 사용해 이전·다음 페이지 번호를 선택적으로 제공한다. 집계할 값이 없는 레이블은 기존의 필수 지표를 명시적인 null로 보낸다. 조건과 값은 [typed 출력](../api/output/README.md)이 소유하고 [페이지 정책](../examples/helpdesk/label_usage.go)은 HTML과 API가 공유한다. 고정한 [DRF 관측](../conformance/runners/django/optional_output_reference.py)은 필드 생략, null, 빈 문자열, 거짓을 실제 응답으로 기록한다.

확인할 경로는 두 네이티브 DB의 [인증된 HTTP 조회](../examples/helpdesk/label_usage_test.go), [생성 Go 클라이언트](../api/openapi/consumertest/testdata/client/cmd/consumer/label_usage.go), [Chromium의 다음 페이지 요청](../examples/helpdesk/testdata/browser/label_usage_probe.js)이다. 페이지 이동이 추가 SQL을 만들거나 다른 카테고리의 행을 노출하는지도 함께 검사한다.

## A2 수용 범위

| 요구 | 실제 소비자에서 확인할 값 | 구현과 실행 원본 |
|---|---|---|
| A2-01 선택적 출력 | HTTP·OpenAPI·생성 클라이언트가 생략·null·빈 값·0·거짓·int64 경계를 구분한다. 동시 요청과 취소 시 부분 응답 게시 여부를 확인한다. [typed 출력](../api/output/README.md) | [출력 선언](../api/output/output.go) · [레이블 페이지](../examples/helpdesk/label_usage.go) · [취소·동시 요청](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553633104) · [DB 실행](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553817713) |
| A2-02 모델 viewset과 router | Article과 관계형 Helpdesk가 같은 공개 경로로 CRUD·업무 endpoint를 등록한다. 경로 충돌, 메서드, 모델 권한·객체 범위, 필터·페이지를 실제 요청으로 확인한다. [등록 방법](../docs/DEVELOPER_EXPERIENCE.md#모델의-api-경로-등록) | [공개 라우터](../api/viewset/router.go) · [Article](../examples/article/apiapp/openapi.go) · [Helpdesk](../examples/helpdesk/api.go) · [등록·경로 충돌](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15551184808) · [필터·메서드](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553817713) |
| A2-03 Go 클라이언트 | 고정 ogen으로 생성한 SDK를 외부 모듈이 버전 의존성으로 설치한다. 두 인증 방식, 본문·오류·헤더·큰 정수·생략·null을 실제 앱에서 확인한다. [Go 설치와 HTTP 계약](../api/openapi/consumertest/README.md) | [Go 모듈 설치](../api/openapi/consumertest/README.md) · [외부 Go 앱](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) |
| A2-04 브라우저 TypeScript | 게시한 문서를 CLI에 입력해 외부 앱을 빌드한다. 설치형 패키지, 같은 origin의 세션·CSRF, 상태별 응답과 정수 헤더, 생략·null·숫자 원문을 Chromium과 DB에서 확인한다. [브라우저 생성기](../api/openapi/typescript/README.md) | [npm 생성기](../api/openapi/typescript/README.md) · [브라우저 티켓 쓰기](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643) · [Article 클라이언트](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065) · [그룹 수정과 버전 헤더](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065) |
| A2-05 요청 제한 | 같은 자원으로 가는 단건·일괄 요청, 동시 요청과 계정 격리를 확인한다. 생성 클라이언트에서 429와 재시도 헤더를 읽는다. [요청 제한 근거](../docs/status/TEST_EVIDENCE.md#a2의-article-생성-요청-제한) | [계정별 제한](../api/throttle.go) · [동시 요청](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553817713) · [생성 클라이언트의 429](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) |
| A2-06 경로 버전 | 기존·v1·v2의 경로 생성과 응답·페이지, 두 서버 인스턴스에서의 권한·계정 한도·저장된 행을 비교한다. [버전 검증](../docs/status/TEST_EVIDENCE.md#a2의-article-경로-버전) | [Article API 버전](../examples/article/apiapp/versions.go) · [버전별 DB 동작](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553817713) · [v2 클라이언트](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) |
| A2-07 Browsable API와 문서 UI | 브라우저가 게시된 버전의 문서를 읽고 실제 읽기·쓰기 요청을 보낸다. 객체 권한과 CSRF의 성공·거절을 일반 API와 대조한다. [문서 화면의 검증](../docs/status/TEST_EVIDENCE.md#helpdesk-문서-화면과-객체-범위) | [문서 화면](../api/openapi/browse/browse.go) · [사이트 등록](../examples/article/internal/siteapp/siteapp.go) · [Article 브라우저](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065) · [Helpdesk 브라우저](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553518643) |
| A2-08 언어·배포 대상 확정 | Go와 브라우저 TypeScript를 포함해 지원할 언어·소비자·배포 형식을 확정하고, 선택한 각각의 지원 범위를 독립 설치와 실제 호출로 검증한다. 추가 언어 결정은 열려 있다. [Q-016](../docs/OPEN_QUESTIONS.md) | [언어와 소비자 결정](../docs/OPEN_QUESTIONS.md) · [Go 버전 모듈](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15553746818) · [npm 설치](https://github.com/progresshans/godj/actions/runs/46771687534/artifacts/15554085065) |

위 표의 실행 원본은 병합 커밋 `973fb303`의 full CI에서 확인했다. 브라우저는 Helpdesk·Article·Identity의 세션 요청을 사용하며, Go 서비스는 세션과 Bearer를 사용한다. 추가 언어·배포 대상은 Q-016에서 결정할 항목이다. [전체 실행](https://github.com/progresshans/godj/actions/runs/46771687534) · [Q-016](../docs/OPEN_QUESTIONS.md)

선택적 응답은 main `5ff58325`에서 SQLite·PostgreSQL의 인증된 페이지, 세 모드의 생성 Go 클라이언트와 Chromium의 필드 생략 검사를 통과했다. [PR 및 main 원본](../docs/status/TEST_EVIDENCE.md#a2-선택적-응답의-main-통합)

## 클라이언트별 배포와 사용 경로

앱이 게시한 HTTP 엔드포인트는 호출자가 선택한 HTTP 클라이언트로 사용할 수 있다. Article의 시작 예제는 같은 사이트에 로그인한 브라우저에서 `fetch`로 글을 작성한 뒤 `Location`으로 조회한다. 아래 표는 타입을 갖춘 호출 코드를 생성해서 설치하려는 앱의 선택지다. [직접 호출 예제](../README.md#sdk-없이-글-쓰고-읽기) · [실행 결과](../docs/status/TEST_EVIDENCE.md#article을-fetch로-호출)

| 대상 | 생성·설치 방법 | 인증과 실제 사용 경로 |
|---|---|---|
| Go 서비스 | ogen v1.24.0으로 일곱 문서의 SDK를 생성한다. 별도 앱이 모듈 ZIP을 버전 의존성으로 설치하고 필요한 패키지를 import한다. | Article·Identity의 세션과 Bearer, Helpdesk·Account의 세션, Article v2의 페이지·요청 제한을 실제 HTTP로 검사한다. [설치 방법](../api/openapi/consumertest/README.md#다른-go-애플리케이션에서-sdk-사용) · [체크섬과 실행 결과](../docs/status/TEST_EVIDENCE.md#a2의-버전-의존성으로-설치한-go-sdk) |
| 브라우저 TypeScript | openapi-typescript 7.13.0과 런타임에서 ES 모듈·타입 선언을 생성하고 npm tarball을 외부 앱에 설치 | 같은 origin의 세션 쿠키와 CSRF로 Helpdesk 21개, Article v2 8개, [Identity 그룹 3개](../examples/article/browser-client/identity-operations.json)의 연산을 제공한다. 정수 자릿수, 생략·null, 쓰기, 본문 없는 HEAD와 OPTIONS의 메서드 목록, 일정의 날짜와 마이크로초를 Chromium에서 비교한다. [Helpdesk 패키지](../examples/helpdesk/browser-client/README.md) · [Article 패키지](../examples/article/browser-client/README.md) |

외부 프로젝트가 생성기 tarball을 개발 의존성으로 설치해 두 SDK를 재생성했다. `54162dfd`에서 개발 의존성을 제거하고 남은 JSON 런타임으로 두 모듈을 로드했다. [설치·배포 검증](../docs/status/TEST_EVIDENCE.md#a2-생성기를-외부-프로젝트에-설치)

각 패키지가 제공하는 연산은 선택한 OpenAPI operation ID 목록에서 재현할 수 있다. 브라우저 생성기는 쿠키 인증과 공개 연산을 지원한다. 추가 클라이언트 언어와 해당 소비자·패키지 형식에 대한 결정은 [Q-016](../docs/OPEN_QUESTIONS.md)에서 추적한다.

Article v2의 Go SDK는 목록·상세의 GET·HEAD·OPTIONS, 단건 및 일괄 생성, 전체·부분 수정과 삭제를 제공한다. 설치한 외부 앱이 1·2페이지를 차례로 읽고 헤더와 쓰기 결과를 확인했고, SQLite와 PostgreSQL에서 같은 버전 경로와 저장된 행을 확인했다. [생성 범위와 로컬 검증](../docs/status/TEST_EVIDENCE.md#article-v2의-전체-go-sdk와-외부-앱)

## TypeScript 패키지에서 실제 API 사용

개발자는 애플리케이션이 게시한 문서에서 필요한 operation ID를 선택하고, 생성한 ES 모듈과 타입 선언을 패키징한다. [Helpdesk 예제](../examples/helpdesk/browser-client/README.md)의 독립 앱은 로그인한 세션으로 레이블 두 페이지를 읽고 집계가 없는 필드의 null과 생략된 페이지 번호를 구분한다. 티켓 요약의 양쪽 int64 경계는 JSON 숫자의 원래 자릿수에서 읽는다. [초기 읽기 패키지 검증](../docs/status/TEST_EVIDENCE.md#a2의-typescript-읽기-클라이언트)

쓰기 소비자는 레이블을 생성·조회·수정·삭제하고 확보 명령의 200과 201을 구분한다. OpenAPI의 세션·CSRF 선언으로 요청 헤더를 결정하며 ID와 JSON 정수의 원래 자릿수를 보존한다. 기존 Linux normal 통합 작업이 읽기 DB를 검증하고 종료한 다음 동일한 번들을 새 쓰기 DB에서 실행한다. 런타임의 감사 정책에 따라 새로 확보한 레이블의 add 기록을 다시 연 연결에서 확인한다. [사용 예와 연산](../examples/helpdesk/browser-client/README.md) · [로컬 Chromium과 SQLite 실행](../docs/status/TEST_EVIDENCE.md#a2의-브라우저-클라이언트로-레이블-쓰기)

Helpdesk의 설치형 TypeScript SDK는 main `57d75ad2`의 실제 Chromium·SQLite 검증을 통과했다. [브라우저 원본과 설치한 패키지](../docs/status/TEST_EVIDENCE.md#a2-브라우저-typescript-sdk의-main-통합)

## 모델에 API 경로 연결

Article과 Helpdesk 레이블에서 목록·생성·단건 조회·전체 및 부분 수정·삭제를 모델에 등록했다. 같은 등록에서 Article은 일괄 생성과 HEAD·OPTIONS, Helpdesk는 사용량 조회와 레이블 확보를 제공한다. SQLite와 PostgreSQL에서 Article의 필터·페이지 경계와 메서드, Helpdesk의 객체 범위와 쓰기를 검증했다. 생성한 외부 Go 클라이언트와 Chromium의 설치형 TypeScript 클라이언트도 실제 앱을 호출했다. 모델 라우터의 [main 전체 실행](https://github.com/progresshans/godj/actions/runs/46544457110)이 통과했다. [앱의 등록 방법](../docs/DEVELOPER_EXPERIENCE.md#모델의-api-경로-등록) · [실행 환경과 결과](../docs/status/TEST_EVIDENCE.md#a2의-모델-api-경로-등록)

## 계정별 요청 제한과 버전

Article의 단건·일괄 생성은 한 계정의 한도를 공유한다. SQLite와 PostgreSQL에서 권한과 CSRF, 입력 오류, 만료 경계, 같은 계정의 동시 요청을 확인했다. 외부 Go 클라이언트는 Bearer로 단건 생성 한도에 도달한 뒤 Session으로 일괄 생성의 429와 재시도 헤더를 읽었다. [개발자 설정](../docs/DEVELOPER_EXPERIENCE.md#단건-생성과-일괄-생성의-계정별-요청-한도) · [검증 결과](../docs/status/TEST_EVIDENCE.md#a2의-article-생성-요청-제한)

Article의 기존 경로와 v1·v2는 동일한 권한과 생성 한도를 사용한다. 기본 선택은 v1이고 v2는 페이지 번호와 크기를 함께 반환한다. SQLite·PostgreSQL, 두 사이트 인스턴스와 독립 Go 클라이언트로 버전별 경로·문서·저장된 행을 확인했다. [앱의 설정](../docs/DEVELOPER_EXPERIENCE.md#article-api의-경로-버전-선택) · [버전 검증 결과](../docs/status/TEST_EVIDENCE.md#a2의-article-경로-버전)

브라우저에서 v1·v2와 기존 경로를 선택하고 같은 계정의 생성 한도와 쓰기 양식을 확인했다. v1이 만든 행을 설치한 v2 TypeScript 패키지로 읽고 두 버전의 429 헤더와 다시 연 SQLite 행을 대조했다. [화면과 독립 클라이언트 근거](../docs/status/TEST_EVIDENCE.md#a2의-버전별-문서-화면과-브라우저-클라이언트)

Helpdesk 문서 화면에서 카테고리 밖의 실제 레이블 조회·수정을 거절하고, 선택한 레이블의 생성·수정·삭제를 일반 API와 대조했다. SQLite와 PostgreSQL의 문서·객체 조회, 고정 DRF의 queryset과 CSRF를 확인했다. [객체 범위 실행 근거](../docs/status/TEST_EVIDENCE.md#helpdesk-문서-화면과-객체-범위) 언어별 지원 연산과 인증 방식은 [Q-016](../docs/OPEN_QUESTIONS.md)에서 추적한다.

모델 라우터는 main `3afc06c5`에서 관련 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-모델-라우터의-main-통합)

main `1ad13760`에서 Article 생성 요청 제한 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-article-생성-요청-제한의-main-통합)

main `ef6bf1af`에서 Article API 경로 버전 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-article-경로-버전의-main-통합)

main `92c44227`에서 Article·Helpdesk API 문서 화면 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-article과-helpdesk-api-문서-화면의-main-통합)

main `677fae53`에서 외부 앱의 생성기와 Go SDK 설치 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-외부-생성기와-go-sdk-설치의-main-통합)

## 브라우저의 메서드 확인

설치한 Article SDK로 목록·단건의 HEAD와 OPTIONS를 호출해 검색 오류, 없는 페이지·행, 로그인 여부에 따른 상태와 허용 메서드를 비교한다. 목록 HEAD에서 받은 CSRF 토큰은 같은 세션의 쓰기에 사용했다. [브라우저·DRF 관측과 남은 생성 범위](../docs/status/TEST_EVIDENCE.md#a2-브라우저-sdk의-head와-options)

main `e6e85d32`에서 독립 네이티브 소스 검증 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#긴-체크아웃의-네이티브-소스-검증-main-통합)

Helpdesk의 세 일정 조회는 설치한 SDK에 날짜·UTC 마이크로초를 문자열로 제공한다. 실제 브라우저 응답과 다시 연 티켓 행으로 검증했다. [일정 조회의 실행과 남은 Ticket 연산](../docs/status/TEST_EVIDENCE.md#a2-브라우저-sdk의-날짜와-일정)

main `52112cca`에서 브라우저 SDK의 HTTP 메서드 조회 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-브라우저-sdk의-메서드-조회-main-통합)

Ticket SDK는 티켓 단건·일괄 쓰기와 우선순위 명령을 제공한다. JSON 원문은 `jsonDocument`로 전달하며 모델이 계산한 해시를 응답에서 읽는다. SQLite의 실제 브라우저 요청 15건과 PostgreSQL에서 저장 시 확장된 숫자·해시를 대조했다. [생성 범위와 실제 HTTP·DB 근거](../docs/status/TEST_EVIDENCE.md#a2-브라우저-sdk의-ticket-모델-필드)

main `3f58d4bc`에서 브라우저 SDK의 Helpdesk 일정 조회 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-브라우저-sdk의-일정-조회-main-통합)

Article이 게시한 Identity 문서로 그룹의 `If-Revision`을 보내고 성공 응답의 `Revision`을 `bigint`로 읽는다. 세션 문서 다섯 개의 개별 생성·타입 검사와 브라우저의 실제 그룹 편집, SQLite·PostgreSQL의 재조회를 확인했다. [조건부 그룹 수정 근거](../docs/status/TEST_EVIDENCE.md#a2-브라우저의-조건부-그룹-수정)

Identity 문서 화면에서 그룹 조회 권한으로 버전 헤더를 읽고, 변경 권한으로 수정과 오래된 편집의 412를 확인했다. SQLite·PostgreSQL에서 화면과 독립 SDK의 저장 행을 다시 대조했다. [권한과 실제 헤더·DB 검증](../docs/status/TEST_EVIDENCE.md#identity-문서-화면에서-그룹-버전으로-편집)

Article npm 패키지는 그룹용 ES 모듈과 타입 선언을 `@godj-example/article-client/identity`로 제공한다. 두 Node 버전에서 설치하고 Chromium에서 그룹 편집을 검증했다. [설치 경로와 실행 근거](../docs/status/TEST_EVIDENCE.md#article-패키지에서-identity-그룹-클라이언트-설치)

main `36cc7ce3`에서 브라우저 SDK의 Ticket 모델 읽기·쓰기 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-브라우저-sdk의-ticket-모델-main-통합)

main `973fb303`에서 Identity 그룹의 조건부 편집 실행 원본을 확인했다. [PR과 main 검증](../docs/status/TEST_EVIDENCE.md#a2-identity-그룹-조건부-편집의-main-통합)
