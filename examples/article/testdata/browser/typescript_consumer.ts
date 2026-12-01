import { request } from "@godj-example/article-client";

export async function exercise(v1ID: string) {
  const first = await request("godj_conformance:version-v2__article-list");
  if (first.status !== 200 || first.body.count !== 2n || first.body.page !== 1n || first.body.page_size !== 2n) {
    throw new Error("Expected the two Articles already committed by the explorer.");
  }
  const csrfToken = first.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("No CSRF token on authenticated v2 read.");
  const shared = await request("godj_conformance:version-v2__article-detail", {path: {id: BigInt(v1ID)}});
  if (shared.status !== 200 || shared.body.id !== BigInt(v1ID) || shared.body.title !== "Version one from explorer") {
    throw new Error("The installed package could not read the v1 Article.");
  }
  const created = await request("godj_conformance:version-v2__article-create", {
    csrfToken, body: {title: "Version two from installed client", summary: null},
  });
  if (created.status !== 201 || created.body.summary !== null || created.body.published ||
      created.headers.get("Location") !== "/api/v2/articles/" + created.body.id + "/") throw new Error("Wrong v2 creation response.");
  const full = await request("godj_conformance:version-v2__article-list");
  if (full.status !== 200 || full.body.count !== 3n || !full.body.next) throw new Error("Missing v2 next page.");
  const next = new URL(full.body.next, location.origin);
  if (next.origin !== location.origin || next.pathname !== "/api/v2/articles/" || next.searchParams.get("page") !== "2") {
    throw new Error("Wrong v2 navigation target.");
  }
  const last = await request("godj_conformance:version-v2__article-list", {query: {page: "2"}});
  if (last.status !== 200 || last.body.page !== 2n || last.body.page_size !== 2n || last.body.results.length !== 1 ||
      last.body.previous !== "/api/v2/articles/" || last.body.next !== null) throw new Error("Wrong last v2 page.");
  const denied = await request("godj_conformance:version-v2__article-bulk-create", {
    csrfToken, body: [{title: "Over quota"}],
  });
  if (denied.status !== 429 || denied.body.code !== "throttled" || denied.headers.get("Retry-After") !== "60" ||
      denied.headers.get("Cache-Control") !== "no-store") throw new Error("Missing shared quota response.");
  return {v1_id: shared.body.id.toString(), v2_id: created.body.id.toString(), location: created.headers.get("Location"),
    pages: [first.body.page.toString(), last.body.page.toString()], count: full.body.count.toString(),
    denied: denied.status, retry_after: denied.headers.get("Retry-After")};
}
