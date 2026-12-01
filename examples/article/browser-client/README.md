# Article v2 브라우저 클라이언트

Article 앱의 `/api/v2/openapi.json`에서 목록·단건 조회, 단건·일괄 생성, 두 조회 경로의 `HEAD`와 `OPTIONS`를 선택해 만든 ES 모듈이다. 저장소 루트에서 `npm ci --prefix examples/article/browser-client`와 `npm run build --prefix examples/article/browser-client`를 실행한다. 해당 디렉터리에서 `npm pack`으로 만든 tarball을 브라우저 앱에 설치한다.

```ts
import { request } from "@godj-example/article-client";

const page = await request("godj_conformance:version-v2__article-list");
if (page.status === 200) {
  const csrfToken = page.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("Missing CSRF token");
  const saved = await request("godj_conformance:version-v2__article-create", {
    csrfToken, body: { title: "First Article" },
  });
  if (saved.status === 201) console.log(saved.body.id, saved.headers.get("Location"));
  if (saved.status === 429) console.log(saved.headers.get("Retry-After"));
}
```

같은 origin에서 로그인한 세션을 사용한다. ID·페이지 번호·크기는 `bigint`다. 생성 한도는 같은 계정의 다른 버전 및 단건·일괄 경로와 공유한다. [지원 연산](operations.json) · [생성 도구](../../../api/openapi/typescript/README.md)

본문을 내려받을 필요가 없는 상세 조회에는 `HEAD`를 쓴다. 성공과 403·404 모두 `body`가 `undefined`이고, HTTP 상태와 응답 헤더는 읽을 수 있다. `OPTIONS`의 `Allow`와 JSON `methods`는 해당 URL에 등록된 메서드를 알려 준다. 각 쓰기 요청에는 그 연산의 권한과 CSRF 정책이 적용된다.

```ts
const path = { id: 1n };
const head = await request("godj_conformance:version-v2__article-detail-head", { path });
const options = await request("godj_conformance:version-v2__article-detail-options", { path });
if (options.status === 200) console.log(head.status, options.body.methods, options.headers.get("Allow"));
```
