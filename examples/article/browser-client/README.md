# Article v2 브라우저 클라이언트

Article 앱의 `/api/v2/openapi.json`에서 목록·단건 조회·단건 생성·일괄 생성을 선택해 만든 ES 모듈이다. 저장소 루트에서 `npm ci --prefix examples/article/browser-client`와 `npm run build --prefix examples/article/browser-client`를 실행한다. 해당 디렉터리에서 `npm pack`으로 만든 tarball을 브라우저 앱에 설치한다.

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
