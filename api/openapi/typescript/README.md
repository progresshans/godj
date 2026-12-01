# OpenAPI에서 브라우저 클라이언트 생성

GoDj 앱이 게시한 OpenAPI 3.1 문서에서 필요한 operation ID를 선택한다. 생성되는 TypeScript 모듈의 `request`는 경로 변수·query·JSON 본문을 연산별 타입으로 받고, 응답을 상태 코드별 본문 타입과 `Headers`로 돌려준다.

## 외부 TypeScript 프로젝트에서 사용

생성기 tarball을 `generator.tgz`로 프로젝트에 두고 개발 의존성으로 설치한다. 생성된 모듈은 실행 중에도 `jsonc-parser`를 사용하므로 앱의 런타임 의존성에 함께 등록한다.

```sh
npm install --save-dev ./generator.tgz
npm install --save-exact jsonc-parser@3.3.1
```

앱이 게시한 문서를 `openapi.json`으로 저장한다. Helpdesk에서 레이블 목록과 상세를 사용할 경우 다음 명령으로 클라이언트를 만든다.

```sh
./node_modules/.bin/godj-openapi-typescript openapi.json src/client.ts \
  helpdesk:label-list helpdesk:label-detail
```

연산을 JSON 문자열 배열로 관리하면 `--operations operations.json`을 전달한다. 생성할 TypeScript 파일은 OpenAPI 문서와 연산 목록과 다른 파일로 지정한다. 문서나 연산 선택이 잘못됐거나 출력이 입력 파일을 가리키면 명령이 오류를 반환하고 입력과 이전 생성물을 보존한다.

## GoDj 저장소에서 예제 재생성

저장소 루트에서 다음 명령으로 Helpdesk 패키지의 21개 연산을 다시 생성한다. operation ID를 명령행에 직접 나열해도 된다.

```sh
npm ci --prefix api/openapi/typescript
node api/openapi/typescript/generate.mjs \
  api/openapi/consumertest/testdata/client/specs/helpdesksession.json \
  examples/helpdesk/browser-client/src/client.ts \
  --operations examples/helpdesk/browser-client/operations.json
```

브라우저는 같은 origin의 쿠키로 GET·HEAD·OPTIONS·POST·PUT·PATCH·DELETE를 호출한다. 세션 쓰기에는 인증된 조회 응답에서 읽은 마스킹된 `csrfToken`을 요청마다 전달한다. 클라이언트가 문서에 선언된 헤더에 토큰을 넣고 브라우저가 HttpOnly 쿠키를 보낸다. [GoDj 저장소](https://github.com/progresshans/godj)

`HEAD` 응답은 문서에 선언된 상태별로 헤더와 `undefined` 본문을 돌려준다. `Content-Length`에는 대응하는 GET 표현의 크기가 올 수 있다. `OPTIONS`에서는 선언된 표현을 읽고, 본문이 없는 `OPTIONS`와 204·205도 `undefined`로 반환한다. [HTTP HEAD와 표현 헤더](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.2) · [설치형 Article 예제](https://github.com/progresshans/godj/tree/main/examples/article/browser-client)

Identity의 그룹 수정처럼 OpenAPI가 정수 요청 헤더를 선언하면 `headers: { "If-Revision": revision }`으로 `bigint`를 전달한다. 이름은 생성된 타입의 표기를 사용한다. SDK가 범위와 바이트 한도를 확인한 뒤 십진수로 보내며, 선택적 헤더를 생략하면 서버의 기본값을 사용한다. 응답의 `headers`에서는 Fetch가 제공한 헤더를 읽고, `integerHeaders`에서는 해당 상태에 선언된 정수를 `bigint`로 읽는다. 필수 정수 헤더의 누락이나 중복·범위 초과는 응답 판독 오류다. [브라우저의 헤더 처리](https://fetch.spec.whatwg.org/#concept-header) · [GoDj 헤더 선언](https://github.com/progresshans/godj/blob/main/api/parameters/README.md#header)

타입은 openapi-typescript 7.13.0과 TypeScript 5.9.3으로 생성한다. 경로·query·JSON의 `int64`는 `bigint`다. 요청 정수는 원래 자릿수로 인코딩하고 응답 정수는 jsonc-parser 3.3.1의 토큰 위치에서 읽는다. `double`은 유한한 `number`, Decimal과 Duration은 문자열이다. 객체의 선택적 필드는 생략할 수 있고 nullable 필드는 명시적 `null`을 받는다. 두 표현은 PATCH에서도 구분된다. [타입 생성기](https://openapi-ts.dev/node) · [JSON 토큰과 위치](https://github.com/microsoft/node-jsonc-parser)

`date`는 연도 1부터 9999까지의 그레고리력 날짜 문자열이다. GoDj의 `x-godj-datetime` 정책을 선언한 `date-time`도 문자열로 전달한다. 입력에는 오프셋을 포함할 수 있으며 서버가 마이크로초 아래 자릿수를 버린다. 응답에서는 UTC의 여섯 자리 소수초를 보존한다. 달력 날짜는 시간대 변환 없이 읽을 수 있다. [OpenAPI 날짜·시각 형식](https://spec.openapis.org/registry/format/date-time.html) · [GoDj의 시각 계약](https://github.com/progresshans/godj/blob/main/internal/temporal/datetime.go)

현재 범위는 사이트 루트 기준 경로, 문자열·int64 경로 변수, scalar query, JSON 쓰기, 공개 또는 쿠키 인증, 상태별 JSON·plain text·빈 응답이다. 닫힌 객체·배열·nullable 값과 같은 문서의 schema 참조를 지원한다. 지원하지 않는 인증 방식이나 참조는 생성 단계에서 오류를 내며, 마지막으로 생성한 파일을 보존한다. 요청·응답 각각의 기본 한도는 1 MiB다. `maxRequestBytes`·`maxResponseBytes`로 각각 8 MiB까지 지정할 수 있다.

GoDj의 JSON 모델 필드는 `jsonDocument(source)`로 만든다. 숫자를 JavaScript의 `number`로 바꾸면 큰 정수나 소수의 원래 자릿수를 잃을 수 있다. `JSONDocument.text`는 그 값을 수신한 JSON 표현 그대로 돌려준다. 서버에서 객체 키를 정렬하거나 DB가 숫자 표현을 정규화할 수 있다. 중복 키, 잘못된 유니코드, 모델의 크기·깊이 한도 초과는 쓰기 전에 오류가 된다. nullable 필드의 SQL NULL은 `null`로 전달한다. [GoDj JSON 값 계약](https://github.com/progresshans/godj/blob/main/jsonvalue/value.go)

정수 선택지가 있는 필드는 허용값마다 `bigint` 리터럴 타입을 생성한다. 단건 쓰기에서 티켓의 우선순위로 `-1n`, `0n`, `1n`을 사용할 수 있다. 응답 문서가 모든 int64를 허용하면 과거에 저장된 값도 읽는다. UUID는 소문자와 하이픈을 쓴 문자열이며 바이너리는 패딩을 포함한 표준 Base64다. 클라이언트는 디코딩한 바이트 수를 기준으로 길이를 확인한다.

검증기는 실행 중인 Helpdesk·Article의 문서를 사용한다. 외부 프로젝트에 설치한 생성기로 두 SDK 소스를 재생성해 저장된 소스와 대조한다. Chromium은 패키징한 SDK로 실제 앱에 요청을 보내고, 서버 종료 뒤 새 SQLite 연결에서 남은 행을 확인한다.
