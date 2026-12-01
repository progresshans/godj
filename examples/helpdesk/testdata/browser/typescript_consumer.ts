import { jsonDocument, request } from "@godj-example/helpdesk-client";

async function readSchedules() {
  const asOf = "2024-02-29T09:00:00.000001999+09:00";
  const shift = "00:00:00.000001";
  const leap = "2024-02-29";
  const preview = await request("helpdesk:deadline-preview", { query: { as_of: asOf, shift } });
  const bounded = await request("helpdesk:deadline-calendar", { query: { as_of: asOf, from_date: leap, until_date: leap } });
  const eastern = await request("helpdesk:deadline-calendar", { query: { as_of: asOf, time_zone: "US/Eastern" } });
  const service = await request("helpdesk:service-preview", { query: { shift } });
  const filtered = await request("helpdesk:service-preview", { query: { shift, min_start: asOf } });
  if (preview.status !== 200 || bounded.status !== 200 || eastern.status !== 200 || service.status !== 200 || filtered.status !== 200) {
    throw new Error("The installed client could not read the Helpdesk schedules.");
  }
  const calendar = "helpdesk:deadline-calendar";
  const invalid = await request(calendar, { query: { as_of: asOf, from_date: "1900-02-29" } });
  const missingZone = await request("helpdesk:deadline-preview", { query: { as_of: "2024-02-29T00:00:00" } });
  const guest = await request(calendar, { query: { as_of: "invalid" } },
    { fetch: (url, init) => fetch(url, { ...init, credentials: "omit" }) });
  if (invalid.status !== 400 || missingZone.status !== 400 || guest.status !== 403) throw new Error("Wrong schedule admission or field response.");
  const first = service.body.results[0]!, group = eastern.body.results[0]!;
  return {
    preview: { as_of: preview.body.as_of, due: preview.body.results.slice(0, 3).map(row => row.due_at),
      adjusted: preview.body.results.slice(0, 3).map(row => row.adjusted_due_at) },
    bounded: { dates: [bounded.body.from_date, bounded.body.until_date], periods: bounded.body.results.map(row => row.period_start) },
    eastern: { zone: eastern.body.time_zone, periods: eastern.body.results.map(row => row.period_start),
      total: String(group.total), first: group.first_due_at, last: group.last_due_at },
    service: { id: String(first.id), day: first.service_on, clock: first.service_at, elapsed: first.elapsed,
      start: first.adjusted_start, finish: first.finish_at, slack: first.deadline_slack },
    filtered: { min: filtered.body.min_start, total: String(filtered.body.total_tickets), first: String(filtered.body.results[0]!.id) },
    errors: [invalid.body.errors.map(item => [item.field, item.code]), missingZone.body.errors.map(item => [item.field, item.code]), guest.body.code],
  };
}

// This application imports the installed SDK. None of its calls can reach the
// Go model or the generator's workspace.
export async function verifyReads() {
  const labels = "helpdesk:label-usage";
  const summary = "helpdesk:ticket-summary";
  const cases: string[] = [];
  function check(value: boolean, name: string) {
    if (!value) throw new Error(name);
    cases.push(name);
  }
  const first = await request(labels);
  if (first.status !== 200) throw new Error("authenticated label page");
  const token = first.headers.get("X-Godj-Csrftoken");
  check(Boolean(token) && first.headers.get("Cache-Control") === "no-store", "session response headers");
  check(first.body.total_labels === 25n && first.body.results.length === 20 &&
    !Object.hasOwn(first.body, "previous_page") && first.body.next_page === 2n, "optional next label page");
  const label = first.body.results[0]!;
  check(label.name === "Desk & <one>" && label.id === 1n && label.expected_cost_total === "0.3" && label.effort_average === 2,
    "exact decimal and floating metric");
  const next = first.body.next_page;
  if (next === undefined) throw new Error("expected another label page");
  const last = await request(labels, { query: { p: next } });
  check(last.status === 200 && last.body.previous_page === 1n && !Object.hasOwn(last.body, "next_page") &&
    last.body.results.length === 5, "external client follows the published page");
  const unused = await request(labels, { query: { usage: "unused" } });
  if (unused.status !== 200 || unused.body.results.length !== 1) throw new Error("unused label");
  const row = unused.body.results[0]!;
  check(row.total === 0n && Object.hasOwn(row, "effort_average") && row.effort_average === null &&
    row.expected_cost_total === null && !Object.hasOwn(unused.body, "next_page"), "required null and absent metadata");
  const upper = await request(summary);
  const lower = await request(summary, { query: { p: 2n } });
  check(upper.status === 200 && upper.body.results.some(r => r.priority === null) &&
    upper.body.results.some(r => r.priority === 9223372036854775807n && r.raise_to_priority === r.priority && !r.would_change) &&
    lower.status === 200 && lower.body.results.some(r => r.priority === -9223372036854775808n), "both signed int64 boundaries over HTTP");
  const invalid = await request(labels, { query: { factor: "1.00" } });
  check(invalid.status === 400 && invalid.body.code.length > 0 && Array.isArray(invalid.body.errors),
    "typed invalid query response");
  const anonymous = await request(labels, {}, { fetch: (url, init) => fetch(url, { ...init, credentials: "omit" }) });
  check(anonymous.status === 403 && anonymous.body.code === "not_authenticated", "anonymous typed denial");
  return { cases, schedules: await readSchedules() };
}

