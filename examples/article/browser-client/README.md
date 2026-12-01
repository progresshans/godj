# Article과 Identity 브라우저 클라이언트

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

일괄 생성이 429를 반환하면 `result.integerHeaders["Retry-After"]`에서 대기 시간을 `bigint` 초 단위로 읽을 수 있다.

## 그룹 조회와 수정

같은 tarball의 `@godj-example/article-client/identity`는 Article 사이트가 게시한 `/api/identity/openapi.json`에 따라 그룹 목록·단건 조회·부분 수정을 제공한다. 변경 권한이 있는 세션에서 조회한 버전과 CSRF 토큰을 수정 요청에 전달한다. [지원 연산](identity-operations.json) · [실제 브라우저 소비자](../testdata/browser/identity_consumer.ts)

```ts
import { request } from "@godj-example/article-client/identity";

const path = { id: "1" };
const current = await request("godj_conformance:groups-detail", { path });
if (current.status === 200) {
  const csrfToken = current.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("Missing CSRF token");
  const updated = await request("godj_conformance:groups-Patch", {
    path, csrfToken, headers: { "If-Revision": current.integerHeaders.Revision },
    body: { fields: { name: "Editors" } },
  });
  if (updated.status === 200) console.log(updated.integerHeaders.Revision);
  if (updated.status === 412) console.log("그룹을 다시 읽고 편집 내용을 확인하세요.");
}
```
