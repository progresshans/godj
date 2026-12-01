import { jsonDocument, request, type JSONDocument } from "@godj-example/helpdesk-client";

// Compile-only examples for the independent application's API contract.
export async function typeChecks() {
  const ticket = await request("helpdesk:ticket-create", { csrfToken: "token", body: {
    subject: "SDK", priority: -1n, external_payload: jsonDocument('{"n":9007199254740993}'),
  } });
  // @ts-expect-error Only the declared integer choices are accepted on input.
  await request("helpdesk:ticket-patch", { path: { id: 1n }, csrfToken: "x", body: { priority: 2n } });
  // @ts-expect-error An ordinary JS object cannot retain arbitrary JSON number tokens.
  await request("helpdesk:ticket-update", { path: { id: 1n }, csrfToken: "x", body: { subject: "x", external_payload: { n: 2 } } });
  // @ts-expect-error Only the server assigns the payload digest.
  await request("helpdesk:ticket-create", { csrfToken: "x", body: { subject: "x", external_payload_digest: "AA==" } });
  if (ticket.status === 201) {
    const json: JSONDocument | null = ticket.body.external_payload;
    const legacyPriority: bigint | null = ticket.body.priority;
    const digest: string | null = ticket.body.external_payload_digest;
    return [json?.text, legacyPriority, digest];
  }
  // @ts-expect-error The calendar needs an explicit reference instant.
  await request("helpdesk:deadline-calendar", { query: { from_date: "2024-02-29" } });
  // @ts-expect-error JavaScript Date would discard submillisecond precision.
  await request("helpdesk:deadline-preview", { query: { as_of: new Date() } });
  const calendar = await request("helpdesk:deadline-calendar", { query: { as_of: "2024-02-29T00:00:00.000001Z" } });
  if (calendar.status === 200) {
    const day: string | null = calendar.body.results[0]!.period_start;
    const instant: string | null = calendar.body.results[0]!.first_due_at;
    // @ts-expect-error A calendar group can represent unset deadlines.
    const requiredDate: string = calendar.body.results[0]!.period_start;
    return [day, instant, requiredDate];
  }
  // @ts-expect-error An int64 query value must retain all its digits.
  await request("helpdesk:label-usage", { query: { p: 1 } });
  // @ts-expect-error The query enum comes from the operation's schema.
  await request("helpdesk:label-usage", { query: { usage: "orphan" } });
  // @ts-expect-error Unknown operations have no overload.
  await request("helpdesk:missing");
  // @ts-expect-error Authenticated writes require a CSRF token.
  await request("helpdesk:label-create", { body: { name: "Desk" } });
  // @ts-expect-error The server owns the category and generated ID.
  await request("helpdesk:label-create", { csrfToken: "token", body: { name: "Desk", category: 1n } });
  // @ts-expect-error A PUT must supply the required name.
  await request("helpdesk:label-update", { path: { id: 1n }, csrfToken: "token", body: {} });
  // @ts-expect-error Path identifiers use bigint.
  await request("helpdesk:label-detail", { path: { id: 1 } });
  await request("helpdesk:label-patch", { path: { id: 1n }, csrfToken: "token", body: {} });
  const removed = await request("helpdesk:label-delete", { path: { id: 1n }, csrfToken: "token" });
  if (removed.status === 204) {
    const empty: undefined = removed.body;
    return empty;
  }
  const reply = await request("helpdesk:label-usage", { query: { p: 2n } });
  if (reply.status === 200) {
    const page: bigint | undefined = reply.body.previous_page;
    const average: number | null = reply.body.results[0]!.effort_average;
    // @ts-expect-error A previous page can be absent.
    const alwaysPresent: bigint = reply.body.previous_page;
    return [page, average, alwaysPresent];
  }
  if (reply.status === 500) return reply.body.toUpperCase();
  return reply.body.code;
}