async function writeTickets(csrfToken: string) {
  const before = await request("helpdesk:ticket-list");
  if (before.status !== 200 || before.body.length !== 1) throw new Error("The label writes changed the ticket population.");
  const seed = before.body[0]!;
  if (seed.subject !== "Existing browser ticket" || seed.external_payload !== null || seed.external_reference !== null ||
      seed.external_payload_digest !== null) throw new Error("Unexpected stored ticket fixture.");
  const payload = jsonDocument('{"scientific":1e+80,"nested":[null,"text"],"decimal":1.2300,"amount":9007199254740993}');
  const reference = "ec3f1530-c1ce-4e26-a0b0-4e4a24e37b20";
  const created = await request("helpdesk:ticket-create", { csrfToken, body: {
    subject: "  SDK exact ticket  ", priority: -1n, external_reference: reference, external_payload: payload,
  } });
  if (created.status !== 201 || created.body.subject !== "SDK exact ticket" || created.body.priority !== -1n ||
      created.body.external_reference !== reference || !created.body.external_payload) throw new Error("Ticket creation lost its model values.");
  const path = { id: created.body.id };
  const detail = await request("helpdesk:ticket-detail", { path });
  if (detail.status !== 200 || detail.body.ticket.external_payload?.text !== created.body.external_payload.text) throw new Error("Wrong saved JSON.");
  const cleared = await request("helpdesk:ticket-patch", { path, csrfToken, body: { external_payload: null, priority: null } });
  if (cleared.status !== 200 || cleared.body.external_payload !== null || cleared.body.external_payload_digest !== null || cleared.body.priority !== null ||
      cleared.body.external_reference !== reference) throw new Error("PATCH lost the difference between null and omission.");
  const replaced = await request("helpdesk:ticket-update", { path, csrfToken, body: {
    subject: "SDK replacement", external_reference: reference, external_payload: jsonDocument('"JSON text"'), priority: 0n,
  } });
  if (replaced.status !== 200 || replaced.body.external_payload?.text !== '"JSON text"') throw new Error("PUT changed a JSON string document.");
  const invalid = await request("helpdesk:ticket-bulk-create", { csrfToken, body: [
    { subject: "SDK rejected companion" }, { subject: "SDK duplicate", external_reference: reference },
  ] });
  if (invalid.status !== 400) throw new Error("The duplicate UUID allowed a partial bulk write.");
  const many = await request("helpdesk:ticket-bulk-create", { csrfToken, body: [{ subject: "SDK low" }, { subject: "SDK normal" }] });
  if (many.status !== 201 || many.body.length !== 2) throw new Error("Expected two created tickets.");
  const low = many.body[0]!.id, normal = many.body[1]!.id;
  const changed = await request("helpdesk:ticket-bulk-update", { csrfToken, body: [
    { id: low, priority: -1n, external_payload: jsonDocument("[-0,1.00e-4]") }, { id: normal, priority: 0n },
  ] });
  if (changed.status !== 200 || changed.body[0]?.external_payload?.text !== "[-0,1.00e-4]") throw new Error("Bulk update changed a number token.");
  const raised = await request("helpdesk:ticket-raise-priority", { csrfToken, body: { ids: [normal, low] } });
  if (raised.status !== 200 || raised.body.length !== 2) throw new Error("Priority action returned the wrong tickets.");
  for (const id of [path.id, low, normal]) {
    const removed = await request("helpdesk:ticket-delete", { path: { id }, csrfToken });
    if (removed.status !== 204 || removed.body !== undefined) throw new Error("Ticket deletion returned a representation.");
  }
  const missing = await request("helpdesk:ticket-detail", { path });
  if (missing.status !== 404 || missing.body.code !== "not_found") throw new Error("The deleted ticket is still visible.");
  const retained = await request("helpdesk:ticket-patch", { csrfToken, path: { id: seed.id }, body: {
    priority: 1n, external_reference: reference, external_payload: payload,
  } });
  const final = await request("helpdesk:ticket-list");
  if (retained.status !== 200 || final.status !== 200 || final.body.length !== 1 || final.body[0]?.id !== seed.id) {
    throw new Error("Final ticket population differs from the selected account's writes.");
  }
  return { id: String(seed.id), created: String(path.id), bulk: [String(low), String(normal)],
    created_json: created.body.external_payload.text, created_base64: created.body.external_payload_digest,
    updated_json: changed.body[0].external_payload.text,
    priorities: raised.body.map(ticket => [String(ticket.id), String(ticket.priority)]),
    rejected_fields: invalid.body.errors.map(error => [error.field, error.code, error.params.find(p => p.key === "index")?.value]),
    retained_json: retained.body.external_payload?.text,
    uuid: retained.body.external_reference, base64: retained.body.external_payload_digest, remaining: final.body.map(row => String(row.id)) };
}

