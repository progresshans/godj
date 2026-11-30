# OpenAPI에서 브라우저 읽기 클라이언트 생성

GoDj 애플리케이션의 OpenAPI 3.1 문서에서 사용할 GET operation ID를 선택한다. 생성한 TypeScript 모듈의 `get`은 경로의 query 타입과 HTTP 상태별 응답 본문 타입을 제공한다. 브라우저에서는 같은 origin의 session cookie로 요청하고, 헤더는 `Headers`로 돌려준다. [실제 Helpdesk 패키지](../../../examples/helpdesk/browser-client/README.md)

저장소 루트에서 다음 명령으로 Helpdesk 클라이언트를 다시 생성할 수 있다.

```sh
npm ci --prefix api/openapi/typescript
node api/openapi/typescript/generate.mjs \
  api/openapi/consumertest/testdata/client/specs/helpdesksession.json \
  examples/helpdesk/browser-client/src/client.ts \
  helpdesk:label-usage helpdesk:ticket-summary
```

타입은 openapi-typescript 7.13.0과 TypeScript 5.9.3으로 생성한다. `int64`는 query와 응답에서 `bigint`다. jsonc-parser 3.3.1의 토큰 위치를 이용해 JSON에 있는 정수의 원래 자릿수를 읽는다. `double`은 유한한 `number`, Decimal과 Duration은 문자열이다. 선택적 필드는 생략 여부를 보존하고 nullable 필드는 명시적 `null`을 허용한다. [타입 생성기](https://openapi-ts.dev/node) · [JSON 토큰과 위치](https://github.com/microsoft/node-jsonc-parser)

현재 범위는 고정 경로의 GET, scalar query, 쿠키 세션 또는 공개 읽기, 상태별 JSON 또는 plain text 응답이다. 응답에는 닫힌 객체, 배열, nullable 값과 같은 문서의 schema 참조를 쓸 수 있다. 지원하지 않는 연산이나 참조는 생성 단계에서 오류를 내고 기존 출력 파일을 보존한다. 응답의 기본 한도는 1 MiB이며 `maxResponseBytes`로 8 MiB까지 지정할 수 있다. 브라우저 외부의 테스트에서는 `baseURL`과 표준 `fetch` 구현을 주입할 수 있다.

외부 패키지 설치와 브라우저 실행은 같은 Helpdesk fixture를 사용한다. fixture가 실제 라우트에서 만든 문서로 소스를 다시 생성하고 패키지를 컴파일한 뒤, 독립 앱에 tarball을 설치한다. Chromium은 그 앱에서 실제 API로 요청한다. [패키지 검증](verify-client.mjs) · [브라우저 소비자](../../../examples/helpdesk/testdata/browser/typescript_consumer.ts)
