async (page, action) => {
  const origin = new URL(page.url()).origin;
  function check(ok, message) { if (!ok) throw new Error(message); }
  async function respond(path, callback, method = "GET") {
    const pending = page.waitForResponse(r => r.url() === origin + path && r.request().method() === method);
    await callback();
    return pending;
  }
  async function select(version) {
    const path = "/api/" + version + "/openapi.json";
    const response = await respond(path, () => page.getByLabel("API document").selectOption(path));
    check(response.status() === 200, "No protected version document.");
    await page.waitForFunction(v => document.getElementById("document-title").textContent === "Article API · " + v, version);
    check(await page.getByRole("link", {name: "OpenAPI JSON"}).getAttribute("href") === path, "Raw link changed versions.");
    return response.text();
  }
  async function submit(version, bulk, title, status) {
    const path = "/api/" + version + "/articles/" + (bulk ? "bulk/" : "");
    const name = bulk ? "Create several Articles" : "Create an Article";
    await page.getByRole("navigation", {name: "Operations", exact: true}).getByRole("button", {name: "POST " + name, exact: true}).click();
    const value = {title};
    await page.getByLabel("JSON body").fill(JSON.stringify(bulk ? [value] : value));
    const response = await respond(path, () => page.getByRole("button", {name: "Send request"}).click(), "POST");
    const body = await response.text();
    check(response.status() === status, "Wrong versioned write response " + response.status());
    await page.waitForFunction(value => !document.getElementById("response").hidden &&
      document.getElementById("response-body").textContent === value, body);
    return {body: JSON.parse(body), headers: response.headers(), status: response.status()};
  }
  if (action.phase === "prepare") {
    const versions = await page.getByLabel("API document").locator("option").allTextContents();
    check(JSON.stringify(versions) === JSON.stringify(["v1", "v2", "Unversioned"]), "Incorrect published versions.");
    const v1 = await select("v1");
    const created = await submit("v1", false, "Version one from explorer", 201);
    check(Number.isSafeInteger(created.body.id) && created.headers.location === "/api/v1/articles/" + created.body.id + "/", "Incorrect v1 Location.");
    const v2 = await select("v2");
    const one = JSON.parse(v1), two = JSON.parse(v2);
    check(one.info.version === "v1" && two.info.version === "v2" &&
      !one.components.schemas.ArticlePage.required.includes("page") && two.components.schemas.ArticlePage.required.includes("page_size"),
      "The selector served the wrong page representation.");
    const identity = await page.request.get(origin + "/api/identity/openapi.json", {headers: {Accept: "application/json"}});
    check(identity.status() === 200, "Cannot read selected-account OpenAPI.");
    return {document: v2, v1_document: v1, identity_document: await identity.text(), versions,
      v1_id: String(created.body.id), location: created.headers.location};
  }
  check(action.phase === "consume", "Unknown probe phase.");
  const assets = await respond("/__article_client/consumer.js", () => page.goto(origin + "/__article_client/index.html"));
  check(assets.status() === 200, "Independent package bundle was not served.");
  const methodRequests = [], groupRequests = [];
  function recordMethod(response) {
    const url = new URL(response.url()), method = response.request().method();
    if (url.origin === origin && url.pathname.startsWith("/api/v2/articles/") && ["HEAD", "OPTIONS"].includes(method)) {
      methodRequests.push([method, url.pathname + url.search, response.status()]);
    }
    if (url.origin === origin && url.pathname.startsWith("/api/identity/groups/")) {
      groupRequests.push([method, url.pathname + url.search, response.status(),
        response.request().headers()["if-revision"] ?? null, response.headers().revision ?? null]);
    }
  }
  page.on("response", recordMethod);
  let sdk, group;
  try {
    sdk = await page.evaluate(id => window.GoDjArticleConsumer.exercise(id), action.v1_id);
    group = await page.evaluate(() => window.GoDjArticleConsumer.editGroup());
  } finally {
    page.off("response", recordMethod);
  }
  const raw = await respond("/api/v1/openapi.json", () => page.goto(origin + "/docs/api/"));
  check(raw.status() === 200, "Default document not loaded after package use.");
  await select("v2");
  const denied = await submit("v2", false, "Denied by shared quota", 429);
  check(denied.body.code === "throttled" && denied.headers["retry-after"] === "60" && denied.headers["cache-control"] === "no-store" &&
    (await page.locator("#headers").innerText()).includes("Retry-After"), "Missing shared retry outcome in the explorer.");
  await select("v1");
  const earlier = await submit("v1", true, "Earlier version after quota", 429);
  check(earlier.body.code === "throttled" && earlier.headers["retry-after"] === "60", "The earlier version admitted an extra write.");
  return {sdk, method_requests: methodRequests, group, group_requests: groupRequests,
    v2_status: denied.status, v1_status: earlier.status, retry_after: earlier.headers["retry-after"]};
}
