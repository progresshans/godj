async (page, fixture) => {
  const origin = new URL(page.url()).origin;
  if (origin !== fixture.origin || !/^http:\/\/127\.0\.0\.1:\d+$/u.test(origin)) throw new Error("Unexpected Article fixture.");
  const docs = "/docs/api/", raw = "/api/openapi.json", list = "/api/articles/", detail = list + "{id}/";
  const observations = [];
  const followed = [];
  const roles = {reader: {}, editor: {}};
  const pageErrors = [];
  const loginTitles = {};
  page.on("pageerror", error => pageErrors.push(error.name));
  function check(value, message) { if (!value) throw new Error(message); }
  async function login(role) {
    await page.context().clearCookies();
    await page.goto(origin + "/admin/login/");
    loginTitles[role] = await page.title();
    check(loginTitles[role] === "Article administration login", "The Admin login did not use the Article template.");
    await page.getByLabel("Username", {exact: true}).fill("explorer-" + role);
    await page.getByLabel("Password", {exact: true}).fill(fixture[role]);
    await Promise.all([
      page.waitForResponse(response => response.request().method() === "POST" && new URL(response.url()).pathname === "/admin/login/" && response.status() === 302),
      page.getByRole("button", {name: "Sign in", exact: true}).click(),
    ]);
    const loading = page.waitForResponse(response => response.url() === origin + "/api/v1/openapi.json" && response.request().resourceType() === "fetch");
    roles[role].html = (await page.goto(origin + docs)).status();
    check((await loading).ok() && await page.getByLabel("API document").inputValue() === "/api/v1/openapi.json",
      "The explorer did not select the default version.");
    const switching = page.waitForResponse(response => response.url() === origin + raw && response.request().resourceType() === "fetch");
    await page.getByLabel("API document").selectOption(raw);
    const fetched = await switching;
    check(fetched.ok(), "Published document did not load for " + role);
    await page.getByRole("button", {name: "Send request", exact: true}).waitFor();
    check((await page.getByRole("link", {name: "OpenAPI JSON"}).getAttribute("href")) === raw, "Wrong raw document link.");
    return fetched.text();
  }
  let schema;
  async function send(role, method, template, status, {id, body} = {}) {
    const operation = schema.paths[template][method.toLowerCase()];
    await page.getByRole("navigation", {name: "Operations", exact: true})
      .getByRole("button", {name: method + " " + operation.summary, exact: true}).click();
    check((await page.locator("#path").textContent()) === template, "Wrong model operation selected.");
    if (id !== undefined) await page.getByLabel("id · path (required)", {exact: true}).fill(String(id));
    if (body !== undefined) await page.getByLabel("JSON body").fill(body);
    const path = id === undefined ? template : template.replace("{id}", String(id));
    const waiting = page.waitForResponse(response => response.url() === origin + path && response.request().method() === method);
    await page.getByRole("button", {name: "Send request"}).click();
    const wire = await waiting;
    const text = await wire.text();
    check(wire.status() === status, role + " " + method + " " + template + " expected " + status + ", got " + wire.status());
    await page.waitForFunction(({status, text}) => !document.getElementById("response").hidden &&
      document.getElementById("response-status").textContent === "HTTP " + status &&
      document.getElementById("response-body").textContent === (text || "(empty body)"), {status, text});
    const received = text ? JSON.parse(text) : null;
    if (body !== undefined) check(wire.request().postData() === body, "Changed original JSON body.");
    const location = wire.headers().location ?? null;
    if (location) check((await page.locator("#headers").innerText()).includes(location), "Created Location missing from the page.");
    check(!(await page.locator("#headers").innerText()).toLowerCase().includes("csrftoken"), "The UI printed credential metadata.");
    observations.push({role, via: "explorer", method, path, status, code: received?.code ?? null, location});
    return received;
  }
  async function follow(label, expected) {
    const link = page.getByRole("link", {name: label, exact: true});
    const target = new URL(await link.getAttribute("href"), origin);
    check(target.href === new URL(expected, origin).href, "Wrong link for " + label);
    const pending = page.waitForResponse(r => r.url() === target.href && r.request().method() === "GET");
    await link.click();
    const response = await pending, text = await response.text();
    check(response.status() === 200, "Resource link did not load.");
    await page.waitForFunction(value => !document.getElementById("response").hidden &&
      document.getElementById("response-body").textContent === value, text);
    followed.push({label, path: target.pathname + target.search, status: response.status()});
    return JSON.parse(text);
  }

  const guest = await page.request.get(origin + docs);
  const guestDoc = await page.request.get(origin + raw);
  check(guest.status() === 403 && guestDoc.status() === 403 &&
    (await guest.json()).code === "not_authenticated" && (await guestDoc.json()).code === "not_authenticated", "Anonymous page/document admission differs.");
  async function identityAdmission() {
    const results = [];
    for (const path of ["/docs/identity/", "/api/identity/openapi.json"]) {
      const response = await page.request.get(origin + path);
      results.push([response.status(), (await response.json()).code]);
    }
    return results;
  }
  const identityAccess = {guest: await identityAdmission()};
  const source = await login("reader");
  schema = JSON.parse(source);
  check(schema.info.title === "Article API" && schema.info.version === "development", "Wrong published Article document.");
  const readerPage = await send("reader", "GET", list, 200);
  check(readerPage.count === 0 && readerPage.results.length === 0, "Expected empty initial database.");
  async function createForm(role) {
    await page.getByRole("navigation", {name: "Operations", exact: true})
      .getByRole("button", {name: "POST " + schema.paths[list].post.summary, exact: true}).click();
    roles[role].can_submit_post = await page.getByRole("button", {name: "Send request"}).isVisible();
  }
  async function directWrite(withToken) {
    return page.evaluate(async ({raw, list, withToken}) => {
      const document = await fetch(raw, {credentials: "same-origin", headers: {Accept: "application/json"}});
      const schema = await document.json(), header = schema.components.securitySchemes.csrfHeader.name;
      const headers = {"Content-Type": "application/json"};
      if (withToken) headers[header] = document.headers.get(header);
      const response = await fetch(list, {method: "POST", headers, body: '{"title":"Check admission"}', credentials: "same-origin"});
      return {status: response.status, code: (await response.json()).code};
    }, {raw, list, withToken});
  }
  await createForm("reader");
  check(!roles.reader.can_submit_post && await page.locator("#access-note").isVisible(), "A read-only account was offered a write form.");
  const missingReader = await directWrite(false);
  const rejected = await directWrite(true);
  check(rejected.status === 403 && rejected.code === "permission_denied" && missingReader.code === "csrf_rejected", "Wrong reader admission.");
  roles.reader.with_csrf = rejected.status;
  roles.reader.without_csrf = missingReader.status;
  observations.push({role: "reader", via: "api", method: "POST", path: list, ...rejected, location: null});

  identityAccess.article_reader = await identityAdmission();
  check(await login("editor") === source, "Accounts received different public API contracts.");
  await createForm("editor");
  check(roles.editor.can_submit_post, "Editor cannot open the real write form.");
  const withoutToken = await directWrite(false);
  roles.editor.without_csrf = withoutToken.status;
  check(withoutToken.status === 403 && withoutToken.code === "csrf_rejected", "Unsafe request did not require CSRF.");
  const invalid = await send("editor", "POST", list, 400, {body: '{"title":""}'});
  check(invalid.errors.length > 0, "Input error missing.");
  const created = await send("editor", "POST", list, 201, {body: '{"title":"Article from API explorer"}'});
  roles.editor.with_csrf = observations.at(-1).status;
  check(Number.isSafeInteger(created.id) && created.id > 0 && created.published === false && created.summary === null, "Wrong created Article.");
  check((await follow("Open created resource", list + created.id + "/")).id === created.id, "Location did not open the created Article.");
  const found = await send("editor", "GET", detail, 200, {id: created.id});
  check(found.id === created.id && found.title === created.title, "Created Article not retrievable.");
  await page.getByText("Operation documentation", {exact: true}).click();
  const contractText = await page.locator("#contract").textContent();
  check(contractText.includes("9223372036854775807") && contractText.includes("-9223372036854775808"), "Schema lost exact integer bounds.");
  await page.getByText("Operation documentation", {exact: true}).click();

  const edited = await send("editor", "PATCH", detail, 200, {id: created.id, body: '{"published":true,"summary":null}'});
  check(edited.id === created.id && edited.published && edited.summary === null, "PATCH returned the wrong row.");
  const disposable = await send("editor", "POST", list, 201, {body: '{"title":"Temporary Article"}'});
  check(disposable.id !== created.id, "Second create returned the same row.");
  const batch = await send("editor", "POST", list + "bulk/", 201, {body: '[{"title":"Paging Article"}]'});
  check(batch.length === 1, "Bulk create did not supply the third row.");
  const first = await send("editor", "GET", list, 200);
  check(first.count === 3 && first.results.length === 2 && typeof first.next === "string", "Missing second page.");
  const second = await follow("Next page", first.next);
  check(second.results.length === 1 && typeof second.previous === "string", "Next link did not show the last row.");
  const back = await follow("Previous page", second.previous);
  check(JSON.stringify(first) === JSON.stringify(back), "Previous link lost the first page.");
  check(await send("editor", "DELETE", detail, 204, {id: batch[0].id}) === null, "Paging row not deleted.");
  check(await send("editor", "DELETE", detail, 204, {id: disposable.id}) === null, "DELETE returned a body.");
  check((await send("editor", "GET", detail, 404, {id: disposable.id})).code === "not_found", "Deleted row remained visible.");
  const last = await send("editor", "GET", list, 200);
  check(last.count === 1 && last.results[0].id === edited.id && last.results[0].published, "Browser list and mutations diverged.");
  const rawRow = await page.request.get(origin + list + edited.id + "/");
  check(rawRow.status() === 200 && JSON.stringify(await rawRow.json()) === JSON.stringify(edited), "Explorer and direct API disagree.");
  const nav = page.getByRole("navigation", {name: "Operations", exact: true});
  const total = Object.values(schema.paths).flatMap(item => Object.values(item).filter(op => typeof op.operationId === "string")).length;
  check(await nav.getByRole("button").count() === total, "The page omitted published operations.");
  await page.getByRole("searchbox").fill("retrieve");
  check(await nav.getByRole("button").count() === 1, "Operation search did not narrow the list.");
  await page.getByRole("searchbox").fill("");
  check(pageErrors.length === 0, "The browser reported a script error.");
  return {browser_version: page.context().browser().version(), document: source, operations: total, guest: [guest.status(), guestDoc.status()],
    login_titles: loginTitles, identity_access: identityAccess, missing_csrf: withoutToken, roles, observations, followed, edited,
    removed_id: disposable.id, paging_id: batch[0].id};
}
