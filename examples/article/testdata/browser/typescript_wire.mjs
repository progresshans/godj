import assert from "node:assert/strict";
import { request } from "@godj-example/article-client";

const baseURL = "https://example.invalid";
const exact = 9223372036854775807n;
const row = await request("godj_conformance:version-v2__article-detail", {path: {id: exact}}, {
  baseURL, fetch: async url => {
    assert.equal(url.pathname, "/api/v2/articles/" + exact + "/");
    return new Response('{"id":9223372036854775807,"title":"Exact","published":false,"summary":null,"slug":null}',
      {headers: {"Content-Type": "application/json"}});
  },
});
assert.equal(row.body.id, exact);
const denied = await request("godj_conformance:version-v2__article-bulk-create",
  {csrfToken: "fixture-token", body: [{title: "Article"}]}, {
    baseURL, fetch: async (url, init) => {
      assert.equal(url.pathname, "/api/v2/articles/bulk/");
      assert.equal(new Headers(init.headers).get("X-Godj-Csrftoken"), "fixture-token");
      return new Response('{"code":"throttled","errors":[]}', {status: 429, headers: {"Content-Type": "application/json", "Retry-After": "60"}});
    },
  });
assert.equal(denied.status, 429);
assert.equal(denied.headers.get("Retry-After"), "60");
assert.equal(denied.body.code, "throttled");
await assert.rejects(() => request("godj_conformance:version-v2__article-list", {}, {
  baseURL, fetch: async () => new Response('{"count":0,"next":null,"previous":null,"results":[]}', {headers: {"Content-Type": "application/json"}}),
}));
console.log(JSON.stringify(["exact Article ID", "typed 429 and retry header", "v2 page requires its version fields"]));
