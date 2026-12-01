import assert from "node:assert/strict";
import { jsonDocument, request } from "@godj-example/helpdesk-client";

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

const instant = "2024-02-29T00:00:00.000001Z", leapDay = "2024-02-29";
const calendar = { category: { id: 1, name: "Calendar" }, page: 1, page_size: 20, as_of: instant,
  period: "day", time_zone: "UTC", from_date: "0001-01-01", until_date: "9999-12-31", total_groups: 1,
  results: [{ period_start: leapDay, first_due_at: instant, last_due_at: null, total: 1, open: 0, overdue: 0 }] };
async function calendarReply(value) {
  return request("helpdesk:deadline-calendar", { query: { as_of: instant } },
    { baseURL: options.baseURL, fetch: async () => Response.json(value) });
}
const day = await calendarReply(calendar);
assert.equal(day.body.as_of, instant);
assert.equal(day.body.results[0].period_start, leapDay);
assert.equal(day.body.results[0].last_due_at, null);
for (const invalid of [
  { from_date: "1900-02-29" }, { until_date: "0000-01-01" }, { from_date: "2024-04-31" },
  { as_of: "2024-02-29T00:00:00.000Z" }, { as_of: "2024-02-29T00:00:00.000001999Z" },
  { as_of: "2024-02-29T01:00:00.000001+01:00" }, { as_of: "2024-02-29t00:00:00.000001z" },
  { as_of: "2024-02-30T00:00:00.000001Z" }, { as_of: "2024-02-29T00:00:60.000001Z" },
  { results: [{ ...calendar.results[0], last_due_at: instant + "\n" }] },
]) await assert.rejects(() => calendarReply({ ...calendar, ...invalid }), TypeError);
checks.push("calendar dates and UTC instants retain exact Gregorian days and six digits");

const service = { category: calendar.category, page: 1, page_size: 20, shift: "00:00:00", min_start: null, total_tickets: 1 };
const slot = { id: 1, subject: "Clock", service_on: leapDay, service_at: "00:00:00", elapsed: "00:00:00.000001",
  due_at: null, service_start: instant, adjusted_start: instant, finish_at: instant, deadline_slack: null };
const serviceReply = row => request("helpdesk:service-preview", {},
  { baseURL: options.baseURL, fetch: async () => Response.json({ ...service, results: [row] }) });
for (const clock of [null, "00:00:00", "23:59:59.999999"]) {
  const reply = await serviceReply({ ...slot, service_at: clock });
  assert.equal(reply.body.results[0].service_at, clock);
}
for (const clock of ["24:00:00", "00:00:00.000000", "12:00:00.1", "12:00:00Z"]) {
  await assert.rejects(() => serviceReply({ ...slot, service_at: clock }), TypeError);
}
checks.push("service clocks distinguish midnight microseconds and null");

const exact = '{"":9007199254740993,"deep":[-0,1.2300,1e+999,1e-999],"literal":"not JSON twice"}';
const document = jsonDocument(exact);
assert.equal(document.text, exact);
assert.equal(Object.isFrozen(document), true);
for (const bad of ['{"x":1,"\\u0078":2}', '{"x":"\\u0000"}', '"\\ud800"', '{"\\udc00":1}', '1 2', '/*a*/0', '[1,]',
  '['.repeat(64) + '0' + ']'.repeat(64), '['.repeat(65) + ']'.repeat(65),
  '[' + '0,'.repeat(16_384) + '0]', '9'.repeat(4097), '"' + '<'.repeat(180_000) + '"']) {
  assert.throws(() => jsonDocument(bad));
}
assert.equal(jsonDocument('['.repeat(63) + '0' + ']'.repeat(63)).text.length, 127);
assert.equal(jsonDocument('['.repeat(64) + ']'.repeat(64)).text.length, 128);
assert.equal(jsonDocument('9'.repeat(4096)).text.length, 4096);
checks.push("JSON field retains numeric tokens and validates Unicode duplicate names and model budgets");

const uuid = "ec3f1530-c1ce-4e26-a0b0-4e4a24e37b20";
const ticket = { id: 1, subject: "Wire", details: null, closed: false, category: 1, priority: "__priority__", resolution: null,
  due_at: null, reviewed: null, service_on: null, service_at: null, elapsed: null, effort: null, expected_cost: null,
  external_reference: uuid, external_payload: "__json__", external_payload_digest: "AQ==", external_url: null, labels: [] };
const line = JSON.stringify(ticket).replace('"__priority__"', "9223372036854775807").replace('"__json__"', exact);
const ticketReply = wire => request("helpdesk:ticket-list", {},
  { baseURL: options.baseURL, fetch: async () => new Response("[" + wire + "]", { headers: { "Content-Type": "application/json" } }) });
const observedTicket = (await ticketReply(line)).body[0];
assert.equal(observedTicket.priority, 9223372036854775807n);
assert.equal(observedTicket.external_payload.text, exact);
assert.equal(observedTicket.external_payload_digest, "AQ==");
for (const invalid of [
  line.replace(uuid, uuid.toUpperCase()), line.replace(uuid, uuid.replaceAll("-", "")),
  line.replace('"AQ=="', '"AR=="'), line.replace('"AQ=="', '"AQ="'), line.replace('"AQ=="', '"_Q=="'),
  line.replace(exact, '{"same":1,"same":2}'), line.replace(exact, '['.repeat(70) + '0' + ']'.repeat(70)),
]) await assert.rejects(() => ticketReply(invalid));
checks.push("ticket reads preserve legacy int64 UUID raw JSON and canonical base64");

const sentTickets = [];
const save = body => request("helpdesk:ticket-create", { csrfToken: "fixture", body: { subject: "Wire", ...body } },
  { baseURL: options.baseURL, fetch: async (_url, init) => {
    sentTickets.push(init.body);
    return new Response(line, { status: 201, headers: { "Content-Type": "application/json" } });
  } });
await save({ priority: -1n, external_payload: document, external_reference: uuid });
assert.ok(sentTickets[0].includes('"external_payload":' + exact));
await save({ external_payload: null });
await save({});
assert.ok(sentTickets[1].includes('"external_payload":null'));
assert.equal(sentTickets[2].includes("external_payload"), false);
for (const invalid of [{ priority: 2n }, { priority: 1 }, { external_reference: uuid.toUpperCase() },
                       { external_payload: { text: '{"forged":true}' } }, { external_payload: 9007199254740992 }]) {
  await assert.rejects(() => save(invalid), TypeError);
}
assert.equal(sentTickets.length, 3);
checks.push("ticket writes enforce bigint choices and distinguish omission null and validated JSON");
console.log(JSON.stringify(checks));