export async function verifyWrites() {
  const cases: string[] = [];
  function check(value: boolean, name: string) {
    if (!value) throw new Error(name);
    cases.push(name);
  }
  const initial = await request("helpdesk:label-list");
  if (initial.status !== 200 || initial.body.count !== 2n) throw new Error("unexpected initial labels");
  let csrfToken = initial.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("missing session CSRF token");
  const denied = await request("helpdesk:label-create", { csrfToken: "invalid", body: { name: "Denied SDK label" } });
  check(denied.status === 403 && denied.body.code === "csrf_rejected", "server refuses an invalid write token");
  const invalid = await request("helpdesk:label-create", { csrfToken, body: { name: " " } });
  check(invalid.status === 400 && invalid.body.code === "validation_error" && invalid.body.errors.length > 0,
    "server returns typed field validation");
  const created = await request("helpdesk:label-create", { csrfToken, body: { name: "  SDK draft  " } });
  if (created.status !== 201) throw new Error("label create");
  const path = { id: created.body.id };
  check(path.id > 2n && created.body.name === "SDK draft" && created.body.category === 1n, "create normalizes the name and assigns the category");
  const detail = await request("helpdesk:label-detail", { path });
  if (detail.status !== 200) throw new Error("label detail");
  csrfToken = detail.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("missing CSRF token on detail");
  check(detail.body.id === path.id && detail.body.name === "SDK draft", "detail reads the created row");
  const reused = await request("helpdesk:label-ensure", { csrfToken, body: { name: "SDK draft" } });
  check(reused.status === 200 && !reused.body.created && reused.body.label.id === path.id, "ensure reuses the existing scoped label");
  const patch = await request("helpdesk:label-patch", { csrfToken, path, body: { name: "SDK patched" } });
  const emptyPatch = await request("helpdesk:label-patch", { csrfToken, path, body: {} });
  check(patch.status === 200 && emptyPatch.status === 200 && patch.body.name === "SDK patched" &&
    emptyPatch.body.name === patch.body.name && emptyPatch.body.id === path.id, "PATCH preserves an omitted name");
  const replaced = await request("helpdesk:label-update", { csrfToken, path, body: { name: "SDK replaced" } });
  check(replaced.status === 200 && replaced.body.id === path.id && replaced.body.name === "SDK replaced", "PUT updates the same row");
  const saved = await request("helpdesk:label-ensure", { csrfToken, body: { name: "SDK retained" } });
  if (saved.status !== 201) throw new Error("ensure creation");
  const retained = saved.body.label.id;
  check(saved.body.created && retained > 2n && retained !== path.id && saved.body.label.name === "SDK retained",
    "ensure returns the newly committed label");
  const deleted = await request("helpdesk:label-delete", { csrfToken, path });
  const absent = await request("helpdesk:label-detail", { path });
  check(deleted.status === 204 && deleted.body === undefined && absent.status === 404 && absent.body.code === "not_found",
    "DELETE returns no content and a fresh detail returns not found");
  const final = await request("helpdesk:label-list", { query: { search: "SDK" } });
  check(final.status === 200 && final.body.count === 1n && final.body.items[0]?.id === retained, "filtered list contains only the retained label");
  return { cases, deleted_id: String(path.id), retained_id: String(retained), tickets: await writeTickets(csrfToken) };
}
