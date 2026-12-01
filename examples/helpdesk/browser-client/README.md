# Helpdesk 브라우저 클라이언트

같은 origin의 Helpdesk 세션으로 티켓과 레이블을 읽고 쓰는 TypeScript 패키지다. 티켓 일괄 생성·수정, 우선순위 올리기, 마감 달력과 서비스 일정 조회도 지원한다. 저장소 루트에서 다음 명령을 실행하면 `examples/helpdesk/browser-client/`에 ES 모듈과 타입 선언을 담은 tarball이 생긴다.

```sh
npm ci --prefix examples/helpdesk/browser-client
npm run build --prefix examples/helpdesk/browser-client
(cd examples/helpdesk/browser-client && npm pack)
```

브라우저 앱에서 `npm install ./godj-example-helpdesk-client-0.0.0.tgz`로 설치하고 앱 번들러에서 모듈을 가져온다. 로그인한 사용자가 기존 레이블을 조회하고 이름을 바꾸는 예다.

```ts
import { request } from "@godj-example/helpdesk-client";

const path = { id: 1n };
const current = await request("helpdesk:label-detail", { path });
if (current.status === 200) {
  const csrfToken = current.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("Missing CSRF token");
  const saved = await request("helpdesk:label-patch", {
    path, csrfToken, body: { name: "Support" },
  });
  if (saved.status === 200) console.log(saved.body.name);
}
```

`int64`는 `bigint`이므로 큰 식별자도 그대로 전달할 수 있다. 레이블 사용량에서 집계할 값이 없는 필수 지표는 `null`이고 다음 페이지가 없으면 `next_page` 필드를 생략한다. 입력 오류는 400, 권한·CSRF 거부는 403 응답으로 받는다. 성공한 DELETE는 204와 빈 본문을 돌려준다. 요청 취소에는 세 번째 인자의 `signal`을 사용한다. [지원 연산](operations.json) · [소스 생성 방법](../../../api/openapi/typescript/README.md)

티켓에 외부 시스템의 JSON을 기록할 때는 원문을 전달한다. 다음 함수는 인증된 조회에서 받은 CSRF 토큰을 사용한다. 서버는 저장된 JSON에서 SHA-256을 계산해 `external_payload_digest`에 Base64로 반환한다.

```ts
import { jsonDocument, request } from "@godj-example/helpdesk-client";

async function recordTicket(id: bigint, csrfToken: string) {
  const saved = await request("helpdesk:ticket-patch", {
    path: { id }, csrfToken,
    body: { priority: 1n, external_payload: jsonDocument('{"order":9007199254740993}') },
  });
  if (saved.status === 200) return saved.body.external_payload_digest;
}
```

`PATCH`에서 `external_payload`를 생략하면 이전 값을 유지한다. 명시적으로 `null`을 보내면 본문과 해시가 함께 비워진다. JSON 응답의 `.text`에서는 서버가 전송한 숫자의 자릿수를 그대로 읽을 수 있다.

마감 달력에는 기준 시각과 조회할 시간대를 전달한다. `period_start`는 해당 시간대의 날짜이며 `first_due_at`는 마이크로초까지 포함하는 UTC 문자열이다. 마감이 없는 그룹에서는 둘 다 `null`이다.

```ts
const page = await request("helpdesk:deadline-calendar", {
  query: { as_of: "2024-02-29T09:00:00.000001+09:00", time_zone: "Asia/Seoul" },
});
if (page.status === 200) {
  for (const group of page.body.results) console.log(group.period_start, group.first_due_at);
}
```
