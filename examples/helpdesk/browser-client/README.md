# Helpdesk 브라우저 클라이언트

레이블 사용량과 티켓 요약을 같은 origin의 Helpdesk 세션으로 읽는 TypeScript 패키지다. 저장소 루트에서 다음 명령을 실행하면 ES 모듈과 타입 선언을 포함한 `.tgz` 파일이 이 디렉터리에 생긴다.

```sh
npm ci --prefix examples/helpdesk/browser-client
npm run build --prefix examples/helpdesk/browser-client
(cd examples/helpdesk/browser-client && npm pack)
```

브라우저 앱에서 tarball을 `npm install ./godj-example-helpdesk-read-client-0.0.0.tgz`로 설치한다. 앱 번들러에서 다음처럼 사용한다.

```ts
import { get } from "@godj-example/helpdesk-read-client";

const first = await get("helpdesk:label-usage", { usage: "all" });
if (first.status === 200 && first.body.next_page !== undefined) {
  const next = await get("helpdesk:label-usage", { p: first.body.next_page });
  if (next.status === 200) console.log(next.body.results);
}
```

`int64` 값은 `bigint`이고, 집계 대상이 없는 필수 지표는 `null`이다. 존재하는 상태 코드로 응답을 좁히면 성공 데이터, JSON 오류 또는 문자열 오류를 해당 타입으로 읽을 수 있다. 요청 취소에는 세 번째 인자의 `signal`을 사용한다.
