import { get } from "@godj-example/helpdesk-read-client";

// Compile-only examples for the independent application's API contract.
export async function typeChecks() {
  // @ts-expect-error An int64 query value must retain all its digits.
  await get("helpdesk:label-usage", { p: 1 });
  // @ts-expect-error The query enum comes from the operation's schema.
  await get("helpdesk:label-usage", { usage: "orphan" });
  // @ts-expect-error Unknown operations have no overload.
  await get("helpdesk:missing");
  const reply = await get("helpdesk:label-usage", { p: 2n });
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
