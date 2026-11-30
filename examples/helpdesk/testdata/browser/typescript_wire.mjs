import assert from "node:assert/strict";
import { request } from "@godj-example/helpdesk-client";

const id = "helpdesk:label-usage";
const wire = '{"category":{"id":-9223372036854775808,"name":"서비스"},"page":1,"page_size":20,"next_page":2,"usage":"all","factor":"1","delta":"0","elapsed_factor":"1","elapsed_divisor":"1","total_labels":9223372036854775807,"results":[]}';
const checks = [];
async function respond(body, status = 200, type = "application/json; charset=utf-8", options = {}) {
  return request(id, { query: { p: 1n } }, { baseURL: "https://example.invalid", fetch: async (input, init) => {
    assert.equal(input.href, "https://example.invalid/api/labels/usage/?p=1");
    assert.equal(init.method, "GET");
    assert.equal(init.credentials, "same-origin");
    return new Response(body, { status, headers: { "Content-Type": type, "X-Godj-Csrftoken": "test-token" } });
  }, ...options });
}
const ok = await respond(wire);
assert.equal(ok.body.category.id, -9223372036854775808n);
assert.equal(ok.body.total_labels, 9223372036854775807n);
assert.equal(ok.body.next_page, 2n);
assert.equal(Object.hasOwn(ok.body, "previous_page"), false);
assert.equal(ok.headers.get("X-Godj-Csrftoken"), "test-token");
checks.push("lossless signed endpoints and omitted member");
for (const [before, after] of [
  ["9223372036854775807", "9223372036854775808"], ["-9223372036854775808", "-9223372036854775809"],
  ['"page":1', '"page":1.0'], ['"page":1', '"page":1e0'], ['"next_page":2', '"next_page":null'],
  ['"next_page":2', '"next_page":50002'], ['"page_size":20,', ""], ['"page":1', '"page":1,"page":1'],
  ['"usage":"all"', '"undeclared":"all","usage":"all"'], ['"results":[]', '"results":[],'], ['"results":[]', '"results":/* comment */[]'],
]) {
  await assert.rejects(() => respond(wire.replace(before, after)), TypeError);
}
checks.push("rejects invalid types ranges duplicates and non-JSON");
const withFactor = value => wire.replace('"factor":"1"', '"factor":' + JSON.stringify(value));
for (const value of ["-0", "1".repeat(1000), "1" + "0".repeat(1000), "0." + "0".repeat(999) + "1"]) {
  assert.equal((await respond(withFactor(value))).body.factor, value);
}
for (const value of ["1".repeat(1001), "1" + "0".repeat(1001), "0." + "0".repeat(1000) + "1", "1.0"]) {
  await assert.rejects(() => respond(withFactor(value)), TypeError);
}
const row = { id: 1, name: "분류🗂", total: 1, open: 1, closed: 0, expected_cost_total: null,
  adjusted_cost_total: null, effort_average: null, elapsed_total: "-1 23:59:59.999999", adjusted_elapsed_total: null };
