import { request } from "@godj-example/article-client";

async function discover(id: bigint) {
  const anonymous = {fetch: (url: RequestInfo | URL, init?: RequestInit) => fetch(url, {...init, credentials: "omit"})};
  const absent = {path: {id: 9223372036854775807n}};
  const list = await request("godj_conformance:version-v2__article-list-head");
  const detail = await request("godj_conformance:version-v2__article-detail-head", {path: {id}});
  const invalid = await request("godj_conformance:version-v2__article-list-head", {query: {search: "x".repeat(65)}});
  const missingPage = await request("godj_conformance:version-v2__article-list-head", {query: {page: "bad"}});
  const missing = await request("godj_conformance:version-v2__article-detail-head", absent);
  const guest = await request("godj_conformance:version-v2__article-list-head", {}, anonymous);
  const heads = [list, detail, invalid, missingPage, missing, guest];
  const csrfToken = list.headers.get("X-Godj-Csrftoken");
  const emptyHeads = heads.every(r => r.body === undefined);
  if (!emptyHeads || heads.map(r => r.status).join() !== "200,200,400,404,404,403" || !csrfToken) {
    throw new Error("Unexpected HEAD responses " + heads.map(r => r.status + "/" + typeof r.body).join(", ") +
      " with a masked token present: " + Boolean(csrfToken));
  }
  const collection = await request("godj_conformance:version-v2__article-list-options");
  const resource = await request("godj_conformance:version-v2__article-detail-options", absent);
  const denied = await request("godj_conformance:version-v2__article-list-options", {}, anonymous);
  if (collection.status !== 200 || resource.status !== 200 || denied.status !== 403 || denied.body.code !== "not_authenticated") {
    throw new Error("OPTIONS discovery or its session admission differed from the published API.");
  }
  const listAllow = collection.headers.get("Allow"), detailAllow = resource.headers.get("Allow");
  if (listAllow !== collection.body.methods.join(", ") || detailAllow !== resource.body.methods.join(", ")) {
    throw new Error("The Allow headers and JSON method inventories differ.");
  }
  return {csrfToken, observation: {
    heads: heads.map(r => r.status), empty_heads: emptyHeads, session_csrf: Boolean(csrfToken),
    list_allow: listAllow, detail_allow: detailAllow, anonymous_options: denied.body.code,
  }};
}

export async function exercise(v1ID: string) {
  const first = await request("godj_conformance:version-v2__article-list");
  if (first.status !== 200 || first.body.count !== 2n || first.body.page !== 1n || first.body.page_size !== 2n) {
    throw new Error("Expected the two Articles already committed by the explorer.");
  }
  if (!first.headers.get("X-Godj-Csrftoken")) throw new Error("No CSRF token on authenticated v2 read.");
  const {csrfToken, observation} = await discover(BigInt(v1ID));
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
  if (denied.status !== 429 || denied.body.code !== "throttled" || denied.integerHeaders["Retry-After"] !== 60n || denied.headers.get("Retry-After") !== "60" ||
      denied.headers.get("Cache-Control") !== "no-store") throw new Error("Missing shared quota response.");
  return {v1_id: shared.body.id.toString(), v2_id: created.body.id.toString(), location: created.headers.get("Location"),
    pages: [first.body.page.toString(), last.body.page.toString()], count: full.body.count.toString(),
    denied: denied.status, retry_after: denied.headers.get("Retry-After"), discovery: observation};
}
