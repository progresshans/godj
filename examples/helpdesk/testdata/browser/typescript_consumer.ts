import { request } from "@godj-example/helpdesk-client";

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
  return { cases };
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
  return { cases, deleted_id: String(path.id), retained_id: String(retained) };
}