const withRow = item => wire.replace('"results":[]', '"results":' + JSON.stringify([item]));
assert.equal((await respond(withRow(row))).body.results[0].elapsed_total, row.elapsed_total);
await assert.rejects(() => respond(withRow({ ...row, elapsed_total: "00:00:00.000000" })), TypeError);
await assert.rejects(() => respond(withRow({ ...row, name: String.fromCharCode(0xd800) })), TypeError);
checks.push("canonical decimals durations and Unicode scalar strings");
const failure = await respond("Internal Server Error\n", 500, "text/plain");
assert.equal(failure.status, 500);
assert.equal(failure.body, "Internal Server Error\n");
await assert.rejects(() => respond("{}", 500, "application/json"), TypeError);
await assert.rejects(() => respond(wire, 201), TypeError);
checks.push("declared error status and representation");
const bytes = new TextEncoder().encode(wire);
const split = bytes.indexOf(0xec) + 1;
assert(split > 0);
const stream = new ReadableStream({ start(controller) {
  controller.enqueue(bytes.slice(0, split)); controller.enqueue(bytes.slice(split)); controller.close();
} });
assert.equal((await respond(stream, 200, "application/json", { maxResponseBytes: bytes.length })).body.category.name, "서비스");
await assert.rejects(() => respond(wire, 200, "application/json", { maxResponseBytes: bytes.length - 1 }), RangeError);
await assert.rejects(() => respond(new Uint8Array([0xff])), TypeError);
checks.push("streams bounded UTF-8 before publishing a result");
let sent = false;
const options = { baseURL: "https://example.invalid", fetch: async () => { sent = true; throw new Error("unexpected request"); } };
await assert.rejects(() => request(id, { query: { p: 1 } }, options), TypeError);
await assert.rejects(() => request(id, { query: { p: 1n << 63n } }, options), TypeError);
await assert.rejects(() => request(id, { query: { unknown: "field" } }, options), TypeError);
await assert.rejects(() => request(id, null, options), TypeError);
await assert.rejects(() => request(id, [], options), TypeError);
await assert.rejects(() => request(id, {}, { ...options, signal: AbortSignal.abort() }), { name: "AbortError" });
assert.equal(sent, false);
checks.push("invalid query and pre-cancelled calls make no request");
const write = { path: { id: 9223372036854775807n }, csrfToken: "test-token", body: { name: "책🗂" } };
let writes = 0;
const transport = { baseURL: options.baseURL, fetch: async (url, init) => {
  writes++;
  assert.equal(url.pathname, "/api/labels/9223372036854775807/");
  assert.equal(init.credentials, "same-origin");
  assert.equal(init.redirect, "error");
  assert.equal(init.headers.get("X-Godj-Csrftoken"), "test-token");
  if (init.method === "DELETE") {
    assert.equal(init.body, null);
    assert.equal(init.headers.has("Content-Type"), false);
    return new Response(null, { status: 204 });
  }
  assert.equal(init.method, "PATCH");
  assert.equal(init.headers.get("Content-Type"), "application/json");
  assert.equal(init.body, JSON.stringify(write.body));
  return new Response('{"id":9223372036854775807,"name":"책🗂","category":1}', { headers: { "Content-Type": "application/json" } });
} };
const bytesSent = new TextEncoder().encode(JSON.stringify(write.body)).length;
assert.equal((await request("helpdesk:label-patch", write, { ...transport, maxRequestBytes: bytesSent })).body.id, write.path.id);
const empty = await request("helpdesk:label-delete", { path: write.path, csrfToken: write.csrfToken }, transport);
assert.equal(empty.status, 204);
assert.equal(empty.body, undefined);
// As observed in Chromium, an actual 204 may still expose a stream.
function streamed204(bytes) {
  const response = new Response(bytes);
  Object.defineProperty(response, "status", { value: 204 });
  return request("helpdesk:label-delete", { path: write.path, csrfToken: write.csrfToken },
    { ...transport, fetch: async () => response });
}
assert.equal((await streamed204(new Uint8Array())).body, undefined);
await assert.rejects(() => streamed204(new Uint8Array([0xef, 0xbb, 0xbf])), TypeError);
checks.push("writes use exact path segments JSON CSRF and bodyless responses");
await assert.rejects(() => request("helpdesk:label-patch", write, { ...transport, maxRequestBytes: bytesSent - 1 }), RangeError);
for (const invalid of [{ body: { name: undefined } }, { body: { name: "Desk", category: 1n } }, { body: null },
  { path: { id: -1n } }, { path: { id: 42 } }, { path: { unknown: 1n } }, { csrfToken: "" }]) {
  await assert.rejects(() => request("helpdesk:label-patch", { ...write, ...invalid }, transport), TypeError);
}
await assert.rejects(() => request("helpdesk:label-update", { ...write, body: {} }, transport), TypeError);
await assert.rejects(() => request("helpdesk:label-delete", write, transport), TypeError);
assert.equal(writes, 2);
checks.push("invalid write input and byte budgets stop before transport");
console.log(JSON.stringify(checks));
