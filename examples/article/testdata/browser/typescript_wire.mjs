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
assert.equal(denied.integerHeaders["Retry-After"], 60n);
assert.equal(denied.body.code, "throttled");
await assert.rejects(() => request("godj_conformance:version-v2__article-list", {}, {
  baseURL, fetch: async () => new Response('{"count":0,"next":null,"previous":null,"results":[]}', {headers: {"Content-Type": "application/json"}}),
}));
const checks = ["exact Article ID", "typed 429 and retry header", "v2 page requires its version fields"];
const head = "godj_conformance:version-v2__article-detail-head";
for (const status of [200, 403, 404, 406, 500]) {
  const result = await request(head, {path: {id: exact}}, {baseURL, fetch: async (url, init) => {
    assert.equal(init.method, "HEAD");
    assert.equal(url.pathname, "/api/v2/articles/" + exact + "/");
    assert.equal(init.body, null);
    return new Response(new Uint8Array(), {status, headers: {"Content-Type": "application/json", "Content-Length": "137"}});
  }});
  assert.equal(result.status, status);
  assert.equal(result.headers.get("Content-Length"), "137");
  assert.equal(result.body, undefined);
}
checks.push("HEAD retains representation headers and empty status bodies");
let canceled = false;
await assert.rejects(() => request(head, {path: {id: exact}}, {baseURL, fetch: async () => new Response(
  new ReadableStream({start(controller) {controller.enqueue(Uint8Array.of(65));}, cancel() {canceled = true;}}),
)}), /Unexpected bytes/);
assert.equal(canceled, true);
await assert.rejects(() => request(head, {path: {id: exact}}, {baseURL,
  fetch: async () => new Response(null, {status: 201})}), /Undeclared API response/);
for (const extra of [{body: {}}, {csrfToken: "unexpected"}]) {
  await assert.rejects(() => request(head, {path: {id: exact}, ...extra}, {baseURL,
    fetch: async () => assert.fail("unexpected HEAD input reached the transport")}), TypeError);
}
checks.push("HEAD rejects bytes undeclared status and unexpected input");

const options = "godj_conformance:version-v2__article-list-options";
const methods = ["GET", "HEAD", "OPTIONS", "POST"];
const reply = await request(options, {}, {baseURL, fetch: async (_url, init) => {
  assert.equal(init.method, "OPTIONS");
  assert.equal(init.body, null);
  return new Response(JSON.stringify({methods}), {headers: {"Content-Type": "application/json", Allow: methods.join(", ")}});
}});
assert.deepEqual(reply.body.methods, methods);
assert.equal(reply.headers.get("Allow"), methods.join(", "));
await assert.rejects(() => request(options, {}, {baseURL, fetch: async () => new Response(
  JSON.stringify({methods: ["GET", "HEAD", "OPTIONS", "PATCH"]}), {headers: {"Content-Type": "application/json"}})}), TypeError);
checks.push("OPTIONS validates its declared method representation");
console.log(JSON.stringify(checks));
