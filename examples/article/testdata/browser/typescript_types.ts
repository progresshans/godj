import { request } from "@godj-example/article-client";

export async function contract() {
  // @ts-expect-error The public path identifier is an int64.
  await request("godj_conformance:version-v2__article-detail", {path: {id: 10}});
  // @ts-expect-error Authenticated JSON writes need the CSRF token.
  await request("godj_conformance:version-v2__article-create", {body: {title: "Missing token"}});
  const page = await request("godj_conformance:version-v2__article-list");
  if (page.status === 200) {
    const label: bigint = page.body.page_size;
    return label;
  }
}
