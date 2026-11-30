import { get } from "@godj-example/helpdesk-read-client";

// This application imports the installed SDK. None of its calls can reach the
// Go model or the generator's workspace.
export async function verify() {
  const labels = "helpdesk:label-usage";
  const summary = "helpdesk:ticket-summary";
  const cases: string[] = [];
  function check(value: boolean, name: string) {
    if (!value) throw new Error(name);
    cases.push(name);
  }
  const first = await get(labels);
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
  const last = await get(labels, { p: next });
  check(last.status === 200 && last.body.previous_page === 1n && !Object.hasOwn(last.body, "next_page") &&
    last.body.results.length === 5, "external client follows the published page");
  const unused = await get(labels, { usage: "unused" });
  if (unused.status !== 200 || unused.body.results.length !== 1) throw new Error("unused label");
  const row = unused.body.results[0]!;
  check(row.total === 0n && Object.hasOwn(row, "effort_average") && row.effort_average === null &&
    row.expected_cost_total === null && !Object.hasOwn(unused.body, "next_page"), "required null and absent metadata");
  const upper = await get(summary);
  const lower = await get(summary, { p: 2n });
  check(upper.status === 200 && upper.body.results.some(r => r.priority === null) &&
    upper.body.results.some(r => r.priority === 9223372036854775807n && r.raise_to_priority === r.priority && !r.would_change) &&
    lower.status === 200 && lower.body.results.some(r => r.priority === -9223372036854775808n), "both signed int64 boundaries over HTTP");
  const invalid = await get(labels, { factor: "1.00" });
  check(invalid.status === 400 && invalid.body.code.length > 0 && Array.isArray(invalid.body.errors),
    "typed invalid query response");
  const anonymous = await get(labels, {}, { fetch: (url, init) => fetch(url, { ...init, credentials: "omit" }) });
  check(anonymous.status === 403 && anonymous.body.code === "not_authenticated", "anonymous typed denial");
  return { cases };
}
