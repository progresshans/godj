import { request } from "@godj-example/article-client";

export async function contract() {
  const head = await request("godj_conformance:version-v2__article-detail-head", {path: {id: 10n}});
  const empty: undefined = head.body;
  // @ts-expect-error A HEAD response has no Article representation, including on success.
  if (head.status === 200) head.body.title;
  // @ts-expect-error HEAD does not take a request body.
  await request("godj_conformance:version-v2__article-list-head", {body: {title: "unexpected"}});
  const discovery = await request("godj_conformance:version-v2__article-list-options");
  if (discovery.status === 200) {
    const method: "GET" | "HEAD" | "OPTIONS" | "POST" = discovery.body.methods[0]!;
    void method;
  } else if (discovery.status === 403) {
    const code: string = discovery.body.code;
    void code;
  }
  void empty;
  // @ts-expect-error The public path identifier is an int64.
  await request("godj_conformance:version-v2__article-detail", {path: {id: 10}});
  // @ts-expect-error Authenticated JSON writes need the CSRF token.
  await request("godj_conformance:version-v2__article-create", {body: {title: "Missing token"}});
  const page = await request("godj_conformance:version-v2__article-list");
  // @ts-expect-error This status union does not declare a numeric retry header.
  page.integerHeaders["Retry-After"];
  if (page.status === 200) {
    const label: bigint = page.body.page_size;
    return label;
  }
}
