# OpenAPI에서 브라우저 클라이언트 생성

GoDj 앱이 게시한 OpenAPI 3.1 문서에서 필요한 operation ID를 선택한다. 생성되는 ES 모듈의 `request`는 경로 변수·query·JSON 본문을 연산별 타입으로 받고, 응답을 상태 코드별 본문 타입과 `Headers`로 돌려준다. [Helpdesk 패키지 사용 예](../../../examples/helpdesk/browser-client/README.md)

저장소 루트에서 다음 명령으로 Helpdesk가 사용하는 아홉 연산을 다시 생성한다. JSON 목록 대신 operation ID를 명령행에 직접 나열할 수도 있다.

```sh
npm ci --prefix api/openapi/typescript
node api/openapi/typescript/generate.mjs \
  api/openapi/consumertest/testdata/client/specs/helpdesksession.json \
  examples/helpdesk/browser-client/src/client.ts \
  --operations examples/helpdesk/browser-client/operations.json
```

브라우저는 같은 origin의 쿠키로 GET·POST·PUT·PATCH·DELETE를 호출한다. 세션 쓰기에는 인증된 조회 응답에서 읽은 마스킹된 `csrfToken`을 요청마다 전달한다. 클라이언트가 문서에 선언된 헤더에 토큰을 넣고 브라우저가 HttpOnly 쿠키를 보낸다. 본문이 없는 204·205 응답의 `body`는 `undefined`다. [실제 세션 소비자](../../../examples/helpdesk/testdata/browser/typescript_consumer.ts)

타입은 openapi-typescript 7.13.0과 TypeScript 5.9.3으로 생성한다. 경로·query·JSON의 `int64`는 `bigint`다. 요청 정수는 원래 자릿수로 인코딩하고 응답 정수는 jsonc-parser 3.3.1의 토큰 위치에서 읽는다. `double`은 유한한 `number`, Decimal과 Duration은 문자열이다. 객체의 선택적 필드는 생략할 수 있고 nullable 필드는 명시적 `null`을 받는다. 두 표현은 PATCH에서도 구분된다. [타입 생성기](https://openapi-ts.dev/node) · [JSON 토큰과 위치](https://github.com/microsoft/node-jsonc-parser)

현재 범위는 사이트 루트 기준 경로, 문자열·int64 경로 변수, scalar query, JSON 쓰기, 공개 또는 쿠키 인증, 상태별 JSON·plain text·빈 응답이다. 닫힌 객체·배열·nullable 값과 같은 문서의 schema 참조를 지원한다. 지원하지 않는 인증 방식이나 참조는 생성 단계에서 오류를 내며, 마지막으로 생성한 파일을 보존한다. 요청·응답 각각의 기본 한도는 1 MiB다. `maxRequestBytes`·`maxResponseBytes`로 각각 8 MiB까지 지정할 수 있다.

검증기는 실행 중인 Helpdesk의 문서로 소스를 다시 생성해 tarball을 만들고 독립 앱에 설치한다. Chromium에서 읽기와 쓰기를 서로 다른 SQLite DB에 실행한다. 쓰기 후에는 새 연결로 남은 행과 감사 기록을 읽는다. [패키지 검증](verify-client.mjs) · [브라우저와 DB 검증](../../../scripts/ci/helpdesk_browser.py)
